package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

// StreamHandler は YouTube から取った配信と動画の確認。内容は YouTube の写しなので、管理画面からは書かない。
type StreamHandler struct {
	*BaseHandler
}

func NewStreamHandler() *StreamHandler {
	return &StreamHandler{BaseHandler: NewBaseHandler()}
}

func (h *StreamHandler) List(c fiber.Ctx) error {
	streams, err := pagination.Find(c, gorm.G[models.Stream](appctx.From(c).DB()).Preload("Member", nil), models.StreamOrder)
	if err != nil {
		return err
	}
	return c.JSON(streams)
}

// Sync は YouTube からいますぐ取り直す (ふだんは設定 streams_sync_interval ごとに自動で取る)。
// YouTube の応答を待つあいだ DB を掴まないよう、全体のトランザクションの外で動く (app.ExternalRoutes)。
func (h *StreamHandler) Sync(c fiber.Ctx) error {
	ctx := appctx.From(c)
	if !ctx.Config().YouTubeEnabled() {
		return validation.Errorf("youtube api key is not configured")
	}
	result, err := services.SyncStreams(c.Context(), ctx.DB(), ctx.YouTube(), ctx.Config().StreamsPerMember)
	if err != nil {
		return err
	}
	return c.JSON(result)
}
