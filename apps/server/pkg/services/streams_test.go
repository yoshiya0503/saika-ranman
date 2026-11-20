package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

// fakeYouTube は、チャンネルの URL ごとに決めた動画を返す。無い URL はエラー。
type fakeYouTube map[string][]services.YouTubeVideo

func (f fakeYouTube) RecentVideos(_ context.Context, channelURL string, max int) ([]services.YouTubeVideo, error) {
	videos, ok := f[channelURL]
	if !ok {
		return nil, errors.New("youtube is down for " + channelURL)
	}
	return videos[:min(max, len(videos))], nil
}

func addMember(t *testing.T, db *gorm.DB, slug string, links ...models.MemberLink) models.Member {
	t.Helper()
	member := models.Member{Slug: slug, Name: slug, Details: []models.MemberDetail{}, Links: links}
	if member.Links == nil {
		member.Links = []models.MemberLink{}
	}
	require.NoError(t, gorm.G[models.Member](db).Create(t.Context(), &member))
	return member
}

func youtubeLink(url string) models.MemberLink {
	return models.MemberLink{Kind: constants.LinkYouTube, URL: url}
}

func streamTitles(t *testing.T, db *gorm.DB, memberID uint) map[string]string {
	t.Helper()
	streams, err := gorm.G[models.Stream](db).Where("member_id = ?", memberID).Find(t.Context())
	require.NoError(t, err)
	out := map[string]string{}
	for _, s := range streams {
		out[s.VideoID] = s.Status + ":" + s.Title
	}
	return out
}

func TestSyncStreamsMirrorsYouTube(t *testing.T) {
	db := testutil.SetupDB(t)
	miki := addMember(t, db, "miki", models.MemberLink{Kind: constants.LinkX, URL: "https://x.com/miki"}, youtubeLink("https://youtube.com/@miki"))
	yura := addMember(t, db, "yura", youtubeLink("https://youtube.com/@yura"))
	addMember(t, db, "no-youtube", models.MemberLink{Kind: constants.LinkBooth, URL: "https://example.booth.pm/"})
	at := time.Date(2026, 11, 22, 11, 0, 0, 0, time.UTC)
	youtube := fakeYouTube{
		"https://youtube.com/@miki": {
			{ID: "a", Title: "予定の配信", Status: constants.StreamUpcoming, ScheduledAt: &at, PublishedAt: at.Add(-72 * time.Hour)},
			{ID: "b", Title: "古い動画", Status: constants.StreamArchive, PublishedAt: at.Add(-240 * time.Hour)},
		},
		"https://youtube.com/@yura": {{ID: "y", Title: "ゆらの配信", Status: constants.StreamArchive, PublishedAt: at}},
	}

	result, err := services.SyncStreams(t.Context(), db, youtube, 25)
	require.NoError(t, err)
	assert.Equal(t, services.StreamsSyncResult{Members: 2, Failed: 0, Streams: 3}, result, "YouTube のリンクが無い人は数えない")
	assert.Equal(t, map[string]string{"a": "upcoming:予定の配信", "b": "archive:古い動画"}, streamTitles(t, db, miki.ID))

	// 配信が始まり、古い動画が新しいほうから外れ、新しい配信の枠が立った
	started := at.Add(2 * time.Minute)
	youtube["https://youtube.com/@miki"] = []services.YouTubeVideo{
		{ID: "c", Title: "新しい枠", Status: constants.StreamUpcoming, ScheduledAt: &at, PublishedAt: at},
		{ID: "a", Title: "予定の配信(タイトル変更)", Status: constants.StreamLive, ScheduledAt: &at, StartedAt: &started, PublishedAt: at.Add(-72 * time.Hour)},
	}
	result, err = services.SyncStreams(t.Context(), db, youtube, 25)
	require.NoError(t, err)
	assert.Equal(t, 3, result.Streams)
	assert.Equal(t, map[string]string{"a": "live:予定の配信(タイトル変更)", "c": "upcoming:新しい枠"}, streamTitles(t, db, miki.ID), "状態とタイトルは更新し、外れたものは消す")
	assert.Equal(t, map[string]string{"y": "archive:ゆらの配信"}, streamTitles(t, db, yura.ID), "ほかの人のぶんは触らない")

	live, err := gorm.G[models.Stream](db).Where("video_id = ?", "a").First(t.Context())
	require.NoError(t, err)
	require.NotNil(t, live.StartedAt)
	assert.Equal(t, started.Unix(), live.StartedAt.Unix())
}

