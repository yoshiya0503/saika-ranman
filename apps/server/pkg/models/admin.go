package models

import (
	"time"

	"saika-ranman/server/pkg/constants"
)

// Admin は管理画面に入れる人。Discord のアカウントで見分ける。
// 行は Discord でログインしたときにできる。管理画面から変えられるのは権限と状態だけ。
type Admin struct {
	Model
	DiscordID string     `gorm:"uniqueIndex;not null;<-:create" json:"discord_id"`
	Name      string     `gorm:"not null" json:"name"`
	AvatarURL string     `gorm:"not null" json:"avatar_url"`
	Role      string     `gorm:"not null" json:"role"`
	Status    string     `gorm:"not null" json:"status"`
	LoginAt   *time.Time `json:"login_at"`
}

// AdminAccess は管理画面から変えられる項目 (PUT /admins/:id の入力)。
type AdminAccess struct {
	Role   string `json:"role" validate:"required,oneof=owner editor"`
	Status string `json:"status" validate:"required,oneof=pending active suspended"`
}

func (a Admin) IsOwner() bool {
	return a.Role == constants.RoleOwner
}

func (a Admin) IsActive() bool {
	return a.Status == constants.StatusActive
}
