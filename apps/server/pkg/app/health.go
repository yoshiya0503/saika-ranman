package app

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func healthz(db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(c.Context()) != nil {
			return fiber.NewError(fiber.StatusServiceUnavailable, "database unavailable")
		}
		return c.JSON(fiber.Map{"status": "ok"})
	}
}
