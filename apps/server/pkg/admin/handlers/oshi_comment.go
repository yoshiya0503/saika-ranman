package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

// OshiCommentHandler は取り込まれた推しコメの確認と取り消し。足すのは節の取り込み (RoundHandler.ImportComments) から。
type OshiCommentHandler struct {
	*BaseHandler
}

func NewOshiCommentHandler() *OshiCommentHandler {
	return &OshiCommentHandler{BaseHandler: NewBaseHandler()}
}

// List は推しコメを新しい節から、節の中では早い順に返す。?round_id= と ?team_id= で絞れる。
func (h *OshiCommentHandler) List(c fiber.Ctx) error {
	var q pagination.Query[models.OshiComment] = gorm.G[models.OshiComment](appctx.From(c).DB()).
		Preload("Round", nil).Preload("Team", nil)
	if roundID := fiber.Query[uint](c, "round_id", 0); roundID != 0 {
		q = q.Where("round_id = ?", roundID)
	}
	if teamID := fiber.Query[uint](c, "team_id", 0); teamID != 0 {
		q = q.Where("team_id = ?", teamID)
	}
	comments, err := pagination.Find(c, q, "round_id DESC, commented_at, id")
	if err != nil {
		return err
	}
	return c.JSON(comments)
}

func (h *OshiCommentHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	if err := deleteByID[models.OshiComment](c, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
