package handlers

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

// RoundHandler はリーグ戦の節と、その節のチャットの取り込み。
type RoundHandler struct {
	*BaseHandler
}

func NewRoundHandler() *RoundHandler {
	return &RoundHandler{BaseHandler: NewBaseHandler()}
}

func (h *RoundHandler) List(c fiber.Ctx) error {
	rounds, err := pagination.Find(c, gorm.G[models.Round](appctx.From(c).DB()), "season DESC, number DESC")
	if err != nil {
		return err
	}
	return c.JSON(rounds)
}

func (h *RoundHandler) Get(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	round, err := gorm.G[models.Round](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(round)
}

func (h *RoundHandler) Create(c fiber.Ctx) error {
	var round models.Round
	if err := c.Bind().Body(&round); err != nil {
		return err
	}
	if err := gorm.G[models.Round](appctx.From(c).DB()).Create(c.Context(), &round); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(round)
}

func (h *RoundHandler) Update(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.Round
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	round, err := replaceWritable(c, id, models.RoundWritable, &input)
	if err != nil {
		return err
	}
	return c.JSON(round)
}

// Delete は節を消す。その節の推しコメが残っていると消せない (400)。
func (h *RoundHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	if err := deleteByID[models.Round](c, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ImportComments は本配信のチャットの CSV (multipart の file) から推しコメを拾い、この節の集計に加える。
// 同じ CSV を何度取り込んでも、1 人 1 節 1 件 (いちばん早いコメント) のまま変わらない。
func (h *RoundHandler) ImportComments(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	ctx := appctx.From(c)
	if _, err := gorm.G[models.Round](ctx.DB()).Where("id = ?", id).First(c.Context()); err != nil {
		return err
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return validation.Errorf("file is required")
	}
	f, err := fileHeader.Open()
	if err != nil {
		return validation.Errorf("failed to open uploaded file")
	}
	defer func() { _ = f.Close() }()

	// 時差のない時刻は日本時間として読む
	messages, err := services.ParseChatCSV(f, time.FixedZone("JST", 9*60*60))
	if err != nil {
		return err
	}
	result, err := services.ImportOshiComments(c.Context(), ctx.DB(), id, messages)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

// ImportNames は、推しコメしてくれた人の名前の一覧 (names に、1 行に 1 人) を、サイトのチームへの推しコメとしてこの節に加える。
// 同じ一覧を何度入れても、すでにいる人は増えない。
func (h *RoundHandler) ImportNames(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	ctx := appctx.From(c)
	if _, err := gorm.G[models.Round](ctx.DB()).Where("id = ?", id).First(c.Context()); err != nil {
		return err
	}
	var input struct {
		Names string `json:"names"`
	}
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	names := services.SupporterNames(input.Names)
	if len(names) == 0 {
		return validation.Errorf("names is required")
	}
	result, err := services.ImportSupporterNames(c.Context(), ctx.DB(), id, names)
	if errors.Is(err, services.ErrNoOwnTeam) {
		return validation.Errorf("own team is not registered")
	}
	if err != nil {
		return err
	}
	return c.JSON(result)
}
