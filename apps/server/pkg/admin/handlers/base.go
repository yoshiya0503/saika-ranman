// Package handlers は管理画面向け (/admin/v1) の HTTP ハンドラ。構造体と HTTP ハンドラのメソッドだけを置く。
package handlers

import (
	"bytes"
	"io"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

// BaseHandler は各ハンドラに埋め込む共通の処理 (ID の解釈、権限、画像の保存)。
type BaseHandler struct{}

func NewBaseHandler() *BaseHandler {
	return &BaseHandler{}
}

func (h *BaseHandler) ParseID(c fiber.Ctx) (uint, error) {
	id := fiber.Params[uint](c, "id")
	if id == 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	return id, nil
}

func (h *BaseHandler) Admin(c fiber.Ctx) *models.Admin {
	return appctx.From(c).CurrentAdmin()
}

// RequireOwner はオーナーだけができる操作の入口で呼ぶ。
func (h *BaseHandler) RequireOwner(c fiber.Ctx) error {
	if !h.Admin(c).IsOwner() {
		return fiber.ErrForbidden
	}
	return nil
}

// SaveImage は multipart の file を、縮小した WebP にして保存し、公開 URL を返す。拡張子や Content-Type ヘッダは信用せず、画像として読めるかで判定する。
func (h *BaseHandler) SaveImage(c fiber.Ctx) (string, error) {
	ctx := appctx.From(c)
	maxBytes := ctx.Config().UploadMaxBytes

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return "", validation.Errorf("file is required")
	}
	if fileHeader.Size > maxBytes {
		return "", fiber.NewError(fiber.StatusRequestEntityTooLarge, "file is too large")
	}
	f, err := fileHeader.Open()
	if err != nil {
		return "", validation.Errorf("failed to open uploaded file")
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return "", validation.Errorf("failed to read uploaded file")
	}
	image, err := services.OptimizeImage(data, services.ImageLimits{
		MaxEdge:   ctx.Config().ImageMaxEdge,
		MaxPixels: ctx.Config().ImageMaxPixels,
		Quality:   ctx.Config().ImageQuality,
	})
	if err != nil {
		return "", err
	}
	name, err := services.RandomName(".webp")
	if err != nil {
		return "", err
	}
	return ctx.Storage().Save(c.Context(), name, "image/webp", bytes.NewReader(image))
}

// replaceWritable は id の行の、書ける列 (models.XWritable) を input の内容で全部置き換え、書き込み後の行を返す。
// 選んだ列はゼロ値 (空文字、0、false) も書く。行がなければ gorm.ErrRecordNotFound。
func replaceWritable[T any](c fiber.Ctx, id uint, writable []string, input *T) (T, error) {
	db := appctx.From(c).DB()
	var model T
	result := db.Model(&model).Where("id = ?", id).Select(writable).Updates(input)
	if result.Error != nil {
		return model, result.Error
	}
	if result.RowsAffected == 0 {
		return model, gorm.ErrRecordNotFound
	}
	return gorm.G[T](db).Where("id = ?", id).First(c.Context())
}

// deleteByID は id の行を消す。行がなければ gorm.ErrRecordNotFound。
func deleteByID[T any](c fiber.Ctx, id uint) error {
	n, err := gorm.G[T](appctx.From(c).DB()).Where("id = ?", id).Delete(c.Context())
	if err != nil {
		return err
	}
	if n == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// setImage は id の行の画像列 column を url にし (空なら NULL)、それまでのファイル current を消して、書き込み後の行を返す。
// DB に書けなければ新しいファイルの方を消す。
func setImage[T any](c fiber.Ctx, id uint, column string, current *string, url string) (T, error) {
	var value any
	if url != "" {
		value = url
	}
	rows := gorm.G[T](appctx.From(c).DB()).Where("id = ?", id)
	if _, err := rows.Update(c.Context(), column, value); err != nil {
		if url != "" {
			deleteImage(c, url)
		}
		var zero T
		return zero, err
	}
	if current != nil && *current != "" {
		deleteImage(c, *current)
	}
	return rows.First(c.Context())
}

// deleteImage は使われなくなった画像を消す。消せなくても操作自体は成功として扱い、ログにだけ残す。
func deleteImage(c fiber.Ctx, url string) {
	if err := appctx.From(c).Storage().Delete(c.Context(), url); err != nil {
		slog.Warn("failed to delete image", "url", url, "error", err)
	}
}
