package services

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
)

// LeagueRound は、リーグの公式サイトの「日程・結果」に載っている 1 節。
type LeagueRound struct {
	Season int
	Number int
	// 本配信の枠の URL。まだ枠が立っていなければ空
	StreamURL string
	// ゲストの名前。まだ決まっていなければ空
	Guest string
}

// League はリーグの公式サイトとの接続。
type League interface {
	// Schedule は、公式サイトに載っている節を全部返す。
	Schedule(ctx context.Context) ([]LeagueRound, error)
}

// LeagueSite は公式サイトの「日程・結果」のページを読む。API は無いので、ページの HTML から拾う。
type LeagueSite struct {
	URL string

	client *http.Client
}

func NewLeagueSite(url string) *LeagueSite {
	return &LeagueSite{URL: url, client: &http.Client{Timeout: 15 * time.Second}}
}

// leagueScheduleMaxBytes は、読むページの大きさの上限 (いまのページは 400KB ほど)。
const leagueScheduleMaxBytes = 8 * 1024 * 1024

func (l *LeagueSite) Schedule(ctx context.Context) ([]LeagueRound, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; schedule-sync)")
	res, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("league: GET schedule: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("league: GET schedule: status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, leagueScheduleMaxBytes))
	if err != nil {
		return nil, fmt.Errorf("league: read schedule: %w", err)
	}
	rounds := ParseLeagueSchedule(string(body))
	// 1 節も拾えないのは、ページの作りが変わったとき。「全部の節から枠が消えた」とは扱わない
	if len(rounds) == 0 {
		return nil, errors.New("league: no rounds found in schedule page")
	}
	return rounds, nil
}

var (
	// 節のカードの頭。<div id="s7-sec5"> が第 7 シーズン第 5 節
	leagueCard = regexp.MustCompile(`id="s(\d+)-sec(\d+)"`)
	leagueLink = regexp.MustCompile(`<a\s[^>]*>`)
	leagueHref = regexp.MustCompile(`href="([^"]*)"`)
	// ゲストの名前。<span class="... card-guest-name">熊野りつ</span>
	leagueGuest = regexp.MustCompile(`card-guest-name[^>]*>([^<]*)<`)
)

// ParseLeagueSchedule は、「日程・結果」のページの HTML から節を拾う。
func ParseLeagueSchedule(page string) []LeagueRound {
	cards := leagueCard.FindAllStringSubmatchIndex(page, -1)
	rounds := make([]LeagueRound, 0, len(cards))
	for i, card := range cards {
		// カードの中身は、次のカードの頭まで
		end := len(page)
		if i+1 < len(cards) {
			end = cards[i+1][0]
		}
		body := page[card[1]:end]
		round := LeagueRound{}
		round.Season, _ = strconv.Atoi(page[card[2]:card[3]])
		round.Number, _ = strconv.Atoi(page[card[4]:card[5]])
		// 本配信の枠は class に stream-link が付いたリンク (ゲストの X や YouTube のリンクとは別)
		for _, link := range leagueLink.FindAllString(body, -1) {
			href := leagueHref.FindStringSubmatch(link)
			if !strings.Contains(link, "stream-link") || href == nil {
				continue
			}
			if u := html.UnescapeString(href[1]); strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
				round.StreamURL = u
				break
			}
		}
		if guest := leagueGuest.FindStringSubmatch(body); guest != nil {
			round.Guest = strings.TrimSpace(html.UnescapeString(guest[1]))
		}
		rounds = append(rounds, round)
	}
	return rounds
}

// LeagueSyncResult は、公式サイトの日程を予定に写した結果。
type LeagueSyncResult struct {
	// 公式サイトから拾えた節の数
	Rounds int `json:"rounds"`
	// 書き換えた予定の数
	Updated int `json:"updated"`
}

// 予定のタイトルから、どの節かを読む (例: わいたまりーぐ 第7シーズン 第5節)
var eventRound = regexp.MustCompile(`第\s*(\d+)\s*シーズン\s*第\s*(\d+)\s*節`)

// guestLabel は、予定の説明のうち、ゲストを書く行の頭。
const guestLabel = "ゲスト:"

// SyncLeagueEvents は、リーグ戦の予定 (kind が match) の配信の URL とゲストを、公式サイトの日程に合わせる。
// どの節の予定かは、タイトルの「第 N シーズン 第 M 節」で決める。読めないタイトルの予定には触らない。
//
// 公式サイトにあるものだけを書く。枠がまだ無い節の URL と、ゲストがまだいない節の説明は、そのまま残す。
// ゲストは説明の「ゲスト: 名前」の行に書き、説明のほかの行は残す。
//
// 公式サイトの応答を待つあいだ DB を掴まないよう、トランザクションの外の接続で呼ぶ。
func SyncLeagueEvents(ctx context.Context, db *gorm.DB, league League) (LeagueSyncResult, error) {
	var result LeagueSyncResult
	rounds, err := league.Schedule(ctx)
	if err != nil {
		return result, err
	}
	result.Rounds = len(rounds)
	type key struct{ season, number int }
	byRound := map[key]LeagueRound{}
	for _, r := range rounds {
		byRound[key{r.Season, r.Number}] = r
	}

	events, err := gorm.G[models.Event](db).Where("kind = ?", constants.EventMatch).Find(ctx)
	if err != nil {
		return result, err
	}
	for _, event := range events {
		m := eventRound.FindStringSubmatch(event.Title)
		if m == nil {
			continue
		}
		season, _ := strconv.Atoi(m[1])
		number, _ := strconv.Atoi(m[2])
		round, ok := byRound[key{season, number}]
		if !ok {
			continue
		}
		url, description := event.URL, withGuest(event.Description, round.Guest)
		if round.StreamURL != "" {
			url = round.StreamURL
		}
		if url == event.URL && description == event.Description {
			continue
		}
		if _, err := gorm.G[models.Event](db).Where("id = ?", event.ID).Select("URL", "Description").
			Updates(ctx, models.Event{URL: url, Description: description}); err != nil {
			return result, err
		}
		result.Updated++
	}
	return result, nil
}

// withGuest は、説明の「ゲスト:」の行を guest にする。行が無ければ先頭に足す。guest が空なら何も変えない。
func withGuest(description, guest string) string {
	if guest == "" {
		return description
	}
	line := guestLabel + " " + guest
	if description == "" {
		return line
	}
	lines := strings.Split(description, "\n")
	for i, l := range lines {
		// 手で書いた全角のコロンも同じ行として扱う
		if t := strings.TrimSpace(l); strings.HasPrefix(t, guestLabel) || strings.HasPrefix(t, "ゲスト：") {
			lines[i] = line
			return strings.Join(lines, "\n")
		}
	}
	return line + "\n" + description
}

// RunLeagueSync は、起動したときと、そのあと interval ごとに SyncLeagueEvents を走らせる。ctx が終わるまで戻らない。
// 書き換えた予定は、サイトのページのキャッシュが切れたとき (長くて 60 秒) から出る。
func RunLeagueSync(ctx context.Context, db *gorm.DB, league League, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		result, err := SyncLeagueEvents(ctx, db, league)
		switch {
		case errors.Is(err, context.Canceled):
			return
		case err != nil:
			slog.Error("league sync failed", "error", err)
		default:
			slog.Info("league synced", "rounds", result.Rounds, "updated", result.Updated)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
