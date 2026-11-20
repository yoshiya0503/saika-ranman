package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
)

// TeamHandler は推しコメの集計対象になるチーム (判定する文言を持つ)。
type TeamHandler struct {
	*BaseHandler
}

func NewTeamHandler() *TeamHandler {
	return &TeamHandler{BaseHandler: NewBaseHandler()}
}

// checkOwn は、サイトのチーム (is_own) が 2 つにならないようにする。集計は is_own のチームを 1 つだけ見る。
func (h *TeamHandler) checkOwn(c fiber.Ctx, team models.Team, id uint) error {
	if !team.IsOwn {
		return nil
	}
	count, err := gorm.G[models.Team](appctx.From(c).DB()).Where("is_own AND id <> ?", id).Count(c.Context(), "*")
	if err != nil {
		return err
	}
	if count > 0 {
		return validation.Errorf("another team is already marked as own")
	}
	return nil
}

func (h *TeamHandler) List(c fiber.Ctx) error {
	teams, err := pagination.Find(c, gorm.G[models.Team](appctx.From(c).DB()), "id")
	if err != nil {
		return err
	}
	return c.JSON(teams)
}

func (h *TeamHandler) Get(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	team, err := gorm.G[models.Team](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(team)
}

func (h *TeamHandler) Create(c fiber.Ctx) error {
	var team models.Team
	if err := c.Bind().Body(&team); err != nil {
		return err
	}
	if err := h.checkOwn(c, team, 0); err != nil {
		return err
	}
	if err := gorm.G[models.Team](appctx.From(c).DB()).Create(c.Context(), &team); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(team)
}

func (h *TeamHandler) Update(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.Team
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	if err := h.checkOwn(c, input, id); err != nil {
		return err
	}
	team, err := replaceWritable(c, id, models.TeamWritable, &input)
	if err != nil {
		return err
	}
	return c.JSON(team)
}

// Delete はチームを消す。そのチームへの推しコメが残っていると消せない (400)。
func (h *TeamHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	if err := deleteByID[models.Team](c, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
