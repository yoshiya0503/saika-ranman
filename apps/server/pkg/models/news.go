package models

import (
	"strings"
	"time"
)

// News はサイトのニュース 1 件。
type News struct {
	Model
	Title string `gorm:"not null" json:"title" validate:"required,max=200"`
	// 本文。改行はそのまま段落の区切りとして出す
	Body string `gorm:"not null" json:"body" validate:"max=20000"`
	// 画像の URL。画像の API (POST / DELETE /news/:id/image) でだけ変わる
	Image *string `json:"image"`
	// 公開する日時。null なら下書き、未来なら予約 (その時刻になるとサイトに出る)
	PublishedAt *time.Time `gorm:"index" json:"published_at"`
}

// GORM は News を複数形にできず "news" にはなるが、意図を明示しておく。
func (News) TableName() string { return "news" }

// NewsWritable は管理画面から書ける列。
var NewsWritable = []string{"Title", "Body", "PublishedAt"}

func (n *News) Normalize() {
	n.Title = strings.TrimSpace(n.Title)
	n.Body = strings.TrimSpace(n.Body)
}

// IsPublished は、いまサイトに出ているかどうか。
func (n News) IsPublished(now time.Time) bool {
	return n.PublishedAt != nil && !n.PublishedAt.After(now)
}
