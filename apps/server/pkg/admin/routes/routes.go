// Package routes は管理画面向け API (/admin/v1) のルート。
package routes

import (
	"github.com/gofiber/fiber/v3"

	"saika-ranman/server/pkg/admin/handlers"
	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/fiberx/middleware"
)

func Register(app *fiber.App, cfg *config.Config) {
	auth := handlers.NewAuthHandler()
	admins := handlers.NewAdminHandler()
	members := handlers.NewMemberHandler()
	teams := handlers.NewTeamHandler()
	rounds := handlers.NewRoundHandler()
	oshiComments := handlers.NewOshiCommentHandler()
	news := handlers.NewNewsHandler()
	events := handlers.NewEventHandler()
	streams := handlers.NewStreamHandler()
	about := handlers.NewAboutHandler()

	public := app.Group("/admin/v1")
	public.Get("/auth/config", auth.Config)
	public.Get("/auth/discord", auth.DiscordLogin)
	public.Get("/auth/discord/callback", auth.DiscordCallback)
	public.Post("/auth/logout", auth.Logout)
	if cfg.AdminDevLogin {
		public.Post("/auth/dev-login", auth.DevLogin)
	}

	admin := app.Group("/admin/v1", middleware.RequireAdmin())
	admin.Get("/auth/me", auth.Me)

	admin.Get("/admins", admins.List)
	admin.Get("/admins/:id", admins.Get)
	admin.Put("/admins/:id", admins.Update)
	admin.Delete("/admins/:id", admins.Delete)

	admin.Get("/members", members.List)
	admin.Get("/members/:id", members.Get)
	admin.Post("/members", members.Create)
	admin.Put("/members/:id", members.Update)
	admin.Delete("/members/:id", members.Delete)
	admin.Post("/members/:id/images", members.UploadImage)
	// /members/:id/images/:image_id より先に登録する
	admin.Put("/members/:id/images/order", members.ReorderImages)
	admin.Delete("/members/:id/images/:image_id", members.DeleteImage)
	admin.Post("/members/:id/hero-image", members.UploadHeroImage)
	admin.Delete("/members/:id/hero-image", members.DeleteHeroImage)

	admin.Get("/about", about.Get)
	admin.Put("/about", about.Update)

	admin.Get("/teams", teams.List)
	admin.Get("/teams/:id", teams.Get)
	admin.Post("/teams", teams.Create)
	admin.Put("/teams/:id", teams.Update)
	admin.Delete("/teams/:id", teams.Delete)

	admin.Get("/rounds", rounds.List)
	admin.Get("/rounds/:id", rounds.Get)
	admin.Post("/rounds", rounds.Create)
	admin.Put("/rounds/:id", rounds.Update)
	admin.Delete("/rounds/:id", rounds.Delete)
	admin.Post("/rounds/:id/comments/import", rounds.ImportComments)
	admin.Post("/rounds/:id/supporters/import", rounds.ImportNames)

	admin.Get("/oshi-comments", oshiComments.List)
	admin.Delete("/oshi-comments/:id", oshiComments.Delete)

	admin.Get("/news", news.List)
	admin.Get("/news/:id", news.Get)
	admin.Post("/news", news.Create)
	admin.Put("/news/:id", news.Update)
	admin.Delete("/news/:id", news.Delete)
	admin.Post("/news/:id/image", news.UploadImage)
	admin.Delete("/news/:id/image", news.DeleteImage)

	admin.Get("/events", events.List)
	admin.Get("/events/:id", events.Get)
	admin.Post("/events", events.Create)
	admin.Put("/events/:id", events.Update)
	admin.Delete("/events/:id", events.Delete)

	admin.Get("/streams", streams.List)
	admin.Post("/streams/sync", streams.Sync)
}
