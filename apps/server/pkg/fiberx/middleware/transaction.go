package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/samber/lo"

	"saika-ranman/server/pkg/fiberx/appctx"
)

// Transaction はリクエストを 1 つのトランザクションで包む。エラーか 4xx / 5xx ならロールバックする。
//
// skip は "METHOD /path/prefix" の列挙で、一致するルートは包まない (外部 API を呼ぶルート用。
// 応答待ちの間 DB のコネクションとロックを占有し続けないため)。そのルートでは DB() が素の接続を返す。
func Transaction(skip ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if skipTransaction(c, skip) {
			return c.Next()
		}

		tx := appctx.From(c).DB().Begin()
		if tx.Error != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to begin transaction")
		}
		appctx.From(c).SetTx(tx)

		err := c.Next()
		if err != nil || c.Response().StatusCode() >= 400 {
			tx.Rollback()
			return err
		}
		if commitErr := tx.Commit().Error; commitErr != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to commit transaction")
		}
		return nil
	}
}

func skipTransaction(c fiber.Ctx, skip []string) bool {
	return lo.ContainsBy(skip, func(s string) bool {
		method, prefix, ok := strings.Cut(s, " ")
		// ルーティングは大文字小文字を区別しないので、ここも揃える
		return ok && c.Method() == method && strings.HasPrefix(strings.ToLower(c.Path()), strings.ToLower(prefix))
	})
}
