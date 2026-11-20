package models

import "time"

// Stream はメンバーの YouTube の配信や動画 1 本。YouTube から定期的に取って写したもの
// (services.SyncStreams)。管理画面からは書かない。
type Stream struct {
	Model
	MemberID uint `gorm:"not null;<-:create;index" json:"member_id"`
	// YouTube の動画 ID。https://www.youtube.com/watch?v=<video_id>
	VideoID      string `gorm:"uniqueIndex;not null" json:"video_id"`
	Title        string `gorm:"not null" json:"title"`
	ThumbnailURL string `gorm:"not null" json:"thumbnail_url"`
	// live (配信中) / upcoming (配信予定) / archive (終わった配信、動画)
	Status string `gorm:"not null" json:"status"`
	// 配信の予定時刻。配信でない動画は null
	ScheduledAt *time.Time `json:"scheduled_at"`
	StartedAt   *time.Time `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at"`
	PublishedAt time.Time  `gorm:"not null" json:"published_at"`

	Member *Member `gorm:"constraint:OnDelete:CASCADE" json:"member,omitempty"`
}

// StreamOrder は配信ポータルの並び。配信中、配信予定 (近い順)、終わったもの (新しい順)。
const StreamOrder = `CASE status WHEN 'live' THEN 0 WHEN 'upcoming' THEN 1 ELSE 2 END,
	CASE WHEN status = 'upcoming' THEN scheduled_at END,
	COALESCE(started_at, published_at) DESC, id`
