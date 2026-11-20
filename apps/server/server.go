package main

import (
	"errors"
	"log"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/static"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/admin"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/storage"
)

// Config はサーバーの設定。
type Config struct {
	// StaticDir は Astro のビルド結果(apps/web/dist)の場所。
	StaticDir string
	// AdminDir は管理画面のビルド結果(apps/admin/dist)の場所。/admin/ 以下で配信する。
	AdminDir string
	// CanonicalHost を指定すると、www. 付きのアクセスをこのホストへ転送する。
	CanonicalHost string
	// Oshi は推しコメの保存先。nil のときは推しコメの API を出さない。
	Oshi *oshi.Store
	// Members はメンバーの保存先。nil のときはメンバーの API を出さない。
	Members *member.Store
	// Auth は管理画面のログイン。nil のときは管理画面用の API を出さない。
	Auth *admin.Auth
	// Uploads はアップロードされた画像の保存先。/uploads/ 以下で配信する。
	Uploads *storage.Local
}

const (
	// hashedAssetPrefix 以下のファイル名には Astro がハッシュを入れるので、長期キャッシュしてよい。
	hashedAssetPrefix = "/_astro/"
	immutableCache    = "public, max-age=31536000, immutable"
	// maxBodySize は受け付けるリクエストの上限。立ち絵のアップロードが収まる大きさにしている。
	maxBodySize = 20 * 1024 * 1024
)

// NewApp はサイトの配信と API をまとめた Fiber アプリを作る。
func NewApp(cfg Config) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "saika-ranman", BodyLimit: maxBodySize, ErrorHandler: handleError})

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
	if cfg.Auth != nil {
		adminAPI := api.Group("/admin/v1")
		cfg.Auth.RegisterRoutes(adminAPI)
		if cfg.Members != nil && cfg.Uploads != nil {
			member.RegisterAdminRoutes(adminAPI.Group("", cfg.Auth.RequireAdmin), cfg.Members, cfg.Uploads)
		}
	}
	// 存在しない API は、サイトの 404 ページではなく素の 404 を返す。
	api.Use(func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNotFound)
	})

	if cfg.Uploads != nil {
		// 画像は差し替えるたびに URL が変わるので、長期キャッシュしてよい
		app.Use(cfg.Uploads.URLPrefix, static.New(cfg.Uploads.Dir, static.Config{
			ModifyResponse: func(c fiber.Ctx) error {
				c.Set(fiber.HeaderCacheControl, immutableCache)
				return nil
			},
		}))
	}

	if cfg.AdminDir != "" {
		// 管理画面は 1 ページのアプリなので、ファイルがない URL には index.html を返して画面側で振り分ける
		app.Use("/admin", static.New(cfg.AdminDir, static.Config{
			NotFoundHandler: func(c fiber.Ctx) error {
				return c.Status(fiber.StatusOK).SendFile(filepath.Join(cfg.AdminDir, "index.html"))
			},
		}))
	}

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

	return app
}

// handleError はエラーを {"detail": "..."} の JSON で返す。管理画面はこの detail を画面に出す。
// 想定していないエラーは中身を外に出さず、ログにだけ残す。
func handleError(c fiber.Ctx, err error) error {
	status, detail := fiber.StatusInternalServerError, "サーバーでエラーが起きました"
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		status, detail = fiberErr.Code, fiberErr.Message
	} else {
		log.Printf("%s %s: %v", c.Method(), c.Path(), err)
	}
	return c.Status(status).JSON(fiber.Map{"detail": detail})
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
