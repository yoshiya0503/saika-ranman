// Package routes はサイト向け API (/api/v1) のルート。
package routes

import (
	"github.com/gofiber/fiber/v3"

	"saika-ranman/server/pkg/api/handlers"
)

func Register(app *fiber.App) {
	api := app.Group("/api/v1")

	api.Get("/about", handlers.GetAbout)
	api.Get("/members", handlers.ListMembers)
	api.Get("/oshi/thanks", handlers.OshiThanks)
	api.Get("/news", handlers.ListNews)
	api.Get("/news/:id", handlers.GetNews)
	api.Get("/events", handlers.ListEvents)
	api.Get("/streams", handlers.ListStreams)
}
