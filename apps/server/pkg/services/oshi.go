package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"saika-ranman/server/pkg/models"
)

// 推しコメは、本配信のチャットでの「〇〇推し」という応援コメント。

// ErrNoOwnTeam は、サイトのチーム (is_own のチーム) が登録されていないときのエラー。
var ErrNoOwnTeam = errors.New("own team is not registered")

// MatchTeam はコメントがどのチームへの推しコメかを返す。
//
// 複数のチームの文言を含むコメントは、文中で最初に出てくる文言のチームへの推しコメとする。
// 同じ位置から始まる文言が複数あるとき(一方が他方の前半と同じとき)は、長いほうを採る。
func MatchTeam(text string, teams []models.Team) (models.Team, bool) {
	var matched models.Team
	matchedAt := -1

	for _, team := range teams {
		if team.Phrase == "" {
			continue
		}
		at := strings.Index(text, team.Phrase)
		if at < 0 {
			continue
		}
		earlier := matchedAt < 0 || at < matchedAt
		sameStartButLonger := at == matchedAt && len(team.Phrase) > len(matched.Phrase)
		if earlier || sameStartButLonger {
			matched, matchedAt = team, at
		}
	}

	return matched, matchedAt >= 0
}

// ChatMessage は本配信のチャットに書かれたコメント 1 件。
type ChatMessage struct {
	AuthorChannelID string
	AuthorName      string
	Text            string
	At              time.Time
}

// ImportResult は取り込みの結果。
type ImportResult struct {
	// Total は、渡されたコメントの数。
	Total int `json:"total"`
	// Matched は、どこかのチームへの推しコメと判定されたコメントの数。
	Matched int `json:"matched"`
	// Recorded は、その人のその節の推しコメとして新しく採用された数。
	Recorded int `json:"recorded"`
}

// ImportOshiComments はチャットのコメントから推しコメを拾い、節の集計に加える。
//
// 1 人につきその節で最初の推しコメだけが有効。コメントをどの順で渡しても、何度渡しても、
// 残るのは書かれた時刻が最も早い 1 件になる。
func ImportOshiComments(ctx context.Context, db *gorm.DB, roundID uint, messages []ChatMessage) (ImportResult, error) {
	var teams []models.Team
	if err := db.WithContext(ctx).Find(&teams).Error; err != nil {
		return ImportResult{}, fmt.Errorf("load teams: %w", err)
	}

	result := ImportResult{Total: len(messages)}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, message := range messages {
			team, ok := MatchTeam(message.Text, teams)
			if !ok {
				continue
			}
			result.Matched++

			now := time.Now()
			res := tx.Exec(`
				INSERT INTO oshi_comments
					(round_id, team_id, author_channel_id, author_name, commented_at, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (round_id, author_channel_id) DO UPDATE SET
					team_id = EXCLUDED.team_id,
					author_name = EXCLUDED.author_name,
					commented_at = EXCLUDED.commented_at,
					updated_at = EXCLUDED.updated_at
				WHERE EXCLUDED.commented_at < oshi_comments.commented_at`,
				roundID, team.ID, message.AuthorChannelID, message.AuthorName, message.At, now, now)
			if res.Error != nil {
				return fmt.Errorf("record comment by %s: %w", message.AuthorChannelID, res.Error)
			}
			result.Recorded += int(res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

// SupporterNames は、貼り付けた名前の一覧 (1 行に 1 人) を、空の行と重複を除いた名前の並びにする。
// 名前の頭の @ (YouTube のハンドルの印) は外す。
// 人の区別は、大文字と小文字、前後の空白を無視した名前でする。
func SupporterNames(text string) []string {
	var names []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		name := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "@＠"))
		if key := supporterKey(name); name != "" && !seen[key] {
			seen[key] = true
			names = append(names, name)
		}
	}
	return names
}

func supporterKey(name string) string {
	return strings.ToLower(name)
}

