package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/samber/lo"

	"saika-ranman/server/pkg/constants"
)

// ErrNotYouTubeChannel は、URL が YouTube のチャンネルを指していないときのエラー。
var ErrNotYouTubeChannel = errors.New("youtube: not a channel url")

// YouTubeVideo は YouTube の配信や動画 1 本。
type YouTubeVideo struct {
	ID           string
	Title        string
	ThumbnailURL string
	// constants.StreamLive / StreamUpcoming / StreamArchive
	Status      string
	ScheduledAt *time.Time
	StartedAt   *time.Time
	EndedAt     *time.Time
	PublishedAt time.Time
}

// YouTube は配信ポータルに使う YouTube との接続。
type YouTube interface {
	// RecentVideos は、チャンネルの URL (https://www.youtube.com/@handle か /channel/UC...) の、新しいほうから max 本を返す。
	// 配信中と配信予定のものも含む。
	RecentVideos(ctx context.Context, channelURL string, max int) ([]YouTubeVideo, error)
}

// YouTubeAPI は YouTube Data API v3 に繋ぐ。検索 (1 回 100 ユニット) は使わず、
// チャンネル → 投稿の一覧 → 動画の詳細 (それぞれ 1 回 1 ユニット) の順に取る。
type YouTubeAPI struct {
	Key     string
	BaseURL string

	client *http.Client
}

func NewYouTubeAPI(key, baseURL string) *YouTubeAPI {
	return &YouTubeAPI{Key: key, BaseURL: strings.TrimRight(baseURL, "/"), client: &http.Client{Timeout: 15 * time.Second}}
}

func (y *YouTubeAPI) RecentVideos(ctx context.Context, channelURL string, max int) ([]YouTubeVideo, error) {
	filter, err := channelFilter(channelURL)
	if err != nil {
		return nil, err
	}

	// チャンネルの「投稿した動画」の再生リストを引く
	var channels struct {
		Items []struct {
			ContentDetails struct {
				RelatedPlaylists struct {
					Uploads string `json:"uploads"`
				} `json:"relatedPlaylists"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	filter.Set("part", "contentDetails")
	if err := y.get(ctx, "/channels", filter, &channels); err != nil {
		return nil, err
	}
	if len(channels.Items) == 0 {
		return nil, fmt.Errorf("youtube: channel not found: %s", channelURL)
	}

	var playlist struct {
		Items []struct {
			ContentDetails struct {
				VideoID string `json:"videoId"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	query := url.Values{"part": {"contentDetails"}, "playlistId": {channels.Items[0].ContentDetails.RelatedPlaylists.Uploads}, "maxResults": {fmt.Sprint(max)}}
	if err := y.get(ctx, "/playlistItems", query, &playlist); err != nil {
		return nil, err
	}
	if len(playlist.Items) == 0 {
		return []YouTubeVideo{}, nil
	}
	ids := lo.Map(playlist.Items, func(item struct {
		ContentDetails struct {
			VideoID string `json:"videoId"`
		} `json:"contentDetails"`
	}, _ int) string {
		return item.ContentDetails.VideoID
	})

	// 配信の状態と時刻は、動画の詳細にだけ入っている
	var videos struct {
		Items []youtubeVideoItem `json:"items"`
	}
	if err := y.get(ctx, "/videos", url.Values{"part": {"snippet,liveStreamingDetails"}, "id": {strings.Join(ids, ",")}}, &videos); err != nil {
		return nil, err
	}
	return lo.Map(videos.Items, func(item youtubeVideoItem, _ int) YouTubeVideo { return item.video() }), nil
}

type youtubeVideoItem struct {
	ID      string `json:"id"`
	Snippet struct {
		Title                string    `json:"title"`
		PublishedAt          time.Time `json:"publishedAt"`
		LiveBroadcastContent string    `json:"liveBroadcastContent"`
		Thumbnails           map[string]struct {
			URL string `json:"url"`
		} `json:"thumbnails"`
	} `json:"snippet"`
	LiveStreamingDetails struct {
		ScheduledStartTime *time.Time `json:"scheduledStartTime"`
		ActualStartTime    *time.Time `json:"actualStartTime"`
		ActualEndTime      *time.Time `json:"actualEndTime"`
	} `json:"liveStreamingDetails"`
}

func (item youtubeVideoItem) video() YouTubeVideo {
	status := constants.StreamArchive
	switch item.Snippet.LiveBroadcastContent {
	case "live":
		status = constants.StreamLive
	case "upcoming":
		status = constants.StreamUpcoming
	}
	// 一覧に並べるのにちょうどいい大きさから順に、あるものを使う
	thumbnail, _ := lo.Find([]string{"medium", "high", "standard", "default"}, func(size string) bool {
		return item.Snippet.Thumbnails[size].URL != ""
	})
	return YouTubeVideo{
		ID: item.ID, Title: item.Snippet.Title, ThumbnailURL: item.Snippet.Thumbnails[thumbnail].URL, Status: status,
		ScheduledAt: item.LiveStreamingDetails.ScheduledStartTime, StartedAt: item.LiveStreamingDetails.ActualStartTime,
		EndedAt: item.LiveStreamingDetails.ActualEndTime, PublishedAt: item.Snippet.PublishedAt,
	}
}

// channelFilter は、チャンネルの URL を channels API の絞り込み (forHandle か id) にする。
func channelFilter(channelURL string) (url.Values, error) {
	u, err := url.Parse(strings.TrimSpace(channelURL))
	if err != nil || !lo.Contains([]string{"youtube.com", "www.youtube.com", "m.youtube.com"}, strings.ToLower(u.Host)) {
		return nil, ErrNotYouTubeChannel
	}
	first, second, _ := strings.Cut(strings.Trim(u.Path, "/"), "/")
	switch {
	case strings.HasPrefix(first, "@") && len(first) > 1:
		return url.Values{"forHandle": {first}}, nil
	case first == "channel" && second != "":
		return url.Values{"id": {strings.Split(second, "/")[0]}}, nil
	}
	return nil, ErrNotYouTubeChannel
}

func (y *YouTubeAPI) get(ctx context.Context, path string, query url.Values, out any) error {
	query.Set("key", y.Key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, y.BaseURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	res, err := y.client.Do(req)
	if err != nil {
		// エラーの文に URL (キーが入っている) を残さない
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return fmt.Errorf("youtube: GET %s: %w", path, urlErr.Err)
		}
		return fmt.Errorf("youtube: GET %s failed", path)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("youtube: GET %s: status %d", path, res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
