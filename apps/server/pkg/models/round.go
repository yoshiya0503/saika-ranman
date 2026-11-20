package models

import "strings"

// Round はリーグ戦の 1 節。推しコメは節ごとに 1 人 1 回だけ数える。
type Round struct {
	Model
	Season int `gorm:"not null;uniqueIndex:idx_rounds_season_number" json:"season" validate:"required,gt=0"`
	Number int `gorm:"not null;uniqueIndex:idx_rounds_season_number" json:"number" validate:"required,gt=0"`
	// この節の本配信の URL
	StreamURL string `gorm:"not null" json:"stream_url" validate:"omitempty,http_url,max=500"`
}

// RoundWritable は管理画面から書ける列。
var RoundWritable = []string{"Season", "Number", "StreamURL"}

func (r *Round) Normalize() {
	r.StreamURL = strings.TrimSpace(r.StreamURL)
}
