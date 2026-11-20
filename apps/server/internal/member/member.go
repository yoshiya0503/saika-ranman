// Package member はチームのメンバーの情報を扱う。
package member

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// Member はチームのメンバー。JSON の形がそのまま API の返す形になる。
type Member struct {
	ID uint `gorm:"primaryKey" json:"-"`
	// Slug は URL に使う名前。/members/<slug>/
	Slug string `gorm:"uniqueIndex;not null" json:"slug"`
	Name string `gorm:"not null" json:"name"`
	// Title は二つ名(四字熟語)。
	Title   string `gorm:"not null;default:''" json:"title"`
	Profile string `gorm:"not null;default:''" json:"profile"`
	// Color はイメージカラー(#rrggbb)。
	Color string `gorm:"not null;default:''" json:"color"`
	// ImageURL は立ち絵の URL。未登録なら空。
	ImageURL   string `gorm:"not null;default:''" json:"imageUrl"`
	YouTubeURL string `gorm:"not null;default:''" json:"youtubeUrl"`
	XURL       string `gorm:"not null;default:''" json:"xUrl"`
	// SortOrder は一覧での並び順。小さいほうが先。
	SortOrder int `gorm:"not null;default:0" json:"sortOrder"`
	// HeroOrder はトップの整列での並び順(左から)。小さいほうが左。
	HeroOrder int       `gorm:"not null;default:0" json:"heroOrder"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// Models はこのパッケージが使うテーブルのモデル。
func Models() []any {
	return []any{&Member{}}
}

// Store はメンバーを DB から読み書きする。
type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

// List はメンバーを一覧の並び順で返す。
func (s *Store) List(ctx context.Context) ([]Member, error) {
	members := []Member{}
	if err := s.db.WithContext(ctx).Order("sort_order, id").Find(&members).Error; err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	return members, nil
}

// RegisterRoutes はメンバーの API を登録する。
//
//	GET /members  メンバーの一覧
func RegisterRoutes(router fiber.Router, store *Store) {
	router.Get("/members", func(c fiber.Ctx) error {
		members, err := store.List(c.Context())
		if err != nil {
			return err
		}
		return c.JSON(members)
	})
}
