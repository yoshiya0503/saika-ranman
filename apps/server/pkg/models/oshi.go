package models

import "time"

// Team はリーグに参加しているチーム。推しコメの集計対象になる。
type Team struct {
	Model
	Slug string `gorm:"uniqueIndex;not null" json:"slug"`
	Name string `gorm:"not null" json:"name"`
	// このチームへの推しコメと判定する文言 (例: 「彩華推し」)。
	// コメントのどこかにこの文言がそのまま含まれていれば、前後に何が付いていてもよい
	Phrase string `gorm:"not null" json:"phrase"`
	// このサイトのチーム (彩華爛漫) かどうか。サイトに出すのはこのチームへの推しコメだけ
	IsOwn bool `gorm:"not null" json:"is_own"`
}

// Round はリーグ戦の 1 節。推しコメは節ごとに 1 人 1 回だけ数える。
type Round struct {
	Model
	Season int `gorm:"not null;uniqueIndex:idx_rounds_season_number" json:"season"`
	Number int `gorm:"not null;uniqueIndex:idx_rounds_season_number" json:"number"`
	// この節の本配信の URL
	StreamURL string `gorm:"not null" json:"stream_url"`
}

// OshiComment は有効になった推しコメ。1 つの節につき 1 人 1 件で、その人の最初の推しコメを残す。
type OshiComment struct {
	Model
	RoundID uint `gorm:"not null;uniqueIndex:idx_oshi_comments_round_author" json:"round_id"`
	TeamID  uint `gorm:"not null;index" json:"team_id"`
	// 書いた人の YouTube チャンネル ID。表示名は変えられるので、人の区別にはこちらを使う
	AuthorChannelID string    `gorm:"not null;uniqueIndex:idx_oshi_comments_round_author" json:"author_channel_id"`
	AuthorName      string    `gorm:"not null" json:"author_name"`
	CommentedAt     time.Time `gorm:"not null" json:"commented_at"`

	Round *Round `json:"-"`
	Team  *Team  `json:"-"`
}
