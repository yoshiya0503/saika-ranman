package models

import (
	"strings"
	"time"
)

// Event は予定 1 件。リーグ戦の日、配信、イベントを同じ表で持ち、サイトのスケジュールとイベントに出す。
type Event struct {
	Model
	// match (リーグ戦) / stream (配信) / event (イベント)
	Kind        string    `gorm:"not null" json:"kind" validate:"required,oneof=match stream event"`
	Title       string    `gorm:"not null" json:"title" validate:"required,max=200"`
	Description string    `gorm:"not null" json:"description" validate:"max=5000"`
	StartsAt    time.Time `gorm:"not null;index" json:"starts_at" validate:"required"`
	// 終わる日時。決まっていなければ null
	EndsAt *time.Time `json:"ends_at" validate:"omitempty,gtfield=StartsAt"`
	// 配信や告知の URL
	URL string `gorm:"not null" json:"url" validate:"omitempty,http_url,max=500"`
}

// EventWritable は管理画面から書ける列。
var EventWritable = []string{"Kind", "Title", "Description", "StartsAt", "EndsAt", "URL"}

func (e *Event) Normalize() {
	e.Title = strings.TrimSpace(e.Title)
	e.Description = strings.TrimSpace(e.Description)
	e.URL = strings.TrimSpace(e.URL)
}
