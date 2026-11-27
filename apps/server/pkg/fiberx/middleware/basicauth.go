package middleware

import (
	"crypto/subtle"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
)

// BasicAuth は公開前の確認用の鍵。名前と合言葉が合わない人には、何も見せない (401)。
// 同じコンテナの中からの呼び出し (サイトのプロセスが API を読む) は、外から届かないので通す。
func BasicAuth(user, password string) fiber.Handler {
	return basicauth.New(basicauth.Config{
		Realm: "saika-ranman",
		Next:  func(c fiber.Ctx) bool { return c.IsFromLocal() },
		Authorizer: func(u, p string, _ fiber.Ctx) bool {
			// どちらも必ず比べる (名前が違うときだけ早く返ると、名前が合っているかが時間で分かる)
			userOK := subtle.ConstantTimeCompare([]byte(u), []byte(user)) == 1
			passwordOK := subtle.ConstantTimeCompare([]byte(p), []byte(password)) == 1
			return userOK && passwordOK
		},
	})
}
