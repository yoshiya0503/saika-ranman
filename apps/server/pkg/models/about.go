package models

import (
	"context"
	"strings"

	"github.com/samber/lo"
	"gorm.io/gorm"
)

// OshiReward は推しコメの特典 1 つ。「3回|オリジナルスマホ壁紙」のような、回数と内容。
type OshiReward struct {
	Label string `json:"label" validate:"max=100"`
	Value string `json:"value" validate:"max=500"`
}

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
	// 推しコメの特典。並び順どおりに出す
	OshiRewards []OshiReward `gorm:"type:jsonb;serializer:json;not null" json:"oshi_rewards" validate:"dive"`
	// いちばんの特典 (総数で決まるものなど)。回数ごとの特典とは別に、大きく出す。Title が空なら出さない
	OshiSpecialTitle       string `gorm:"not null" json:"oshi_special_title" validate:"max=200"`
	OshiSpecialDescription string `gorm:"not null" json:"oshi_special_description" validate:"max=1000"`
	// 特典の下に添える文 (受け取り方など)
	OshiRewardNote string `gorm:"not null" json:"oshi_reward_note" validate:"max=2000"`
}

func (About) TableName() string { return "about" }

// AboutWritable は管理画面から書ける列。
var AboutWritable = []string{"Summary", "Description", "LeagueName", "LeagueURL", "LeagueDescription", "OshiDescription", "OshiRewards", "OshiSpecialTitle", "OshiSpecialDescription", "OshiRewardNote"}

func (a *About) Normalize() {
	a.Summary = strings.TrimSpace(a.Summary)
	a.Description = strings.TrimSpace(a.Description)
	a.LeagueName = strings.TrimSpace(a.LeagueName)
	a.LeagueURL = strings.TrimSpace(a.LeagueURL)
	a.LeagueDescription = strings.TrimSpace(a.LeagueDescription)
	a.OshiDescription = strings.TrimSpace(a.OshiDescription)
	a.OshiRewardNote = strings.TrimSpace(a.OshiRewardNote)
	a.OshiSpecialTitle = strings.TrimSpace(a.OshiSpecialTitle)
	a.OshiSpecialDescription = strings.TrimSpace(a.OshiSpecialDescription)
	// 回数も内容もない行は捨てる。応答で null ではなく [] になる
	a.OshiRewards = lo.FilterMap(a.OshiRewards, func(r OshiReward, _ int) (OshiReward, bool) {
		r.Label, r.Value = strings.TrimSpace(r.Label), strings.TrimSpace(r.Value)
		return r, r.Label != "" || r.Value != ""
	})
}

// FindAbout はチーム紹介の 1 行を返す。行はマイグレーションで入るが、無ければ空の行を作る。
func FindAbout(ctx context.Context, db *gorm.DB) (About, error) {
	about := About{OshiRewards: []OshiReward{}}
	err := db.WithContext(ctx).Order("id").FirstOrCreate(&about).Error
	return about, err
}
