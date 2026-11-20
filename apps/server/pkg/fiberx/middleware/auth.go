package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
)

// RequireAdmin は、ログイン中の有効な管理者だけを通す。ログイン状態は Cookie のトークンで見分ける。
// 承認待ちや停止中の管理者は、トークンが残っていても通さない。
func RequireAdmin() fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx := appctx.From(c)
		admin, err := models.AdminBySession(c.Context(), ctx.DB(), c.Cookies(constants.SessionCookie))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrUnauthorized
		}
		if err != nil {
			return err
		}
		ctx.SetCurrentAdmin(&admin)
		return c.Next()
	}
}
