package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/services"
)

// OshiThanks はサイトのチームへの推しコメのまとめを返す。?season=N を省くと最新のシーズン。
func OshiThanks(c fiber.Ctx) error {
	ctx := appctx.From(c)
	season := fiber.Query[int](c, "season")
	if season == 0 {
		latest, err := services.LatestOshiSeason(c.Context(), ctx.DB())
		if err != nil {
			return err
		}
		season = latest
	}

	summary, err := services.SummarizeOshi(c.Context(), ctx.DB(), season, ctx.Config().OshiTopCount)
	// チームがまだ登録されていない間は、エラーにせず空のまとめを返す
	if err != nil && !errors.Is(err, services.ErrNoOwnTeam) {
		return err
	}
	return c.JSON(summary)
}
