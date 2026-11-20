package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/admin"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/db"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/storage"
)

// 使い方:
//
//	server               サイトと API を配信する
//	server seed-members  初期メンバーを登録する(すでにいるメンバーは書き換えない)
//	server seed-sample   開発用の DB に、画面確認用の架空の推しコメを入れる
//
// 環境変数:
//
//	PORT                     待ち受けるポート(既定 8080)
//	DATABASE_URL             PostgreSQL の接続先。なければ API を出さず、サイトだけ配信する
//	STATIC_DIR / ADMIN_DIR   サイトと管理画面のビルド結果の場所
//	UPLOAD_DIR               アップロードされた画像の保存先(既定 ./uploads)
//	CANONICAL_HOST           指定すると www. 付きのアクセスをこのホストへ転送する
//	DISCORD_CLIENT_ID / DISCORD_CLIENT_SECRET / DISCORD_REDIRECT_URL
//	                         管理画面の Discord ログインの設定
//	ADMIN_OWNER_DISCORD_IDS  承認なしでオーナーとして入れる Discord のユーザー ID(カンマ区切り)
//	ADMIN_URL                管理画面の URL(既定 /admin/)。ログインのあとここへ戻す
//	ADMIN_DEV_LOGIN          1 にすると Discord なしで入れる開発用ログインを出す。本番では使わない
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
		AdminDir:      envOr("ADMIN_DIR", "../admin/dist"),
		CanonicalHost: os.Getenv("CANONICAL_HOST"),
	}
	devLogin := os.Getenv("ADMIN_DEV_LOGIN") == "1"
	// CANONICAL_HOST は本番でだけ設定する。本番で開発用ログインが開いたまま動くのを防ぐ。
	if devLogin && cfg.CanonicalHost != "" {
		log.Fatal("ADMIN_DEV_LOGIN must not be set together with CANONICAL_HOST (production)")
	}
	// DB がなくてもサイトの配信はできる。そのときは API を出さない。
	if url := os.Getenv("DATABASE_URL"); url != "" {
		conn, err := db.Open(url)
		if err != nil {
			log.Fatal(err)
		}
		cfg.Oshi = oshi.NewStore(conn)
		cfg.Members = member.NewStore(conn)
		cfg.Uploads = &storage.Local{Dir: envOr("UPLOAD_DIR", "./uploads"), URLPrefix: "/uploads"}

		owners := splitList(os.Getenv("ADMIN_OWNER_DISCORD_IDS"))
		if devLogin {
			log.Print("ADMIN_DEV_LOGIN is on: anyone who can reach this server can enter the admin")
			owners = append(owners, admin.DevDiscordID)
		}
		cfg.Auth = &admin.Auth{
			Store: admin.NewStore(conn, owners),
			Discord: admin.Discord{
				ClientID:     os.Getenv("DISCORD_CLIENT_ID"),
				ClientSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
				RedirectURL:  os.Getenv("DISCORD_REDIRECT_URL"),
			},
			AdminURL: envOr("ADMIN_URL", "/admin/"),
			DevLogin: devLogin,
		}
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

// splitList はカンマ区切りの値を、空白と空の要素を除いて分ける。
func splitList(value string) []string {
	var items []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}
