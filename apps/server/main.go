package main

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"saika-ranman/server/cmd/migrate"
	"saika-ranman/server/cmd/seed"
	"saika-ranman/server/pkg/app"
	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/database"
	"saika-ranman/server/pkg/services"
)

// 使い方:
//
//	server            サイト、管理画面、API を配信する
//	server migrate    テーブル定義の更新 (up / down / version / create NAME)
//	server seed       初期データの登録 (members / demo)
//
// 設定は pkg/config (環境変数 > config.yaml > 既定値)。
func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			migrate.Run(os.Args[2:])
			return
		case "seed":
			seed.Run(os.Args[2:])
			return
		default:
			slog.Error("unknown command", "command", os.Args[1], "available", "migrate, seed")
			os.Exit(2)
		}
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	if cfg.AdminDevLogin {
		slog.Warn("admin_dev_login is set: anyone who can reach this server can enter the admin")
	}

	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	// 本番は起動時には流さず、デプロイのときに migrate up を流す
	if cfg.IsDevelopment() {
		if err := database.MigrateUp(db); err != nil {
			slog.Error("failed to migrate", "error", err)
			os.Exit(1)
		}
	}

	a := app.New(cfg, db)

	// 配信ポータル: メンバーの YouTube の配信と動画を、定期的に取り直す
	jobs, stopJobs := context.WithCancel(context.Background())
	defer stopJobs()
	if cfg.YouTubeEnabled() && cfg.StreamsSyncInterval > 0 {
		go services.RunStreamsSync(jobs, db, app.NewYouTube(cfg), cfg.StreamsPerMember, cfg.StreamsSyncInterval)
	}

	// リーグ戦の予定: 本配信の枠とゲストを、公式サイトの日程から定期的に写す
	if cfg.LeagueSyncEnabled() {
		go services.RunLeagueSync(jobs, db, services.NewLeagueSite(cfg.LeagueScheduleURL), cfg.LeagueSyncInterval)
	}

	// サイトのページを作るプロセスを、一緒に起動して見張る
	if cfg.SiteCommand != "" {
		go runSite(jobs, cfg.SiteCommand)
	}

	go func() {
		if err := a.Listen(":" + cfg.Port); err != nil {
			slog.Error("server stopped", "error", err)
			os.Exit(1)
		}
	}()
	slog.Info("server started", "port", cfg.Port, "env", cfg.Env)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
	if err := a.Shutdown(); err != nil {
		slog.Error("failed to shutdown gracefully", "error", err)
	}
}

// runSite はサイトのプロセスを動かす。止まったらサーバーごと終わらせて、Fly に起動し直させる
// (サイトだけ止まったまま動き続けない)。ctx が終われば止める。
func runSite(ctx context.Context, command string) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return
	}
	slog.Error("site process stopped", "error", err)
	os.Exit(1)
}
