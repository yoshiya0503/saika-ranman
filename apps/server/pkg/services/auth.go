package services

import (
	"context"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
)

// SignIn は Discord でログインしてきた人を管理者として記録して返す。
//
// 初めての人は pending で登録するだけで、管理画面には入れない。オーナーが承認すると入れるようになる。
// ownerIDs (設定 admin_owner_discord_ids) に入っている人だけは、オーナーとして入れる。
// すでにいる人は、名前とアイコンと最終ログインだけ更新する (権限と状態は変えない)。
func SignIn(ctx context.Context, db *gorm.DB, profile DiscordProfile, ownerIDs []string) (models.Admin, error) {
	now := time.Now()
	admin := models.Admin{
		DiscordID: profile.ID, Name: profile.Name, AvatarURL: profile.AvatarURL,
		Role: constants.RoleEditor, Status: constants.StatusPending, LoginAt: &now,
	}
	upsert := clause.OnConflict{
		Columns:   []clause.Column{{Name: "discord_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "avatar_url", "login_at", "updated_at"}),
	}
	if err := gorm.G[models.Admin](db, upsert).Create(ctx, &admin); err != nil {
		return models.Admin{}, err
	}
	rows := gorm.G[models.Admin](db).Where("discord_id = ?", profile.ID)

	// 設定でオーナーに指定された人は、登録済みでもオーナーとして入れるようにする
	if lo.Contains(ownerIDs, profile.ID) {
		owner := models.Admin{Role: constants.RoleOwner, Status: constants.StatusActive}
		if _, err := rows.Select("role", "status").Updates(ctx, owner); err != nil {
			return models.Admin{}, err
		}
	}
	return rows.First(ctx)
}
