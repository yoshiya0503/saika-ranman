package services_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/services"
)

// fakeYouTubeAPI は YouTube Data API の代わり。@miki と UCmiki のチャンネルに、配信中・配信予定・終わった配信・動画を 1 本ずつ持つ。
func fakeYouTubeAPI(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	var calls []string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /channels", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		calls = append(calls, "channels?"+q.Get("forHandle")+q.Get("id"))
		switch {
		case q.Get("key") != "key":
			w.WriteHeader(http.StatusForbidden)
		case q.Get("forHandle") == "@miki", q.Get("id") == "UCmiki":
			_, _ = w.Write([]byte(`{"items":[{"contentDetails":{"relatedPlaylists":{"uploads":"UUmiki"}}}]}`))
		case q.Get("forHandle") == "@empty":
			_, _ = w.Write([]byte(`{"items":[{"contentDetails":{"relatedPlaylists":{"uploads":"UUempty"}}}]}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})
	mux.HandleFunc("GET /playlistItems", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "playlistItems?"+r.URL.Query().Get("playlistId")+"&max="+r.URL.Query().Get("maxResults"))
		if r.URL.Query().Get("playlistId") == "UUempty" {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"contentDetails":{"videoId":"live1"}},{"contentDetails":{"videoId":"soon1"}},{"contentDetails":{"videoId":"done1"}},{"contentDetails":{"videoId":"clip1"}}]}`))
	})
	mux.HandleFunc("GET /videos", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "videos?"+r.URL.Query().Get("id"))
		_, _ = w.Write([]byte(`{"items":[
			{"id":"live1","snippet":{"title":"配信中","publishedAt":"2026-11-20T10:00:00Z","liveBroadcastContent":"live","thumbnails":{"default":{"url":"d.jpg"},"medium":{"url":"m.jpg"},"high":{"url":"h.jpg"}}},
			 "liveStreamingDetails":{"scheduledStartTime":"2026-11-21T11:00:00Z","actualStartTime":"2026-11-21T11:02:00Z"}},
			{"id":"soon1","snippet":{"title":"配信予定","publishedAt":"2026-11-17T06:00:00Z","liveBroadcastContent":"upcoming","thumbnails":{"high":{"url":"h.jpg"}}},
			 "liveStreamingDetails":{"scheduledStartTime":"2026-11-22T11:00:00Z"}},
			{"id":"done1","snippet":{"title":"終わった配信","publishedAt":"2026-11-20T13:00:00Z","liveBroadcastContent":"none","thumbnails":{}},
			 "liveStreamingDetails":{"scheduledStartTime":"2026-11-20T11:00:00Z","actualStartTime":"2026-11-20T11:02:00Z","actualEndTime":"2026-11-20T12:52:00Z"}},
			{"id":"clip1","snippet":{"title":"動画","publishedAt":"2026-11-10T09:00:00Z","liveBroadcastContent":"none","thumbnails":{"default":{"url":"d.jpg"}}}}
		]}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server, &calls
}

func TestYouTubeRecentVideos(t *testing.T) {
	server, calls := fakeYouTubeAPI(t)
	youtube := services.NewYouTubeAPI("key", server.URL+"/")

	videos, err := youtube.RecentVideos(t.Context(), "https://www.youtube.com/@miki", 25)
	require.NoError(t, err)
	require.Len(t, videos, 4)
	assert.Equal(t, []string{"channels?@miki", "playlistItems?UUmiki&max=25", "videos?live1,soon1,done1,clip1"}, *calls, "検索は使わず、3 回の安い呼び出しで取る")

	live, soon, done, clip := videos[0], videos[1], videos[2], videos[3]
	assert.Equal(t, constants.StreamLive, live.Status)
	assert.Equal(t, "配信中", live.Title)
	assert.Equal(t, "m.jpg", live.ThumbnailURL, "一覧にちょうどいい大きさを選ぶ")
	require.NotNil(t, live.StartedAt)
	assert.Nil(t, live.EndedAt)

	assert.Equal(t, constants.StreamUpcoming, soon.Status)
	assert.Equal(t, "h.jpg", soon.ThumbnailURL)
	require.NotNil(t, soon.ScheduledAt)
	assert.Equal(t, "2026-11-22T11:00:00Z", soon.ScheduledAt.UTC().Format("2006-01-02T15:04:05Z"))
	assert.Nil(t, soon.StartedAt)

	assert.Equal(t, constants.StreamArchive, done.Status)
	assert.Empty(t, done.ThumbnailURL)
	require.NotNil(t, done.EndedAt)

	assert.Equal(t, constants.StreamArchive, clip.Status)
	assert.Nil(t, clip.ScheduledAt, "配信でない動画には予定時刻が無い")
	assert.Equal(t, "d.jpg", clip.ThumbnailURL)
}

func TestYouTubeChannelURLForms(t *testing.T) {
	server, calls := fakeYouTubeAPI(t)
	youtube := services.NewYouTubeAPI("key", server.URL)

	for _, channelURL := range []string{"https://youtube.com/@miki", " https://www.youtube.com/@miki/streams ", "https://m.youtube.com/channel/UCmiki", "https://www.youtube.com/channel/UCmiki/videos"} {
		videos, err := youtube.RecentVideos(t.Context(), channelURL, 5)
		require.NoError(t, err, channelURL)
		assert.Len(t, videos, 4, channelURL)
	}
	assert.Contains(t, *calls, "channels?UCmiki")

	for _, notChannel := range []string{"https://x.com/@miki", "https://www.youtube.com/watch?v=abc", "https://www.youtube.com/", "https://www.youtube.com/@", "not a url"} {
		_, err := youtube.RecentVideos(t.Context(), notChannel, 5)
		assert.ErrorIs(t, err, services.ErrNotYouTubeChannel, notChannel)
	}
}

func TestYouTubeFailures(t *testing.T) {
	server, _ := fakeYouTubeAPI(t)

	_, err := services.NewYouTubeAPI("key", server.URL).RecentVideos(t.Context(), "https://www.youtube.com/@nobody", 5)
	assert.ErrorContains(t, err, "channel not found")

	videos, err := services.NewYouTubeAPI("key", server.URL).RecentVideos(t.Context(), "https://www.youtube.com/@empty", 5)
	require.NoError(t, err)
	assert.Empty(t, videos, "動画の無いチャンネルは、エラーではなく空")

	_, err = services.NewYouTubeAPI("wrong-secret-key", server.URL).RecentVideos(t.Context(), "https://www.youtube.com/@miki", 5)
	assert.ErrorContains(t, err, "status 403")

	server.Close()
	_, err = services.NewYouTubeAPI("wrong-secret-key", server.URL).RecentVideos(t.Context(), "https://www.youtube.com/@miki", 5)
	require.Error(t, err)
	assert.False(t, strings.Contains(err.Error(), "wrong-secret-key"), "エラーの文にキーを残さない: %v", err)
}
