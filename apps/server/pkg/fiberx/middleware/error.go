// Package middleware は Fiber のミドルウェア。業務の処理は入れない。
package middleware

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/fiberx/validation"
)

// ErrorHandler はエラーを {"error": "..."} に変換する。ハンドラは return err するだけでよい。
// 検証の失敗は {"error": "validation failed", "fields": {"<json 名>": "<理由>"}}。
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "internal server error"

	var fiberErr *fiber.Error
	var valErr *validation.Error
	var bindErr *fiber.BindError
	switch {
	case errors.As(err, &valErr):
		if len(valErr.Fields) > 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "validation failed", "fields": valErr.Fields})
		}
		code = fiber.StatusBadRequest
		message = valErr.Message
	case errors.As(err, &bindErr):
		code = fiber.StatusBadRequest
		message = "invalid request body"
	case errors.As(err, &fiberErr):
		code = fiberErr.Code
		message = fiberErr.Message
	case errors.Is(err, gorm.ErrRecordNotFound):
		code = fiber.StatusNotFound
		message = "not found"
	case errors.Is(err, gorm.ErrDuplicatedKey):
		code = fiber.StatusConflict
		message = "already exists"
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		code = fiber.StatusBadRequest
		message = "referenced record not found"
	default:
		// 想定していないエラーは中身を外に出さず、ログにだけ残す
		slog.Error("unhandled error", "method", c.Method(), "path", c.Path(), "error", err)
	}

	return c.Status(code).JSON(fiber.Map{"error": message})
}
