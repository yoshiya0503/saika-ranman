// Package seed は seed サブコマンド。
package seed

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"gorm.io/gorm"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/database"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

func Run(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: seed <members|demo>")
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	switch args[0] {
	case "members":
		err = Members(ctx, db)
	case "demo":
		err = Demo(ctx, db)
	default:
		fmt.Fprintf(os.Stderr, "unknown seed command: %s\n", args[0])
		os.Exit(2)
	}
	if err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
	slog.Info("seed done", "command", args[0])
}

func links(youtube, x string) []models.MemberLink {
	return []models.MemberLink{{Kind: constants.LinkYouTube, URL: youtube}, {Kind: constants.LinkX, URL: x}}
}

// initialMembers は最初に登録しておくメンバー。公開済みの紹介文から起こしたもの。
// 自己紹介や詳細、立ち絵は管理画面から入れる。
var initialMembers = []models.Member{
	{Slug: "miki", Name: "紬華ミキ", Title: "明月之珠", Color: "#e0453a", SortOrder: 1, HeroOrder: 3,
		Links: links("https://www.youtube.com/@mikichandesu", "https://x.com/mikichanLV1")},
	{Slug: "yura", Name: "珠恋狗ゆら", Title: "氷姿雪魄", Color: "#ff8fab", SortOrder: 2, HeroOrder: 1,
		Links: links("https://youtube.com/@mikoinu_yura", "https://x.com/Mikoinyu")},
	{Slug: "suu-tenka", Name: "四天花", Title: "四華開嶺", Color: "#495f65", SortOrder: 3, HeroOrder: 2,
		Links: links("https://youtube.com/@四天花", "https://x.com/suu_tenka")},
	{Slug: "orion", Name: "orion", Title: "景星鳳凰", Color: "#00a3af", SortOrder: 4, HeroOrder: 5,
		Links: links("https://youtube.com/@orion8052", "https://x.com/orion_niconico")},
	{Slug: "rukiruki", Name: "るきるき", Title: "天宇地廬", Color: "#3fa9f5", SortOrder: 5, HeroOrder: 4,
		Links: links("https://youtube.com/@rukiruki_Ch", "https://x.com/rukiruki_Ch")},
}

// Members は初期メンバーを登録する。すでにいるメンバー (同じ slug) は書き換えない。
func Members(ctx context.Context, db *gorm.DB) error {
	for _, member := range initialMembers {
		member.Details = []models.MemberDetail{}
		if err := db.WithContext(ctx).Where(models.Member{Slug: member.Slug}).FirstOrCreate(&member).Error; err != nil {
			return fmt.Errorf("create member %s: %w", member.Slug, err)
		}
	}
	return nil
}

// Demo は、手元で画面を確かめるための架空の推しコメを入れる。本番のデータではないので、開発用の DB にだけ使う。
func Demo(ctx context.Context, db *gorm.DB) error {
	teams := []models.Team{
		{Slug: "saika-ranman", Name: "彩華爛漫", Phrase: "彩華推し", IsOwn: true},
		{Slug: "sample-rival", Name: "サンプルチーム", Phrase: "サンプル推し"},
	}
	for i := range teams {
		if err := db.WithContext(ctx).Where(models.Team{Slug: teams[i].Slug}).FirstOrCreate(&teams[i]).Error; err != nil {
			return fmt.Errorf("create team %s: %w", teams[i].Slug, err)
		}
	}

	start := time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC)
	for number := 1; number <= 3; number++ {
		round := models.Round{Season: 1, Number: number}
		if err := db.WithContext(ctx).Where(models.Round{Season: 1, Number: number}).FirstOrCreate(&round).Error; err != nil {
			return fmt.Errorf("create round %d: %w", number, err)
		}

		var messages []services.ChatMessage
		for i := 1; i <= 36; i++ {
			// 節ごとに少しずつ顔ぶれを変える
			if (i+number)%(number+1) == 0 {
				continue
			}
			text := "彩華推し！"
			if i%9 == 0 {
				text = "サンプル推し"
			}
			messages = append(messages, services.ChatMessage{
				AuthorChannelID: fmt.Sprintf("sample-channel-%02d", i),
				AuthorName:      fmt.Sprintf("サンプルリスナー%02d", i),
				Text:            text,
				At:              start.AddDate(0, 0, 7*(number-1)).Add(time.Duration(i) * time.Minute),
			})
		}
		if _, err := services.ImportOshiComments(ctx, db, round.ID, messages); err != nil {
			return fmt.Errorf("import round %d: %w", number, err)
		}
	}
	return nil
}
