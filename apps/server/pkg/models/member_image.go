package models

import "gorm.io/gorm"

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
