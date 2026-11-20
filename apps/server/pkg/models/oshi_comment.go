package models

import "time"

// OshiComment は有効になった推しコメ。1 つの節につき 1 人 1 件で、その人の最初の推しコメを残す。
// 行は取り込み (services.ImportOshiComments) でできる。管理画面からは見ることと消すことだけができる。
type OshiComment struct {
	Model
	RoundID uint `gorm:"not null;uniqueIndex:idx_oshi_comments_round_author" json:"round_id"`
	TeamID  uint `gorm:"not null;index" json:"team_id"`
	// 書いた人の YouTube チャンネル ID。表示名は変えられるので、人の区別にはこちらを使う
	AuthorChannelID string    `gorm:"not null;uniqueIndex:idx_oshi_comments_round_author" json:"author_channel_id"`
	AuthorName      string    `gorm:"not null" json:"author_name"`
	CommentedAt     time.Time `gorm:"not null" json:"commented_at"`

	Round *Round `json:"round,omitempty"`
	Team  *Team  `json:"team,omitempty"`
}
