package member

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// initialMembers は管理画面ができるまでの初期データ。公開済みの紹介文から起こしたもの。
var initialMembers = []Member{
	{Slug: "miki", Name: "紬華ミキ", Title: "明月之珠", Color: "#e0453a", SortOrder: 1, HeroOrder: 3,
		YouTubeURL: "https://www.youtube.com/@mikichandesu", XURL: "https://x.com/mikichanLV1"},
	{Slug: "yura", Name: "珠恋狗ゆら", Title: "氷姿雪魄", Color: "#f29bb5", SortOrder: 2, HeroOrder: 1,
		YouTubeURL: "https://youtube.com/@mikoinu_yura", XURL: "https://x.com/Mikoinyu"},
	{Slug: "suu-tenka", Name: "四天花", Title: "四華開嶺", Color: "#3fbf9f", SortOrder: 3, HeroOrder: 2,
		YouTubeURL: "https://youtube.com/@四天花", XURL: "https://x.com/suu_tenka"},
	{Slug: "orion", Name: "orion", Title: "景星鳳凰", Color: "#35b8c4", SortOrder: 4, HeroOrder: 5,
		YouTubeURL: "https://youtube.com/@orion8052", XURL: "https://x.com/orion_niconico"},
	{Slug: "rukiruki", Name: "るきるき", Title: "天宇地廬", Color: "#b08d6e", SortOrder: 5, HeroOrder: 4,
		YouTubeURL: "https://youtube.com/@rukiruki_Ch", XURL: "https://x.com/rukiruki_Ch"},
}

// SeedInitial は初期メンバーを登録する。すでにいるメンバーは書き換えない。
func SeedInitial(ctx context.Context, db *gorm.DB) error {
	for _, m := range initialMembers {
		if err := db.WithContext(ctx).Where(Member{Slug: m.Slug}).FirstOrCreate(&m).Error; err != nil {
			return fmt.Errorf("create member %s: %w", m.Slug, err)
		}
	}
	return nil
}
