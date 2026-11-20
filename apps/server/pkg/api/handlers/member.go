// Package handlers はサイト向け (/api/v1) の HTTP ハンドラ。誰でも読める。
package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
)

// ListMembers はメンバーを一覧の並び順で、立ち絵と一緒に全員返す。
func ListMembers(c fiber.Ctx) error {
	members, err := gorm.G[models.Member](appctx.From(c).DB()).Preload("Images", models.WithImages).Order("sort_order, id").Find(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(members)
}
