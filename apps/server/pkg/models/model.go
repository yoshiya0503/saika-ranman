// Package models は GORM のモデル。API のリクエストとレスポンスにもそのまま使う (validate タグはここに書く)。
// 主語がそのモデル 1 つの処理は、モデルのメソッドに置く。
package models

import "time"

type Model struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"not null;<-:create" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`
}
