package handlers

import (
	"github.com/gofiber/fiber/v3"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
)

// AboutHandler はチーム紹介の文章。行は 1 つだけなので、ID は取らない。
type AboutHandler struct {
	*BaseHandler
}

func NewAboutHandler() *AboutHandler {
	return &AboutHandler{BaseHandler: NewBaseHandler()}
}

func (h *AboutHandler) Get(c fiber.Ctx) error {
	about, err := models.FindAbout(c.Context(), appctx.From(c).DB())
	if err != nil {
		return err
	}
	return c.JSON(about)
}

func (h *AboutHandler) Update(c fiber.Ctx) error {
	var input models.About
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	current, err := models.FindAbout(c.Context(), appctx.From(c).DB())
	if err != nil {
		return err
	}
	about, err := replaceWritable(c, current.ID, models.AboutWritable, &input)
	if err != nil {
		return err
	}
	return c.JSON(about)
}
