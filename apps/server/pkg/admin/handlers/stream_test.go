package handlers_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

type fakeYouTube struct{ videos []services.YouTubeVideo }

func (f fakeYouTube) RecentVideos(context.Context, string, int) ([]services.YouTubeVideo, error) {
	return f.videos, nil
}

func TestStreamsSyncAndPortalOrder(t *testing.T) {
	a, _, owner := newTestApp(t, func(cfg *config.Config) { cfg.YouTubeAPIKey = "key" })
	now := time.Now()
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }
	appctx.SetYouTube(a, fakeYouTube{videos: []services.YouTubeVideo{
		{ID: "old", Title: "先週の配信", Status: constants.StreamArchive, StartedAt: at(-168 * time.Hour), PublishedAt: now.Add(-167 * time.Hour)},
		{ID: "later", Title: "来週の配信", Status: constants.StreamUpcoming, ScheduledAt: at(168 * time.Hour), PublishedAt: now.Add(-time.Hour)},
		{ID: "clip", Title: "きのうの動画", Status: constants.StreamArchive, PublishedAt: now.Add(-24 * time.Hour)},
		{ID: "live", Title: "配信中", Status: constants.StreamLive, StartedAt: at(-time.Hour), PublishedAt: now.Add(-48 * time.Hour)},
		{ID: "soon", Title: "あしたの配信", Status: constants.StreamUpcoming, ScheduledAt: at(24 * time.Hour), PublishedAt: now.Add(-2 * time.Hour)},
	}})
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/members",
		`{"slug":"miki","name":"紬華ミキ","color":"#E72323","links":[{"kind":"youtube","url":"https://www.youtube.com/@miki"}]}`, owner).StatusCode)

	assert.Equal(t, http.StatusUnauthorized, do(t, a, http.MethodPost, "/admin/v1/streams/sync", nil).StatusCode)
	res := do(t, a, http.MethodPost, "/admin/v1/streams/sync", nil, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, services.StreamsSyncResult{Members: 1, Failed: 0, Streams: 5}, decode[services.StreamsSyncResult](t, res))

	titles := func(res *http.Response) []string {
		streams := decode[[]models.Stream](t, res)
		out := make([]string, len(streams))
		for i, s := range streams {
			out[i] = s.Title
			require.NotNil(t, s.Member, "誰の配信かが入っている")
			assert.Equal(t, "紬華ミキ", s.Member.Name)
		}
		return out
	}
	want := []string{"配信中", "あしたの配信", "来週の配信", "きのうの動画", "先週の配信"}
	assert.Equal(t, want, titles(do(t, a, http.MethodGet, "/api/v1/streams", nil)), "配信中、配信予定 (近い順)、終わったもの (新しい順)")
	assert.Equal(t, want, titles(do(t, a, http.MethodGet, "/admin/v1/streams", nil, owner)))
	assert.Equal(t, []string{"あしたの配信", "来週の配信"}, titles(do(t, a, http.MethodGet, "/api/v1/streams?status=upcoming", nil)))
	assert.Equal(t, []string{"配信中"}, titles(do(t, a, http.MethodGet, "/api/v1/streams?limit=1", nil)))
}

func TestStreamsSyncWithoutAnAPIKeySaysSo(t *testing.T) {
	a, _, owner := newTestApp(t)
	res := do(t, a, http.MethodPost, "/admin/v1/streams/sync", nil, owner)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	assert.Equal(t, "youtube api key is not configured", decode[map[string]string](t, res)["error"])
	assert.Equal(t, http.StatusOK, do(t, a, http.MethodGet, "/api/v1/streams", nil).StatusCode, "キーが無くても、配信ポータルは空で出る")
}
