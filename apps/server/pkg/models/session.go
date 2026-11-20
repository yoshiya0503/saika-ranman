package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"gorm.io/gorm"

	"saika-ranman/server/pkg/constants"
)

// Session は管理画面のログイン状態。
type Session struct {
	ID        uint      `gorm:"primaryKey"`
	TokenHash string    `gorm:"uniqueIndex;not null"`
	AdminID   uint      `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`

	Admin *Admin `gorm:"constraint:OnDelete:CASCADE"`
}

func (Session) TableName() string { return "admin_sessions" }

// StartSession はログイン状態を作り、Cookie に入れるトークンを返す。DB にはトークンのハッシュだけを持つ。
func (a Admin) StartSession(ctx context.Context, db *gorm.DB, ttl time.Duration) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	session := Session{TokenHash: hashToken(token), AdminID: a.ID, ExpiresAt: time.Now().Add(ttl)}
	if err := gorm.G[Session](db).Create(ctx, &session); err != nil {
		return "", err
	}
	return token, nil
}

// AdminBySession はトークンからログイン中の管理者を返す。
// トークンが無い・期限切れ・管理者が active でないときは gorm.ErrRecordNotFound。
func AdminBySession(ctx context.Context, db *gorm.DB, token string) (Admin, error) {
	if token == "" {
		return Admin{}, gorm.ErrRecordNotFound
	}
	var admin Admin
	err := db.WithContext(ctx).
		Joins("JOIN admin_sessions ON admin_sessions.admin_id = admins.id").
		Where("admin_sessions.token_hash = ? AND admin_sessions.expires_at > ?", hashToken(token), time.Now()).
		Where("admins.status = ?", constants.StatusActive).
		First(&admin).Error
	return admin, err
}

// EndSession はトークンのログイン状態を消す (ログアウト)。
func EndSession(ctx context.Context, db *gorm.DB, token string) error {
	_, err := gorm.G[Session](db).Where("token_hash = ?", hashToken(token)).Delete(ctx)
	return err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
