package oshi

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

// RegisterRoutes は推しコメの API を登録する。
//
//	GET /oshi/thanks?season=N  サイトのチームへの推しコメのまとめ。season を省くと最新のシーズン。
func RegisterRoutes(router fiber.Router, store *Store) {
	router.Get("/oshi/thanks", func(c fiber.Ctx) error {
		season := fiber.Query[int](c, "season")
		if season == 0 {
			latest, err := store.LatestSeason(c.Context())
			if err != nil {
				return err
			}
			season = latest
		}

		summary, err := store.Summarize(c.Context(), season)
		// チームがまだ登録されていない間は、エラーにせず空のまとめを返す。
		if err != nil && !errors.Is(err, ErrNoOwnTeam) {
			return err
		}
		return c.JSON(summary)
	})
}
