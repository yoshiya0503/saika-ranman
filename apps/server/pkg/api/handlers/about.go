package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
)

// GetAbout はチーム紹介の文章と、応援の合言葉 (サイトのチームの、推しコメと判定する文言) を返す。
// チームがまだ登録されていない間は、合言葉は空。
func GetAbout(c fiber.Ctx) error {
	db := appctx.From(c).DB()
	about, err := models.FindAbout(c.Context(), db)
	if err != nil {
		return err
	}
	own, err := gorm.G[models.Team](db).Where("is_own").First(c.Context())
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return c.JSON(struct {
		models.About
		OshiPhrase string `json:"oshi_phrase"`
	}{about, own.Phrase})
}
