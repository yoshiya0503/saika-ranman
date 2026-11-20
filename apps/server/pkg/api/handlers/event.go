package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

// ListEvents は予定を早い順に返す。
//
//	?upcoming=true  まだ終わっていないものだけ (終わる日時が無ければ、始まる日時で見る)
//	?kind=match     種類で絞る (match / stream / event)
func ListEvents(c fiber.Ctx) error {
	var q pagination.Query[models.Event] = gorm.G[models.Event](appctx.From(c).DB())
	if fiber.Query[bool](c, "upcoming") {
		q = q.Where("COALESCE(ends_at, starts_at) >= ?", time.Now())
	}
	if kind := c.Query("kind"); kind != "" {
		q = q.Where("kind = ?", kind)
	}
	events, err := pagination.Find(c, q, "starts_at, id")
	if err != nil {
		return err
	}
	return c.JSON(events)
}
