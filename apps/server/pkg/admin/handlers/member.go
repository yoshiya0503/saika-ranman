package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/samber/lo"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
)

type MemberHandler struct {
	*BaseHandler
}

func NewMemberHandler() *MemberHandler {
	return &MemberHandler{BaseHandler: NewBaseHandler()}
}

// find は立ち絵と一緒にメンバーを 1 人読む。
func (h *MemberHandler) find(c fiber.Ctx, id uint) (models.Member, error) {
	return gorm.G[models.Member](appctx.From(c).DB()).Preload("Images", models.WithImages).Where("id = ?", id).First(c.Context())
}

func (h *MemberHandler) List(c fiber.Ctx) error {
	q := gorm.G[models.Member](appctx.From(c).DB()).Preload("Images", models.WithImages)
	members, err := pagination.Find(c, q, "sort_order, id")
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
	member, err := h.find(c, id)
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
	result := appctx.From(c).DB().Model(&models.Member{}).Where("id = ?", id).Select(models.MemberWritable).Updates(&input)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	member, err := h.find(c, id)
	if err != nil {
		return err
	}
	return c.JSON(member)
}

// Delete はメンバーを消す。立ち絵の行は一緒に消え (ON DELETE CASCADE)、立ち絵とトップの絵のファイルもここで消す。
func (h *MemberHandler) Delete(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	member, err := h.find(c, id)
	if err != nil {
		return err
	}
	if _, err := gorm.G[models.Member](appctx.From(c).DB()).Where("id = ?", id).Delete(c.Context()); err != nil {
		return err
	}
	for _, image := range member.Images {
		deleteImage(c, image.Image)
	}
	if member.HeroImage != nil {
		deleteImage(c, *member.HeroImage)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// UploadImage は立ち絵を 1 枚、いちばん後ろに足す (multipart の file)。
func (h *MemberHandler) UploadImage(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	member, err := h.find(c, id)
	if err != nil {
		return err
	}
	url, err := h.SaveImage(c)
	if err != nil {
		return err
	}
	last := lo.MaxBy(member.Images, func(a, b models.MemberImage) bool { return a.SortOrder > b.SortOrder })
	image := models.MemberImage{MemberID: id, Image: url, SortOrder: last.SortOrder + 1}
	if err := gorm.G[models.MemberImage](appctx.From(c).DB()).Create(c.Context(), &image); err != nil {
		deleteImage(c, url)
		return err
	}
	if member, err = h.find(c, id); err != nil {
		return err
	}
	return c.JSON(member)
}

// DeleteImage は立ち絵を 1 枚消す。
func (h *MemberHandler) DeleteImage(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	// ほかのメンバーの立ち絵を消せないよう、メンバーの ID でも絞る
	rows := gorm.G[models.MemberImage](appctx.From(c).DB()).Where("id = ? AND member_id = ?", fiber.Params[uint](c, "image_id"), id)
	image, err := rows.First(c.Context())
	if err != nil {
		return err
	}
	if _, err := rows.Delete(c.Context()); err != nil {
		return err
	}
	deleteImage(c, image.Image)
	member, err := h.find(c, id)
	if err != nil {
		return err
	}
	return c.JSON(member)
}

// ReorderImages は立ち絵を、送られてきた ID の順に並べ替える。そのメンバーの立ち絵を全部、過不足なく送る。
func (h *MemberHandler) ReorderImages(c fiber.Ctx) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.MemberImageOrder
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	member, err := h.find(c, id)
	if err != nil {
		return err
	}
	current := lo.Map(member.Images, func(image models.MemberImage, _ int) uint { return image.ID })
	if missing, extra := lo.Difference(current, input.IDs); len(missing) > 0 || len(extra) > 0 {
		return validation.Errorf("ids must list every image of the member exactly once")
	}
	for i, imageID := range input.IDs {
		if _, err := gorm.G[models.MemberImage](appctx.From(c).DB()).Where("id = ?", imageID).Update(c.Context(), "sort_order", i+1); err != nil {
			return err
		}
	}
	if member, err = h.find(c, id); err != nil {
		return err
	}
	return c.JSON(member)
}

// UploadHeroImage はトップの整列に使う絵を差し替える (multipart の file)。
func (h *MemberHandler) UploadHeroImage(c fiber.Ctx) error {
	return h.heroImage(c, true)
}

// DeleteHeroImage はトップの整列に使う絵を消す。トップには立ち絵の 1 枚目が出るようになる。
func (h *MemberHandler) DeleteHeroImage(c fiber.Ctx) error {
	return h.heroImage(c, false)
}

func (h *MemberHandler) heroImage(c fiber.Ctx, upload bool) error {
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	member, err := h.find(c, id)
	if err != nil {
		return err
	}
	var url string
	if upload {
		if url, err = h.SaveImage(c); err != nil {
			return err
		}
	}
	if _, err := setImage[models.Member](c, id, "hero_image", member.HeroImage, url); err != nil {
		return err
	}
	if member, err = h.find(c, id); err != nil {
		return err
	}
	return c.JSON(member)
}
