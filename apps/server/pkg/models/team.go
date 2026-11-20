package models

import "strings"

// Team はリーグに参加しているチーム。推しコメの集計対象になる。
type Team struct {
	Model
	Slug string `gorm:"uniqueIndex;not null" json:"slug" validate:"required,slug"`
	Name string `gorm:"not null" json:"name" validate:"required,max=100"`
	// このチームへの推しコメと判定する文言 (例: 「彩華推し」)。
	// コメントのどこかにこの文言がそのまま含まれていれば、前後に何が付いていてもよい
	Phrase string `gorm:"not null" json:"phrase" validate:"required,max=100"`
	// このサイトのチーム (彩華爛漫) かどうか。サイトに出すのはこのチームへの推しコメだけ。1 チームだけに付ける
	IsOwn bool `gorm:"not null" json:"is_own"`
}

// TeamWritable は管理画面から書ける列。
var TeamWritable = []string{"Slug", "Name", "Phrase", "IsOwn"}

func (t *Team) Normalize() {
	t.Slug = strings.TrimSpace(t.Slug)
	t.Name = strings.TrimSpace(t.Name)
	t.Phrase = strings.TrimSpace(t.Phrase)
}
