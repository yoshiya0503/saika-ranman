package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"
)

func main() {
	cfg := Config{
		StaticDir:     envOr("STATIC_DIR", "../web/dist"),
		CanonicalHost: os.Getenv("CANONICAL_HOST"),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := NewApp(cfg)
	addr := ":" + envOr("PORT", "8080")
	if err := app.Listen(addr, fiber.ListenConfig{GracefulContext: ctx}); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
