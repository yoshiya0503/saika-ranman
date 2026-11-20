package member

import (
	"context"
	"errors"
	"io"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/storage"
)

// ImageStorage は立ち絵の保存先。
type ImageStorage interface {
	SaveImage(ctx context.Context, folder, name string, r io.Reader) (string, error)
	Delete(ctx context.Context, url string) error
}

// RegisterRoutes は、誰でも読めるメンバーの API を登録する。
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

// RegisterAdminRoutes は管理画面用のメンバーの API を登録する。ログインの確認は呼び出し側で済ませておく。
//
//	GET    /members            一覧
//	POST   /members            追加
//	GET    /members/:id        1 人
//	PUT    /members/:id        編集
//	DELETE /members/:id        削除
//	POST   /members/:id/image  立ち絵の差し替え(multipart の image)
func RegisterAdminRoutes(router fiber.Router, store *Store, images ImageStorage) {
	router.Get("/members", func(c fiber.Ctx) error {
		members, err := store.List(c.Context())
		if err != nil {
			return err
		}
		return c.JSON(members)
	})

	router.Post("/members", func(c fiber.Ctx) error {
		var in Input
		if err := c.Bind().JSON(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "入力の形式が正しくありません")
		}
		m, err := store.Create(c.Context(), in)
		if err != nil {
			return httpError(err)
		}
		return c.Status(fiber.StatusCreated).JSON(m)
	})

	router.Get("/members/:id", func(c fiber.Ctx) error {
		m, err := store.Get(c.Context(), fiber.Params[uint](c, "id"))
		if err != nil {
			return httpError(err)
		}
		return c.JSON(m)
	})

	router.Put("/members/:id", func(c fiber.Ctx) error {
		var in Input
		if err := c.Bind().JSON(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "入力の形式が正しくありません")
		}
		m, err := store.Update(c.Context(), fiber.Params[uint](c, "id"), in)
		if err != nil {
			return httpError(err)
		}
		return c.JSON(m)
	})

	router.Delete("/members/:id", func(c fiber.Ctx) error {
		m, err := store.Delete(c.Context(), fiber.Params[uint](c, "id"))
		if err != nil {
			return httpError(err)
		}
		deleteImage(c.Context(), images, m.ImageURL)
		return c.SendStatus(fiber.StatusNoContent)
	})

	router.Post("/members/:id/image", func(c fiber.Ctx) error {
		id := fiber.Params[uint](c, "id")
		current, err := store.Get(c.Context(), id)
		if err != nil {
			return httpError(err)
		}
		header, err := c.FormFile("image")
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "画像を選んでください")
		}
		file, err := header.Open()
		if err != nil {
			return err
		}
		defer file.Close()

		imageURL, err := images.SaveImage(c.Context(), "members", current.Slug, file)
		if errors.Is(err, storage.ErrUnsupportedType) {
			return fiber.NewError(fiber.StatusBadRequest, "画像は PNG、JPEG、WebP のいずれかにしてください")
		}
		if err != nil {
			return err
		}
		m, previous, err := store.SetImage(c.Context(), id, imageURL)
		if err != nil {
			deleteImage(c.Context(), images, imageURL)
			return httpError(err)
		}
		deleteImage(c.Context(), images, previous)
		return c.JSON(m)
	})
}

// deleteImage は使われなくなった立ち絵を消す。消せなくても操作自体は成功として扱い、ログにだけ残す。
func deleteImage(ctx context.Context, images ImageStorage, url string) {
	if url == "" {
		return
	}
	if err := images.Delete(ctx, url); err != nil {
		log.Printf("member: delete unused image %s: %v", url, err)
	}
}

func httpError(err error) error {
	switch {
	case errors.Is(err, ErrInvalid):
		return fiber.NewError(fiber.StatusBadRequest, strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": "))
	case errors.Is(err, ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, "メンバーが見つかりません")
	case errors.Is(err, ErrSlugTaken):
		return fiber.NewError(fiber.StatusConflict, "そのURL用の名前は、ほかのメンバーが使っています")
	}
	return err
}
