package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
)

// StreamsSyncResult は配信の取り直しの結果。
type StreamsSyncResult struct {
	// 取りにいったメンバー (リンクに YouTube のチャンネルがある人) の数
	Members int `json:"members"`
	// そのうち、取れなかったメンバーの数
	Failed int `json:"failed"`
	// いま持っている配信と動画の数
	Streams int `json:"streams"`
}

// SyncStreams は、メンバーのリンクにある YouTube のチャンネルから配信と動画を取り、streams を今の内容に合わせる。
// メンバーごとに、新しいほうから perMember 本を持つ (それより古くなったものは消す)。
// 1 人が取れなくても、ほかの人は進める (取れなかった人のぶんは、前に取った内容のまま残す)。
//
// YouTube の応答を待つあいだ DB を掴まないよう、トランザクションの外の接続で呼ぶ。
func SyncStreams(ctx context.Context, db *gorm.DB, youtube YouTube, perMember int) (StreamsSyncResult, error) {
	var result StreamsSyncResult
	members, err := gorm.G[models.Member](db).Find(ctx)
	if err != nil {
		return result, err
	}

	for _, member := range members {
		link, ok := lo.Find(member.Links, func(l models.MemberLink) bool { return l.Kind == constants.LinkYouTube })
		if !ok {
			continue
		}
		result.Members++
		videos, err := youtube.RecentVideos(ctx, link.URL, perMember)
		if err != nil {
			result.Failed++
			slog.Warn("failed to fetch streams", "member", member.Slug, "error", err)
			continue
		}
		if err := replaceStreams(ctx, db, member.ID, videos); err != nil {
			return result, err
		}
	}
	// リンクから YouTube を外したメンバーのぶんも含めて、数え直す
	count, err := gorm.G[models.Stream](db).Count(ctx, "*")
	result.Streams = int(count)
	return result, err
}

// replaceStreams は、メンバーの streams を videos の内容にする (あれば更新、なければ追加、videos に無いものは削除)。
func replaceStreams(ctx context.Context, db *gorm.DB, memberID uint, videos []YouTubeVideo) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ids := lo.Map(videos, func(v YouTubeVideo, _ int) string { return v.ID })
		stale := gorm.G[models.Stream](tx).Where("member_id = ?", memberID)
		if len(ids) > 0 {
			stale = stale.Where("video_id NOT IN ?", ids)
		}
		if _, err := stale.Delete(ctx); err != nil {
			return err
		}
		if len(videos) == 0 {
			return nil
		}
		streams := lo.Map(videos, func(v YouTubeVideo, _ int) models.Stream {
			return models.Stream{
				MemberID: memberID, VideoID: v.ID, Title: v.Title, ThumbnailURL: v.ThumbnailURL, Status: v.Status,
				ScheduledAt: v.ScheduledAt, StartedAt: v.StartedAt, EndedAt: v.EndedAt, PublishedAt: v.PublishedAt,
			}
		})
		upsert := clause.OnConflict{
			Columns:   []clause.Column{{Name: "video_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"title", "thumbnail_url", "status", "scheduled_at", "started_at", "ended_at", "published_at", "updated_at"}),
		}
		return tx.Clauses(upsert).Create(&streams).Error
	})
}

// RunStreamsSync は、起動したときと、そのあと interval ごとに SyncStreams を走らせる。ctx が終わるまで戻らない。
func RunStreamsSync(ctx context.Context, db *gorm.DB, youtube YouTube, perMember int, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		result, err := SyncStreams(ctx, db, youtube, perMember)
		switch {
		case errors.Is(err, context.Canceled):
			return
		case err != nil:
			slog.Error("streams sync failed", "error", err)
		default:
			slog.Info("streams synced", "members", result.Members, "failed", result.Failed, "streams", result.Streams)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
