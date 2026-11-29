package app

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/proxy"
	"github.com/gofiber/fiber/v3/middleware/static"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/services"
)

const (
	// Astro はこの下のファイル名にハッシュを入れるので、長期キャッシュしてよい
	hashedAssetPrefix = "/_astro/"
	immutableCache    = "public, max-age=31536000, immutable"
	siteTimeout       = 10 * time.Second
)

// registerSite は API 以外の配信を登録する: アップロードされた画像、管理画面、サイト。
// サイトが残りの URL を全部受けるので、最後に呼ぶ。
func registerSite(app *fiber.App, cfg *config.Config, site *services.Site) {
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

	// サイト: 内容が変わらないファイルはここから返し、ページはサイトのプロセスに作らせる
	app.Use(static.New(cfg.StaticDir, static.Config{
		ModifyResponse: func(c fiber.Ctx) error {
			if strings.HasPrefix(c.Path(), hashedAssetPrefix) {
				c.Set(fiber.HeaderCacheControl, immutableCache)
			}
			return nil
		},
		NotFoundHandler: sitePage(site, cfg.SiteStartTimeout),
	}))
}

// sitePage は、ページの URL をサイトのプロセスへそのまま渡す。
func sitePage(site *services.Site, startTimeout time.Duration) fiber.Handler {
	if !site.Enabled() {
		return notFound
	}
	forward := proxy.Balancer(proxy.Config{
		Servers: []string{site.URL},
		Timeout: siteTimeout,
		// 渡す先は設定で決めた 1 か所 (同じマシンの中のプロセス) だけなので、内向きのアドレスを許す
		SecurityPolicy: &proxy.SecurityPolicy{AllowPrivateIPs: true},
	})
	return func(c fiber.Ctx) error {
		// サイトの内部用の口は、外からは無いものとして扱う
		if strings.HasPrefix(c.Path(), "/internal/") {
			return fiber.ErrNotFound
		}
		err := forward(c)
		// マシンが起きた直後は、サイトのプロセスがまだ立ち上がっていない。立ち上がるのを待って、もう一度渡す
		if err != nil && site.WaitUntilUp(c.Context(), startTimeout) {
			err = forward(c)
		}
		if err != nil {
			return fiber.NewError(fiber.StatusBadGateway, "site is not responding")
		}
		return nil
	}
}
