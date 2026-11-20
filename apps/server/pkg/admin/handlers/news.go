package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

// NewsHandler はニュース。下書き (published_at が null) も予約 (未来) も、管理画面からは全部見える。
type NewsHandler struct {
	*BaseHandler
}

func NewNewsHandler() *NewsHandler {
	return &NewsHandler{BaseHandler: NewBaseHandler()}
}

func (h *NewsHandler) List(c fiber.Ctx) error {
	// 下書きを先頭に、あとは公開日時の新しい順
	news, err := pagination.Find(c, gorm.G[models.News](appctx.From(c).DB()), "published_at DESC NULLS FIRST, id DESC")
	if err != nil {
		return err
	}
	return c.JSON(news)
}

func (h *NewsHandler) Get(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	news, err := gorm.G[models.News](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(news)
}

func (h *NewsHandler) Create(c fiber.Ctx) error {
	var news models.News
	if err := c.Bind().Body(&news); err != nil {
		return err
	}
	if err := gorm.G[models.News](appctx.From(c).DB()).Create(c.Context(), &news); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(news)
}

func (h *NewsHandler) Update(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.News
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	news, err := replaceWritable(c, id, models.NewsWritable, &input)
	if err != nil {
		return err
	}
	return c.JSON(news)
}

func (h *NewsHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	news, err := gorm.G[models.News](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	if err := deleteByID[models.News](c, id); err != nil {
		return err
	}
	if news.Image != nil && *news.Image != "" {
		deleteImage(c, *news.Image)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *NewsHandler) UploadImage(c fiber.Ctx) error {
	return h.image(c, true)
}

func (h *NewsHandler) DeleteImage(c fiber.Ctx) error {
	return h.image(c, false)
}

func (h *NewsHandler) image(c fiber.Ctx, upload bool) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	news, err := gorm.G[models.News](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	var url string
	if upload {
		if url, err = h.SaveImage(c); err != nil {
			return err
		}
	}
	if news, err = setImage[models.News](c, id, "image", news.Image, url); err != nil {
		return err
	}
	return c.JSON(news)
}
