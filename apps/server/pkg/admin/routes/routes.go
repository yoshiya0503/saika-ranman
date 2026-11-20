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
}
