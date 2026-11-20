package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

// ListStreams はメンバーの配信と動画を、配信中、配信予定 (近い順)、終わったもの (新しい順) の順に返す。
// ?status=live のように状態で絞れる。誰の配信かは member に入る。
func ListStreams(c fiber.Ctx) error {
	var q pagination.Query[models.Stream] = gorm.G[models.Stream](appctx.From(c).DB()).Preload("Member", nil)
	if status := c.Query("status"); status != "" {
		q = q.Where("status = ?", status)
	}
	streams, err := pagination.Find(c, q, models.StreamOrder)
	if err != nil {
		return err
	}
	return c.JSON(streams)
}
