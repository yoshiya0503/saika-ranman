package handlers

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
)

// AdminHandler は管理者の一覧と、権限・状態の変更。オーナーだけが使える。
// 管理者は Discord でログインしたときにできるので、作成はない。
type AdminHandler struct {
	*BaseHandler
}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{BaseHandler: NewBaseHandler()}
}

func (h *AdminHandler) List(c fiber.Ctx) error {
	if err := h.RequireOwner(c); err != nil {
		return err
	}
	admins, err := pagination.Find(c, gorm.G[models.Admin](appctx.From(c).DB()), "id")
	if err != nil {
		return err
	}
	return c.JSON(admins)
}

func (h *AdminHandler) Get(c fiber.Ctx) error {
	if err := h.RequireOwner(c); err != nil {
		return err
	}
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	admin, err := gorm.G[models.Admin](appctx.From(c).DB()).Where("id = ?", id).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(admin)
}

// Update は権限と状態を変える。自分自身は変えられない (承認できる人が誰もいなくなるのを防ぐ)。
func (h *AdminHandler) Update(c fiber.Ctx) error {
	if err := h.RequireOwner(c); err != nil {
		return err
	}
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	var input models.AdminAccess
	if err := c.Bind().Body(&input); err != nil {
		return err
	}
	if id == h.Admin(c).ID {
		return validation.Errorf("cannot change your own role or status")
	}
	rows := gorm.G[models.Admin](appctx.From(c).DB()).Where("id = ?", id)
	n, err := rows.Select("role", "status").Updates(c.Context(), models.Admin{Role: input.Role, Status: input.Status})
	if err != nil {
		return err
	}
	if n == 0 {
		return gorm.ErrRecordNotFound
	}
	admin, err := rows.First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(admin)
}

// Delete は管理者を消す。ログイン状態も一緒に消える。自分自身は消せない。
func (h *AdminHandler) Delete(c fiber.Ctx) error {
	if err := h.RequireOwner(c); err != nil {
		return err
	}
	id, err := h.ParseID(c)
	if err != nil {
		return err
	}
	if id == h.Admin(c).ID {
		return validation.Errorf("cannot delete yourself")
	}
	n, err := gorm.G[models.Admin](appctx.From(c).DB()).Where("id = ?", id).Delete(c.Context())
	if err != nil {
		return err
	}
	if n == 0 {
		return gorm.ErrRecordNotFound
	}
	return c.SendStatus(fiber.StatusNoContent)
}
