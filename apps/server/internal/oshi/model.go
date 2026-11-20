package oshi

import "time"

// Team はリーグに参加しているチーム。推しコメの集計対象になる。
type Team struct {
	ID   uint   `gorm:"primaryKey"`
	Slug string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
	// Phrase はこのチームへの推しコメと判定する文言(例: 「彩華推し」)。
	// コメントのどこかにこの文言がそのまま含まれていれば、前後に何が付いていてもよい。
	Phrase string `gorm:"not null"`
	// IsOwn はこのサイトのチーム(彩華爛漫)かどうか。サイトに出すのはこのチームへの推しコメだけ。
	IsOwn     bool `gorm:"not null;default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Round はリーグ戦の 1 節。推しコメは節ごとに 1 人 1 回だけ数える。
type Round struct {
	ID     uint `gorm:"primaryKey"`
	Season int  `gorm:"not null;uniqueIndex:idx_rounds_season_number"`
	Number int  `gorm:"not null;uniqueIndex:idx_rounds_season_number"`
	// StreamURL はこの節の本配信の URL。
	StreamURL string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Comment は有効になった推しコメ。1 つの節につき 1 人 1 件で、その人の最初の推しコメを残す。
type Comment struct {
	ID      uint `gorm:"primaryKey"`
	RoundID uint `gorm:"not null;uniqueIndex:idx_oshi_comments_round_author"`
	Round   Round
	TeamID  uint `gorm:"not null;index"`
	Team    Team
	// AuthorChannelID は書いた人の YouTube チャンネル ID。表示名は変えられるので、人の区別にはこちらを使う。
	AuthorChannelID string    `gorm:"not null;uniqueIndex:idx_oshi_comments_round_author"`
	AuthorName      string    `gorm:"not null"`
	CommentedAt     time.Time `gorm:"not null"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TableName は、他の種類のコメントと紛れないようテーブル名を明示する。
func (Comment) TableName() string { return "oshi_comments" }

// Models はこのパッケージが使うテーブルのモデル。
func Models() []any {
	return []any{&Team{}, &Round{}, &Comment{}}
}
