package services_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

// 公式サイトの「日程・結果」のページの、節のカードの形をまねたもの。
// 第 6 節は枠もゲストもまだ無い。第 5 節は枠とゲストがある。第 4 節はゲストだけ決まっている。
const leagueSchedulePage = `<html><body>
<div id="s7-sec6" class="jsx-1"><div class="schedule-card card"><span class="schedule-date">1/17(日) 21:00</span>
  <h3 class="schedule-title"><button type="button" class="card-open-btn">第7シーズン 第6節</button></h3></div></div>
<div id="s7-sec5" class="jsx-1"><div class="schedule-card card next"><span class="schedule-date">1/10(日) 21:00</span>
  <h3 class="schedule-title"><button type="button" class="card-open-btn">第7シーズン 第5節</button></h3>
  <a href="https://www.youtube.com/watch?v=five&amp;t=1" target="_blank" aria-label="第7シーズン 第5節の配信を YouTube で見る" class="jsx-2 stream-link"><svg></svg></a>
  <div class="card-guest"><span class="card-guest-label">GUEST</span><span class="jsx-2 card-guest-name">熊野りつ</span>
  <span class="card-guest-links"><a href="https://x.com/guest5" class="card-guest-social">𝕏</a><a href="https://youtube.com/@guest5" class="card-guest-social">▶</a></span></div></div></div>
<div id="s7-sec4" class="jsx-1"><div class="schedule-card card"><span class="schedule-date">12/20(日) 21:00</span>
  <h3 class="schedule-title"><button type="button" class="card-open-btn">第7シーズン 第4節</button></h3>
  <div class="card-guest"><span class="card-guest-label">GUEST</span><span class="jsx-2 card-guest-name">A &amp; B</span>
  <span class="card-guest-links"><a href="https://youtube.com/@guest4" class="card-guest-social">▶</a></span></div></div></div>
</body></html>`

func TestParseLeagueSchedule(t *testing.T) {
	assert.Equal(t, []services.LeagueRound{
		{Season: 7, Number: 6},
		{Season: 7, Number: 5, StreamURL: "https://www.youtube.com/watch?v=five&t=1", Guest: "熊野りつ"},
		{Season: 7, Number: 4, Guest: "A & B"},
	}, services.ParseLeagueSchedule(leagueSchedulePage), "ゲストの YouTube のリンクは、本配信の枠として拾わない")
}

func TestLeagueSiteReadsTheSchedulePage(t *testing.T) {
	page := leagueSchedulePage
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(page))
	}))
	defer server.Close()
	league := services.NewLeagueSite(server.URL)

	rounds, err := league.Schedule(t.Context())
	require.NoError(t, err)
	assert.Len(t, rounds, 3)

	// ページの作りが変わって 1 節も拾えないときは、空の日程ではなくエラーにする
	page = "<html><body>メンテナンス中</body></html>"
	_, err = league.Schedule(t.Context())
	assert.Error(t, err)

	status = http.StatusServiceUnavailable
	_, err = league.Schedule(t.Context())
	assert.Error(t, err)
}

// fakeLeague は決めた日程を返す。err があればエラー。
type fakeLeague struct {
	rounds []services.LeagueRound
	err    error
}

func (f fakeLeague) Schedule(context.Context) ([]services.LeagueRound, error) {
	return f.rounds, f.err
}

func addEvent(t *testing.T, db *gorm.DB, kind, title, description, url string) models.Event {
	t.Helper()
	event := models.Event{Kind: kind, Title: title, Description: description, URL: url, StartsAt: time.Date(2027, 1, 10, 11, 45, 0, 0, time.UTC)}
	require.NoError(t, gorm.G[models.Event](db).Create(t.Context(), &event))
	return event
}

func findEvent(t *testing.T, db *gorm.DB, id uint) models.Event {
	t.Helper()
	event, err := gorm.G[models.Event](db).Where("id = ?", id).First(t.Context())
	require.NoError(t, err)
	return event
}

func TestSyncLeagueEventsFollowsTheOfficialSchedule(t *testing.T) {
	db := testutil.SetupDB(t)
	const placeholder = "https://ytama-league.com/schedule"
	empty := addEvent(t, db, "match", "わいたまりーぐ 第7シーズン 第5節", "", placeholder)
	noted := addEvent(t, db, "match", "わいたまりーぐ 第7シーズン 第6節", "ゲスト: 前のゲスト\n登板: るきるき", "https://www.youtube.com/watch?v=old")
	memo := addEvent(t, db, "match", "わいたまりーぐ 第7シーズン 第7節", "登板: 紬華ミキ", placeholder)
	pending := addEvent(t, db, "match", "わいたまりーぐ 第7シーズン 第8節", "メモ", placeholder)
	otherSeason := addEvent(t, db, "match", "わいたまりーぐ 第6シーズン 第5節", "", placeholder)
	untitled := addEvent(t, db, "match", "練習試合", "", placeholder)
	stream := addEvent(t, db, "stream", "第7シーズン 第5節 同時視聴", "", "")

	league := fakeLeague{rounds: []services.LeagueRound{
		{Season: 7, Number: 5, StreamURL: "https://www.youtube.com/watch?v=five", Guest: "熊野りつ"},
		{Season: 7, Number: 6, StreamURL: "https://www.youtube.com/watch?v=six", Guest: "心七のな"},
		{Season: 7, Number: 7, Guest: "すずき"},
		{Season: 7, Number: 8},
	}}
	result, err := services.SyncLeagueEvents(t.Context(), db, league)
	require.NoError(t, err)
	assert.Equal(t, services.LeagueSyncResult{Rounds: 4, Updated: 3}, result)

	got := findEvent(t, db, empty.ID)
	assert.Equal(t, "https://www.youtube.com/watch?v=five", got.URL)
	assert.Equal(t, "ゲスト: 熊野りつ", got.Description)

	got = findEvent(t, db, noted.ID)
	assert.Equal(t, "https://www.youtube.com/watch?v=six", got.URL, "枠が立て直されたら、新しいほうにする")
	assert.Equal(t, "ゲスト: 心七のな\n登板: るきるき", got.Description, "ゲストの行だけを書き換え、ほかの行は残す")

	got = findEvent(t, db, memo.ID)
	assert.Equal(t, placeholder, got.URL, "枠がまだ無い節の URL は、そのまま")
	assert.Equal(t, "ゲスト: すずき\n登板: 紬華ミキ", got.Description)

	for _, untouched := range []models.Event{pending, otherSeason, untitled, stream} {
		got = findEvent(t, db, untouched.ID)
		assert.Equal(t, untouched.URL, got.URL, untouched.Title)
		assert.Equal(t, untouched.Description, got.Description, untouched.Title)
	}

	// 公式サイトが変わっていなければ、何も書かない
	result, err = services.SyncLeagueEvents(t.Context(), db, league)
	require.NoError(t, err)
	assert.Equal(t, services.LeagueSyncResult{Rounds: 4, Updated: 0}, result)
}

func TestSyncLeagueEventsLeavesEventsWhenTheOfficialSiteFails(t *testing.T) {
	db := testutil.SetupDB(t)
	event := addEvent(t, db, "match", "わいたまりーぐ 第7シーズン 第5節", "ゲスト: 熊野りつ", "https://www.youtube.com/watch?v=five")

	_, err := services.SyncLeagueEvents(t.Context(), db, fakeLeague{err: errors.New("league is down")})
	require.Error(t, err)
	got := findEvent(t, db, event.ID)
	assert.Equal(t, event.URL, got.URL)
	assert.Equal(t, event.Description, got.Description)
}
