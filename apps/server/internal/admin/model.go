// Package admin は管理画面のログインと、管理画面に入れる人の管理を扱う。
package admin

import "time"

// 管理者の権限。
const (
	// RoleOwner は管理者の承認や停止もできる。
	RoleOwner = "owner"
	// RoleEditor はサイトの内容を編集できる。
	RoleEditor = "editor"
)

// 管理者の状態。管理画面に入れるのは active だけ。
const (
	// StatusPending は、Discord でログインしたが、まだ承認されていない状態。
	StatusPending   = "pending"
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

// User は管理画面に入れる人。Discord のアカウントで見分ける。
type User struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	DiscordID string     `json:"discord_id"`
	Name      string     `json:"name"`
	AvatarURL string     `json:"avatar_url"`
	Role      string     `json:"role"`
	Status    string     `json:"status"`
	LoginAt   *time.Time `json:"login_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (User) TableName() string { return "admin_users" }

// Session はログイン状態。Cookie にはトークンを入れ、DB にはそのハッシュだけを持つ。
type Session struct {
	ID          uint `gorm:"primaryKey"`
	TokenHash   string
	AdminUserID uint
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

func (Session) TableName() string { return "admin_sessions" }