// ImportSupporterNames は、推しコメしてくれた人の名前の一覧を、サイトのチームへの推しコメとして節の集計に加える。
// チャットそのものではなく、数え終わった名前だけが手元にあるときに使う。
//
// 人の区別には名前 (YouTube のハンドル) を使うので、節をまたいで同じ名前の人が同じ人として数えられる。
// 並びは一覧の順のまま残る。同じ一覧を何度入れても、すでにいる人は増えない。
func ImportSupporterNames(ctx context.Context, db *gorm.DB, roundID uint, names []string) (ImportResult, error) {
	var own models.Team
	if err := db.WithContext(ctx).Where("is_own").First(&own).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ImportResult{}, ErrNoOwnTeam
		}
		return ImportResult{}, fmt.Errorf("load own team: %w", err)
	}

	result := ImportResult{Total: len(names), Matched: len(names)}
	now := time.Now()
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, name := range names {
			// 一覧の順が残るように、時刻を少しずつずらす
			at := now.Add(time.Duration(i) * time.Millisecond)
			res := tx.Exec(`
				INSERT INTO oshi_comments
					(round_id, team_id, author_channel_id, author_name, commented_at, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (round_id, author_channel_id) DO NOTHING`,
				roundID, own.ID, supporterKey(name), name, at, now, now)
			if res.Error != nil {
				return fmt.Errorf("record supporter %s: %w", name, res.Error)
			}
			result.Recorded += int(res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

// RoundSupporters は 1 つの節に推しコメしてくれた人たち。
type RoundSupporters struct {
	Round int `json:"round"`
	// Names は推しコメが早かった順。
	Names []string `json:"names"`
}

// Supporter は推しコメしてくれた人と、その節の数。
type Supporter struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// OshiSummary はサイトのチームへの推しコメを、1 シーズン分まとめたもの。
type OshiSummary struct {
	Season int `json:"season"`
	// Rounds は新しい節が先。
	Rounds []RoundSupporters `json:"rounds"`
	// Top は推しコメした節が多い順の上位。
	Top []Supporter `json:"top"`
}

// LatestOshiSeason は節が登録されている最新のシーズンを返す。1 つもなければ 0。
func LatestOshiSeason(ctx context.Context, db *gorm.DB) (int, error) {
	var season int
	err := db.WithContext(ctx).Model(&models.Round{}).Select("COALESCE(MAX(season), 0)").Scan(&season).Error
	if err != nil {
		return 0, fmt.Errorf("find latest season: %w", err)
	}
	return season, nil
}

// SummarizeOshi はサイトのチームへの推しコメを、シーズンの節ごとにまとめる。
func SummarizeOshi(ctx context.Context, db *gorm.DB, season int, topCount int) (OshiSummary, error) {
	summary := OshiSummary{Season: season, Rounds: []RoundSupporters{}, Top: []Supporter{}}

	var own models.Team
	if err := db.WithContext(ctx).Where("is_own").First(&own).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return summary, ErrNoOwnTeam
		}
		return summary, fmt.Errorf("load own team: %w", err)
	}

	var rows []struct {
		Number          int
		AuthorChannelID string
		AuthorName      string
		CommentedAt     time.Time
	}
	err := db.WithContext(ctx).
		Table("oshi_comments").
		Select("rounds.number, oshi_comments.author_channel_id, oshi_comments.author_name, oshi_comments.commented_at").
		Joins("JOIN rounds ON rounds.id = oshi_comments.round_id").
		Where("oshi_comments.team_id = ? AND rounds.season = ?", own.ID, season).
		Order("rounds.number DESC, oshi_comments.commented_at ASC, oshi_comments.id ASC").
		Scan(&rows).Error
	if err != nil {
		return summary, fmt.Errorf("load comments: %w", err)
	}

	// 表示名は変えられるので、人ごとに最新の節での名前に揃える。rows は新しい節が先に並んでいる。
	type person struct {
		name    string
		count   int
		firstAt time.Time
	}
	people := map[string]*person{}
	for _, row := range rows {
		p, seen := people[row.AuthorChannelID]
		if !seen {
			p = &person{name: row.AuthorName, firstAt: row.CommentedAt}
			people[row.AuthorChannelID] = p
		}
		p.count++
		if row.CommentedAt.Before(p.firstAt) {
			p.firstAt = row.CommentedAt
		}
	}

	for _, row := range rows {
		last := len(summary.Rounds) - 1
		if last < 0 || summary.Rounds[last].Round != row.Number {
			summary.Rounds = append(summary.Rounds, RoundSupporters{Round: row.Number})
			last++
		}
		summary.Rounds[last].Names = append(summary.Rounds[last].Names, people[row.AuthorChannelID].name)
	}

	ranked := make([]*person, 0, len(people))
	for _, p := range people {
		ranked = append(ranked, p)
	}
	// 節の数が同じなら、先に応援を始めた人を上にする。
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].count != ranked[j].count {
			return ranked[i].count > ranked[j].count
		}
		if !ranked[i].firstAt.Equal(ranked[j].firstAt) {
			return ranked[i].firstAt.Before(ranked[j].firstAt)
		}
		return ranked[i].name < ranked[j].name
	})
	for i, p := range ranked {
		if i == topCount {
			break
		}
		summary.Top = append(summary.Top, Supporter{Name: p.name, Count: p.count})
	}

	return summary, nil
}
