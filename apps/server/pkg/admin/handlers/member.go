package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/samber/lo"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

type MemberHandler struct {
	*BaseHandler
}

func NewMemberHandler() *MemberHandler {
	return &MemberHandler{BaseHandler: NewBaseHandler()}
}

func (h *MemberHandler) List(c fiber.Ctx) error {
	members, err := pagination.Find(c, gorm.G[models.Member](appctx.From(c).DB()), "sort_order, id")
	if err != nil {
		return err
	}
	return c.JSON(members)
}

func (h *MemberHandler) Get(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	member, err := gorm.G[models.Member](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(member)
}

func (h *MemberHandler) Create(c fiber.Ctx) error {
	var member models.Member
	if err := c.Bind().Body(&member); err != nil {
		return err
	}
	if err := gorm.G[models.Member](appctx.From(c).DB()).Create(c.Context(), &member); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(member)
}

// Update は書ける列 (models.MemberWritable) を、送られてきた内容で全部置き換える。立ち絵はそのまま。
func (h *MemberHandler) Update(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.Member
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	db := appctx.From(c).DB()
	result := db.Model(&models.Member{}).Where("id = ?", id).Select(models.MemberWritable).Updates(&input)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	member, err := gorm.G[models.Member](db).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(member)
}

func (h *MemberHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	rows := gorm.G[models.Member](appctx.From(c).DB()).Where("id = ?", id)
	member, err := rows.First(c.Context())
	if err != nil {
		return err
	}
	if _, err := rows.Delete(c.Context()); err != nil {
		return err
	}
	if image := lo.FromPtr(member.Image); image != "" {
		deleteImage(c, image)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *MemberHandler) UploadImage(c fiber.Ctx) error {
	return h.image(c, true)
}

func (h *MemberHandler) DeleteImage(c fiber.Ctx) error {
	return h.image(c, false)
}

func (h *MemberHandler) image(c fiber.Ctx, upload bool) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	member, err := gorm.G[models.Member](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	var url string
	if upload {
		if url, err = h.SaveImage(c); err != nil {
			return err
		}
	}
	if member, err = setImage[models.Member](c, id, "image", member.Image, url); err != nil {
		return err
	}
	return c.JSON(member)
}
