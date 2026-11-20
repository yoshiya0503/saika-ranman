package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/db"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
)

// 使い方:
//
//	server              サイトと API を配信する
//	server seed-sample  開発用の DB に、画面確認用の架空のデータを入れる
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if len(os.Args) > 1 && os.Args[1] == "seed-sample" {
		conn, err := db.Open(os.Getenv("DATABASE_URL"))
		if err != nil {
			log.Fatal(err)
		}
		if err := oshi.SeedSample(ctx, conn); err != nil {
			log.Fatal(err)
		}
		log.Print("sample data seeded")
		return
	}

	cfg := Config{
		StaticDir:     envOr("STATIC_DIR", "../web/dist"),
		CanonicalHost: os.Getenv("CANONICAL_HOST"),
	}
	// DB がなくてもサイトの配信はできる。そのときは API を出さない。
	if url := os.Getenv("DATABASE_URL"); url != "" {
		conn, err := db.Open(url)
		if err != nil {
			log.Fatal(err)
		}
		cfg.Oshi = oshi.NewStore(conn)
	} else {
		log.Print("DATABASE_URL is not set; serving the site without the API")
	}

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
