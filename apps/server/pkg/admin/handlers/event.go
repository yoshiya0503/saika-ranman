package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

// EventHandler は予定 (リーグ戦、配信、イベント)。
type EventHandler struct {
	*BaseHandler
}

func NewEventHandler() *EventHandler {
	return &EventHandler{BaseHandler: NewBaseHandler()}
}

func (h *EventHandler) List(c fiber.Ctx) error {
	events, err := pagination.Find(c, gorm.G[models.Event](appctx.From(c).DB()), "starts_at DESC, id DESC")
	if err != nil {
		return err
	}
	return c.JSON(events)
}

func (h *EventHandler) Get(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	event, err := gorm.G[models.Event](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(event)
}

func (h *EventHandler) Create(c fiber.Ctx) error {
	var event models.Event
	if err := c.Bind().Body(&event); err != nil {
		return err
	}
	if err := gorm.G[models.Event](appctx.From(c).DB()).Create(c.Context(), &event); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(event)
}

func (h *EventHandler) Update(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.Event
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	event, err := replaceWritable(c, id, models.EventWritable, &input)
	if err != nil {
		return err
	}
	return c.JSON(event)
}

func (h *EventHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	if err := deleteByID[models.Event](c, id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