func TestSyncStreamsKeepsWhatItHasWhenOneMemberFails(t *testing.T) {
	db := testutil.SetupDB(t)
	miki := addMember(t, db, "miki", youtubeLink("https://youtube.com/@miki"))
	yura := addMember(t, db, "yura", youtubeLink("https://youtube.com/@yura"))
	now := time.Now()
	youtube := fakeYouTube{
		"https://youtube.com/@miki": {{ID: "a", Title: "ミキ", Status: constants.StreamArchive, PublishedAt: now}},
		"https://youtube.com/@yura": {{ID: "y", Title: "ゆら", Status: constants.StreamArchive, PublishedAt: now}},
	}
	_, err := services.SyncStreams(t.Context(), db, youtube, 25)
	require.NoError(t, err)

	// ミキのチャンネルだけ取れなくなった
	delete(youtube, "https://youtube.com/@miki")
	youtube["https://youtube.com/@yura"] = []services.YouTubeVideo{{ID: "y2", Title: "ゆらの新作", Status: constants.StreamArchive, PublishedAt: now}}
	result, err := services.SyncStreams(t.Context(), db, youtube, 25)
	require.NoError(t, err, "1 人が取れなくても全体は失敗にしない")
	assert.Equal(t, services.StreamsSyncResult{Members: 2, Failed: 1, Streams: 2}, result)
	assert.Equal(t, map[string]string{"a": "archive:ミキ"}, streamTitles(t, db, miki.ID), "取れなかった人のぶんは、前の内容のまま残す")
	assert.Equal(t, map[string]string{"y2": "archive:ゆらの新作"}, streamTitles(t, db, yura.ID))
}

func TestSyncStreamsRespectsTheLimitAndEmptyChannels(t *testing.T) {
	db := testutil.SetupDB(t)
	miki := addMember(t, db, "miki", youtubeLink("https://youtube.com/@miki"))
	now := time.Now()
	youtube := fakeYouTube{"https://youtube.com/@miki": {
		{ID: "1", Title: "1", Status: constants.StreamArchive, PublishedAt: now},
		{ID: "2", Title: "2", Status: constants.StreamArchive, PublishedAt: now},
		{ID: "3", Title: "3", Status: constants.StreamArchive, PublishedAt: now},
	}}
	result, err := services.SyncStreams(t.Context(), db, youtube, 2)
	require.NoError(t, err)
	assert.Equal(t, 2, result.Streams, "メンバー 1 人につき perMember 本まで")

	youtube["https://youtube.com/@miki"] = nil
	result, err = services.SyncStreams(t.Context(), db, youtube, 2)
	require.NoError(t, err)
	assert.Zero(t, result.Streams, "動画が全部消えたら、こちらも空にする")
	assert.Empty(t, streamTitles(t, db, miki.ID))
}

func TestDeletingAMemberDeletesTheirStreams(t *testing.T) {
	db := testutil.SetupDB(t)
	miki := addMember(t, db, "miki", youtubeLink("https://youtube.com/@miki"))
	_, err := services.SyncStreams(t.Context(), db, fakeYouTube{"https://youtube.com/@miki": {{ID: "a", Title: "a", Status: constants.StreamArchive, PublishedAt: time.Now()}}}, 25)
	require.NoError(t, err)

	_, err = gorm.G[models.Member](db).Where("id = ?", miki.ID).Delete(t.Context())
	require.NoError(t, err)
	count, err := gorm.G[models.Stream](db).Count(t.Context(), "*")
	require.NoError(t, err)
	assert.Zero(t, count)
}
