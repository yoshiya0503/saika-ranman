// Package app は fiber.App の組み立て (composition root)。
package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"gorm.io/gorm"

	adminroutes "saika-ranman/server/pkg/admin/routes"
	apiroutes "saika-ranman/server/pkg/api/routes"
	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/binding"
	"saika-ranman/server/pkg/fiberx/middleware"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/services"
)

// ExternalRoutes は全体のトランザクションで包まないルート。
// Discord から戻ってきたときは、Discord の応答を待つあいだ DB を掴まないため。
// 配信の更新は、YouTube の応答を待つあいだ DB を掴まないため。
var ExternalRoutes = []string{"GET /admin/v1/auth/discord/callback", "POST /admin/v1/streams/sync"}

func New(cfg *config.Config, db *gorm.DB) *fiber.App {
	app := fiber.NewWithCustomCtx(appctx.New, fiber.Config{
		AppName:         "saika-ranman",
		ErrorHandler:    middleware.ErrorHandler,
		StructValidator: validation.New(),
		JSONDecoder:     binding.JSONDecoder,
		// 画像アップロードが通るように (multipart のヘッダ分の余裕を足す)
		BodyLimit: int(cfg.UploadMaxBytes) + 1024*1024,
	})
	appctx.Register(app, cfg, db, services.NewLocal(cfg.UploadDir, cfg.UploadBaseURL))
	appctx.SetDiscord(app, services.NewDiscordOAuth(cfg.DiscordClientID, cfg.DiscordClientSecret, cfg.DiscordRedirectURL, cfg.DiscordBaseURL))
	appctx.SetYouTube(app, NewYouTube(cfg))

	app.Use(requestid.New())
	app.Use(recoverer.New())
	app.Get("/healthz", healthz(db))
	if cfg.CanonicalHost != "" {
		app.Use(middleware.CanonicalHost(cfg.CanonicalHost))
	}
	// 死活監視より後、ほかの全部より前に置く (画像もページも API も管理画面も、鍵が無いと開けない)
	if cfg.BasicAuthEnabled() {
		app.Use(middleware.BasicAuth(cfg.BasicAuthUser, cfg.BasicAuthPassword))
	}
	app.Use(compress.New())

	// トランザクションで包むのは API だけ (サイトと管理画面のファイルの配信は DB を使わない)
	app.Use("/api/v1", middleware.Transaction())
	site := services.NewSite(cfg.SiteURL)
	app.Use("/admin/v1", middleware.RevalidateSite(site))
	app.Use("/admin/v1", middleware.Transaction(ExternalRoutes...))
	apiroutes.Register(app)
	adminroutes.Register(app, cfg)
	// 存在しない API は、サイトの 404 ページではなく JSON の 404 を返す
	app.Use("/api", notFound)

	registerSite(app, cfg, site)

	return app
}

// NewYouTube は配信ポータルの取得元。定期的な取得 (main) と、管理画面の「今すぐ更新」が同じものを使う。
func NewYouTube(cfg *config.Config) services.YouTube {
	return services.NewYouTubeAPI(cfg.YouTubeAPIKey, cfg.YouTubeBaseURL)
}

func notFound(fiber.Ctx) error {
	return fiber.ErrNotFound
}
