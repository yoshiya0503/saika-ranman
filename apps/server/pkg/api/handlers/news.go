package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/pagination"
	"saika-ranman/server/pkg/models"
)

// published は、いまサイトに出してよいニュース (下書きと、まだ時刻の来ていない予約を除く)。
func published(c fiber.Ctx) gorm.ChainInterface[models.News] {
	return gorm.G[models.News](appctx.From(c).DB()).Where("published_at IS NOT NULL AND published_at <= ?", time.Now())
}

// ListNews は公開中のニュースを新しい順に返す (limit / offset、総件数は X-Total-Count)。
func ListNews(c fiber.Ctx) error {
	news, err := pagination.Find(c, published(c), "published_at DESC, id DESC")
	if err != nil {
		return err
	}
	return c.JSON(news)
}

// GetNews は公開中のニュースを 1 件返す。下書きや予約は、ID を知っていても見えない (404)。
func GetNews(c fiber.Ctx) error {
	news, err := published(c).Where("id = ?", fiber.Params[uint](c, "id")).First(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(news)
}
