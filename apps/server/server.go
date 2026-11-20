package main

import (
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/static"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
)

// Config はサーバーの設定。
type Config struct {
	// StaticDir は Astro のビルド結果(dist)の場所。
	StaticDir string
	// CanonicalHost を指定すると、www. 付きのアクセスをこのホストへ転送する。
	CanonicalHost string
	// Oshi は推しコメの保存先。nil のときは推しコメの API を出さない。
	Oshi *oshi.Store
	// Members はメンバーの保存先。nil のときはメンバーの API を出さない。
	Members *member.Store
}

// hashedAssetPrefix 以下のファイル名には Astro がハッシュを入れるので、長期キャッシュしてよい。
const hashedAssetPrefix = "/_astro/"

// NewApp はサイトの配信と API をまとめた Fiber アプリを作る。
func NewApp(cfg Config) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "saika-ranman"})

	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	if cfg.CanonicalHost != "" {
		app.Use(redirectWWW(cfg.CanonicalHost))
	}

	app.Use(compress.New())

	api := app.Group("/api")
	if cfg.Oshi != nil {
		oshi.RegisterRoutes(api, cfg.Oshi)
	}
	if cfg.Members != nil {
		member.RegisterRoutes(api, cfg.Members)
	}
	// 存在しない API は、サイトの 404 ページではなく素の 404 を返す。
	api.Use(func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNotFound)
	})

	app.Use(static.New(cfg.StaticDir, static.Config{
		ModifyResponse: func(c fiber.Ctx) error {
			if strings.HasPrefix(c.Path(), hashedAssetPrefix) {
				c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
			}
			return nil
		},
		NotFoundHandler: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusNotFound).SendFile(filepath.Join(cfg.StaticDir, "404.html"))
		},
	}))

	return app
}

func redirectWWW(canonicalHost string) fiber.Handler {
	wwwHost := "www." + canonicalHost
	return func(c fiber.Ctx) error {
		if c.Hostname() != wwwHost {
			return c.Next()
		}
		return c.Redirect().Status(fiber.StatusMovedPermanently).To("https://" + canonicalHost + c.OriginalURL())
	}
}
