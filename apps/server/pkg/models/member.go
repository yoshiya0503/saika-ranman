package models

import (
	"strings"

	"github.com/samber/lo"
	"gorm.io/gorm"
)

// MemberDetail は「誕生日|6月7日」のような、見出しと内容の 1 行。
type MemberDetail struct {
	Label string `json:"label" validate:"max=100"`
	Value string `json:"value" validate:"max=500"`
}

// MemberLink はメンバーの外部リンク。
type MemberLink struct {
	Kind string `json:"kind" validate:"required,oneof=youtube x raidori booth other"`
	// 表示名。Kind が other のときに使う
	Label string `json:"label" validate:"max=100"`
	// javascript: などをサイトに出さないよう、http(s) だけ受け付ける
	URL string `json:"url" validate:"required,http_url,max=500"`
}

// Member はチームのメンバー。
type Member struct {
	Model
	// URL に使う名前。/members/<slug>/
	Slug string `gorm:"uniqueIndex;not null" json:"slug" validate:"required,slug"`
	Name string `gorm:"not null" json:"name" validate:"required,max=100"`
	// 二つ名 (四字熟語)
	Title   string `gorm:"not null" json:"title" validate:"max=100"`
	Profile string `gorm:"not null" json:"profile" validate:"max=5000"`
	// イメージカラー (#rrggbb)
	Color   string         `gorm:"not null" json:"color" validate:"omitempty,color"`
	Details []MemberDetail `gorm:"type:jsonb;serializer:json;not null" json:"details" validate:"dive"`
	Links   []MemberLink   `gorm:"type:jsonb;serializer:json;not null" json:"links" validate:"dive"`
	// 一覧での並び順。小さいほうが先
	SortOrder int `gorm:"not null" json:"sort_order"`
	// トップの整列での並び順 (左から)。小さいほうが左
	HeroOrder int `gorm:"not null" json:"hero_order"`

	// 立ち絵。並び順どおり。1 枚目を一覧のカードやトップに使う。
	// 画像の API (/members/:id/images) でだけ変わり、メンバーを消すと一緒に消える
	Images []MemberImage `gorm:"constraint:OnDelete:CASCADE" json:"images"`
}

// MemberImage はメンバーの立ち絵 1 枚。
type MemberImage struct {
	Model
	MemberID uint   `gorm:"not null;<-:create;index" json:"member_id"`
	Image    string `gorm:"not null" json:"image"`
	// メンバーの中での並び順。小さいほうが先
	SortOrder int `gorm:"not null" json:"sort_order"`
}

// MemberImageOrder は立ち絵の並べ替えの入力 (PUT /members/:id/images/order)。並べたい順の ID を全部送る。
type MemberImageOrder struct {
	IDs []uint `json:"ids" validate:"required,min=1,unique"`
}

// WithImages は立ち絵を並び順で一緒に読む。
func WithImages(db gorm.PreloadBuilder) error {
	db.Order("sort_order, id")
	return nil
}

// MemberWritable は管理画面から書ける列。更新はこの列だけを、ゼロ値 (空文字、空の一覧) も含めて書く。
var MemberWritable = []string{"Slug", "Name", "Title", "Profile", "Color", "Details", "Links", "SortOrder", "HeroOrder"}

// Normalize は検証の前に呼ばれる。前後の空白を落とし、空の行 (見出しも内容もない詳細、URL のないリンク) を捨てる。
func (m *Member) Normalize() {
	m.Slug = strings.TrimSpace(m.Slug)
	m.Name = strings.TrimSpace(m.Name)
	m.Title = strings.TrimSpace(m.Title)
	m.Profile = strings.TrimSpace(m.Profile)
	m.Color = strings.TrimSpace(m.Color)

	m.Details = lo.FilterMap(m.Details, func(d MemberDetail, _ int) (MemberDetail, bool) {
		d.Label, d.Value = strings.TrimSpace(d.Label), strings.TrimSpace(d.Value)
		return d, d.Label != "" || d.Value != ""
	})
	m.Links = lo.FilterMap(m.Links, func(l MemberLink, _ int) (MemberLink, bool) {
		l.Kind, l.Label, l.URL = strings.TrimSpace(l.Kind), strings.TrimSpace(l.Label), strings.TrimSpace(l.URL)
		return l, l.URL != ""
	})
	// 立ち絵は入力からは受け取らない (binding が捨てている)。応答で null ではなく [] になるようにする
	m.Images = []MemberImage{}
}
