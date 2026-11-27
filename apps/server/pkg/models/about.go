package models

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

// About はチーム紹介の文章。行は 1 つだけで、サイトのトップとチーム紹介のページに出す。
// 文章は、空行が段落の区切りになる。
type About struct {
	Model
	// トップに出す短い紹介
	Summary string `gorm:"not null" json:"summary" validate:"max=1000"`
	// チーム紹介のページの「彩華爛漫とは」
	Description string `gorm:"not null" json:"description" validate:"max=5000"`
	// 参加しているリーグの名前と公式サイト
	LeagueName string `gorm:"not null" json:"league_name" validate:"max=100"`
	LeagueURL  string `gorm:"not null" json:"league_url" validate:"omitempty,http_url,max=500"`
	// 「(リーグ)とは」
	LeagueDescription string `gorm:"not null" json:"league_description" validate:"max=5000"`
	// 「推しコメとは」。合言葉そのものは、サイトのチーム (Team.IsOwn) の Phrase を出す
	OshiDescription string `gorm:"not null" json:"oshi_description" validate:"max=5000"`
}

func (About) TableName() string { return "about" }

// AboutWritable は管理画面から書ける列。
var AboutWritable = []string{"Summary", "Description", "LeagueName", "LeagueURL", "LeagueDescription", "OshiDescription"}

func (a *About) Normalize() {
	a.Summary = strings.TrimSpace(a.Summary)
	a.Description = strings.TrimSpace(a.Description)
	a.LeagueName = strings.TrimSpace(a.LeagueName)
	a.LeagueURL = strings.TrimSpace(a.LeagueURL)
	a.LeagueDescription = strings.TrimSpace(a.LeagueDescription)
	a.OshiDescription = strings.TrimSpace(a.OshiDescription)
}

// FindAbout はチーム紹介の 1 行を返す。行はマイグレーションで入るが、無ければ空の行を作る。
func FindAbout(ctx context.Context, db *gorm.DB) (About, error) {
	var about About
	err := db.WithContext(ctx).Order("id").FirstOrCreate(&about).Error
	return about, err
}
