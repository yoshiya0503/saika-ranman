package app

import (
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"

	"saika-ranman/server/pkg/config"
)

const (
	// Astro はこの下のファイル名にハッシュを入れるので、長期キャッシュしてよい
	hashedAssetPrefix = "/_astro/"
	immutableCache    = "public, max-age=31536000, immutable"
)

// registerSite は API 以外の配信を登録する: アップロードされた画像、管理画面、サイト。
// サイトが残りの URL を全部受けるので、最後に呼ぶ。
func registerSite(app *fiber.App, cfg *config.Config) {
	// 画像は差し替えるたびに URL が変わるので、長期キャッシュしてよい
	app.Use(cfg.UploadBaseURL, static.New(cfg.UploadDir, static.Config{
		ModifyResponse: func(c fiber.Ctx) error {
			c.Set(fiber.HeaderCacheControl, immutableCache)
			return nil
		},
	}))

	// 管理画面は 1 ページのアプリなので、ファイルがない URL には index.html を返して画面側で振り分ける
	app.Use("/admin", static.New(cfg.AdminDir, static.Config{
		NotFoundHandler: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusOK).SendFile(filepath.Join(cfg.AdminDir, "index.html"))
		},
	}))

	app.Use(static.New(cfg.StaticDir, static.Config{
		ModifyResponse: func(c fiber.Ctx) error {
			if strings.HasPrefix(c.Path(), hashedAssetPrefix) {
				c.Set(fiber.HeaderCacheControl, immutableCache)
			}
			return nil
		},
		NotFoundHandler: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusNotFound).SendFile(filepath.Join(cfg.StaticDir, "404.html"))
		},
	}))
}
