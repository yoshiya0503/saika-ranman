package middleware

import "github.com/gofiber/fiber/v3"

// CanonicalHost は www. 付きのアクセスを、付かないホストへ転送する。
func CanonicalHost(host string) fiber.Handler {
	www := "www." + host
	return func(c fiber.Ctx) error {
		if c.Hostname() != www {
			return c.Next()
		}
		return c.Redirect().Status(fiber.StatusMovedPermanently).To("https://" + host + c.OriginalURL())
	}
}
