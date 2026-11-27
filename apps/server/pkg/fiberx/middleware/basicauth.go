package middleware

import (
	"crypto/subtle"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
	"golang.org/x/text/unicode/norm"
)

// 入力のゆれ。スマホやかな入力のままだと、ハイフンが別の線に、英字が全角や大文字になる
var dashes = strings.NewReplacer("–", "-", "—", "-", "‐", "-", "‑", "-", "−", "-", "ー", "-", "―", "-")

// loose は、打ち間違いではない入力のゆれ (前後の空白、大文字、全角、ハイフンに似た線) をならす。
func loose(s string) string {
	return strings.ToLower(dashes.Replace(norm.NFKC.String(strings.TrimSpace(s))))
}

// BasicAuth は公開前の確認用の鍵。名前と合言葉が合わない人には、何も見せない (401)。
// 人が手で打つものなので、入力のゆれ (loose) は同じものとして扱う。
// 同じコンテナの中からの呼び出し (サイトのプロセスが API を読む) は、外から届かないので通す。
func BasicAuth(user, password string) fiber.Handler {
	user, password = loose(user), loose(password)
	return basicauth.New(basicauth.Config{
		Realm: "saika-ranman",
		Next:  func(c fiber.Ctx) bool { return c.IsFromLocal() },
		Authorizer: func(u, p string, _ fiber.Ctx) bool {
			// どちらも必ず比べる (名前が違うときだけ早く返ると、名前が合っているかが時間で分かる)
			userOK := subtle.ConstantTimeCompare([]byte(loose(u)), []byte(user)) == 1
			passwordOK := subtle.ConstantTimeCompare([]byte(loose(p)), []byte(password)) == 1
			return userOK && passwordOK
		},
	})
}
