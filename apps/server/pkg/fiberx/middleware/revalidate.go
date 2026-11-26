package middleware

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"saika-ranman/server/pkg/services"
)

// RevalidateSite は、書き込みが成功したあとで、サイトが覚えているページを捨てさせる (保存した内容がすぐサイトに出る)。
// コミットのあとに動くよう、Transaction より先に登録する。
// 捨てさせるのに失敗しても、書き込みは成功として返す (サイトは短い時間で自分から作り直す)。
func RevalidateSite(site *services.Site) fiber.Handler {
	return func(c fiber.Ctx) error {
		err := c.Next()
		if err != nil || c.Response().StatusCode() >= 400 {
			return err
		}
		switch c.Method() {
		case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
			return nil
		}
		if err := site.Revalidate(c.Context()); err != nil {
			slog.Warn("failed to revalidate site", "error", err)
		}
		return nil
	}
}
