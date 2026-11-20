package oshi

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// SeedSample は、手元で画面を確かめるための架空のデータを入れる。
// 本番のデータではないので、開発用の DB にだけ使う。
func SeedSample(ctx context.Context, db *gorm.DB) error {
	teams := []Team{
		{Slug: "saika-ranman", Name: "彩華爛漫", Phrase: "彩華推し", IsOwn: true},
		{Slug: "sample-rival", Name: "サンプルチーム", Phrase: "サンプル推し"},
	}
	for i := range teams {
		if err := db.WithContext(ctx).Where(Team{Slug: teams[i].Slug}).FirstOrCreate(&teams[i]).Error; err != nil {
			return fmt.Errorf("create team %s: %w", teams[i].Slug, err)
		}
	}

	store := NewStore(db)
	start := time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC)
	for number := 1; number <= 3; number++ {
		round := Round{Season: 1, Number: number}
		if err := db.WithContext(ctx).Where(Round{Season: 1, Number: number}).FirstOrCreate(&round).Error; err != nil {
			return fmt.Errorf("create round %d: %w", number, err)
		}

		var messages []ChatMessage
		for i := 1; i <= 36; i++ {
			// 節ごとに少しずつ顔ぶれを変える
			if (i+number)%(number+1) == 0 {
				continue
			}
			text := "彩華推し！"
			if i%9 == 0 {
				text = "サンプル推し"
			}
			messages = append(messages, ChatMessage{
				AuthorChannelID: fmt.Sprintf("sample-channel-%02d", i),
				AuthorName:      fmt.Sprintf("サンプルリスナー%02d", i),
				Text:            text,
				At:              start.AddDate(0, 0, 7*(number-1)).Add(time.Duration(i) * time.Minute),
			})
		}
		if _, err := store.Import(ctx, round.ID, messages); err != nil {
			return fmt.Errorf("import round %d: %w", number, err)
		}
	}
	return nil
}
