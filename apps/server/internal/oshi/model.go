package oshi

import "time"

// Team はリーグに参加しているチーム。推しコメの集計対象になる。
type Team struct {
	ID   uint `gorm:"primaryKey"`
	Slug string
	Name string
	// Phrase はこのチームへの推しコメと判定する文言(例: 「彩華推し」)。
	// コメントのどこかにこの文言がそのまま含まれていれば、前後に何が付いていてもよい。
	Phrase string
	// IsOwn はこのサイトのチーム(彩華爛漫)かどうか。サイトに出すのはこのチームへの推しコメだけ。
	IsOwn     bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Round はリーグ戦の 1 節。推しコメは節ごとに 1 人 1 回だけ数える。
type Round struct {
	ID     uint `gorm:"primaryKey"`
	Season int
	Number int
	// StreamURL はこの節の本配信の URL。
	StreamURL string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Comment は有効になった推しコメ。1 つの節につき 1 人 1 件で、その人の最初の推しコメを残す。
type Comment struct {
	ID      uint `gorm:"primaryKey"`
	RoundID uint
	Round   Round
	TeamID  uint
	Team    Team
	// AuthorChannelID は書いた人の YouTube チャンネル ID。表示名は変えられるので、人の区別にはこちらを使う。
	AuthorChannelID string
	AuthorName      string
	CommentedAt     time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TableName は、他の種類のコメントと紛れないようテーブル名を明示する。
func (Comment) TableName() string { return "oshi_comments" }
