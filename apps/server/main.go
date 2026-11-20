package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/db"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
)

// 使い方:
//
//	server               サイトと API を配信する
//	server seed-members  初期メンバーを登録する(すでにいるメンバーは書き換えない)
//	server seed-sample   開発用の DB に、画面確認用の架空の推しコメを入れる
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if len(os.Args) > 1 {
		seeds := map[string]func(context.Context, *gorm.DB) error{
			"seed-members": member.SeedInitial,
			"seed-sample":  oshi.SeedSample,
		}
		seed, ok := seeds[os.Args[1]]
		if !ok {
			log.Fatalf("unknown command %q", os.Args[1])
		}
		conn, err := db.Open(os.Getenv("DATABASE_URL"))
		if err != nil {
			log.Fatal(err)
		}
		if err := seed(ctx, conn); err != nil {
			log.Fatal(err)
		}
		log.Printf("%s: done", os.Args[1])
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
		cfg.Members = member.NewStore(conn)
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
