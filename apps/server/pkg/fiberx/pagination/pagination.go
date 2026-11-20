// Package pagination は一覧の決まり。limit / offset で 1 ページを切り、総件数を X-Total-Count に入れる。
package pagination

import (
	"context"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/fiberx/appctx"
)

type Pagination struct {
	Limit  int
	Offset int
}

func NewFromQuery(c fiber.Ctx, cfg *config.Config) Pagination {
	limit := fiber.Query[int](c, "limit", cfg.PageSizeDefault)
	offset := fiber.Query[int](c, "offset", 0)
	if limit <= 0 || limit > cfg.PageSizeMax {
		limit = cfg.PageSizeDefault
	}
	if offset < 0 {
		offset = 0
	}
	return Pagination{Limit: limit, Offset: offset}
}

// Query は gorm.G[T] そのもの (gorm.Interface[T]) と条件を足した後の gorm.ChainInterface[T] の両方を受けるための共通部分。
type Query[T any] interface {
	Where(query any, args ...any) gorm.ChainInterface[T]
	Limit(limit int) gorm.ChainInterface[T]
	Count(ctx context.Context, column string) (int64, error)
}

// Find は総件数を X-Total-Count に入れ、limit / offset で切った 1 ページを返す。
func Find[T any](c fiber.Ctx, query Query[T], order string) ([]T, error) {
	p := NewFromQuery(c, appctx.From(c).Config())
	total, err := query.Count(c.Context(), "*")
	if err != nil {
		return nil, err
	}
	results, err := query.Limit(p.Limit).Offset(p.Offset).Order(order).Find(c.Context())
	if err != nil {
		return nil, err
	}
	c.Set("X-Total-Count", strconv.FormatInt(total, 10))
	return results, nil
}
