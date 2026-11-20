package admin

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

const (
	sessionCookie = "saika_admin_session"
	stateCookie   = "saika_admin_oauth_state"
	userLocal     = "admin_user"
)

// Auth は管理画面のログインまわりの API。
type Auth struct {
	Store   *Store
	Discord Discord
	// AdminURL は管理画面の URL。ログインのあとここへ戻す。
	AdminURL string
	// DevLogin を true にすると、Discord なしで入れる開発用のログインを出す。本番では絶対に使わない。
	DevLogin bool
}

func (a *Auth) discordEnabled() bool {
	return a.Discord.ClientID != "" && a.Discord.ClientSecret != ""
}

// secureCookie は Cookie を HTTPS だけで送らせるかどうか。手元(http://localhost)では付けない。
func (a *Auth) secureCookie() bool {
	return strings.HasPrefix(a.Discord.RedirectURL, "https://")
}

// RegisterRoutes はログインと管理者の API を登録する。
//
//	GET    /auth/config            使えるログイン方法
//	GET    /auth/discord           Discord のログインページへ送る
//	GET    /auth/discord/callback  Discord から戻ってくる先
//	POST   /auth/dev-login         開発用のログイン(DevLogin のときだけ)
//	GET    /auth/me                ログイン中の管理者
//	POST   /auth/logout            ログアウト
//	GET    /admin-users            管理者の一覧(owner だけ)
//	GET    /admin-users/:id        管理者 1 人(owner だけ)
//	PUT    /admin-users/:id        権限と状態の変更(owner だけ)
//	DELETE /admin-users/:id        管理者の削除(owner だけ)
func (a *Auth) RegisterRoutes(router fiber.Router) {
	router.Get("/auth/config", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"discord": a.discordEnabled(), "dev_login": a.DevLogin})
	})

	router.Get("/auth/discord", func(c fiber.Ctx) error {
		if !a.discordEnabled() {
			return fiber.NewError(fiber.StatusNotFound, "Discord ログインは設定されていません")
		}
		state, err := randomHex(16)
		if err != nil {
			return err
		}
		// 戻ってきたときに同じ値かを確かめ、他人が始めたログインを押し付けられないようにする
		c.Cookie(&fiber.Cookie{
			Name: stateCookie, Value: state, Path: "/", MaxAge: 600,
			HTTPOnly: true, Secure: a.secureCookie(), SameSite: fiber.CookieSameSiteLaxMode,
		})
		return c.Redirect().To(a.Discord.AuthorizeURL(state))
	})

	router.Get("/auth/discord/callback", func(c fiber.Ctx) error {
		if !a.discordEnabled() {
			return fiber.NewError(fiber.StatusNotFound, "Discord ログインは設定されていません")
		}
		want := c.Cookies(stateCookie)
		c.ClearCookie(stateCookie)
		got := c.Query("state")
		if want == "" || subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 || c.Query("code") == "" {
			return c.Redirect().To(a.loginURL("failed"))
		}
		profile, err := a.Discord.FetchProfile(c.Context(), c.Query("code"))
		if err != nil {
			log.Printf("admin: discord login failed: %v", err)
			return c.Redirect().To(a.loginURL("failed"))
		}
		user, err := a.Store.SignIn(c.Context(), profile)
		if err != nil {
			return err
		}
		if user.Status != StatusActive {
			return c.Redirect().To(a.loginURL(user.Status))
		}
		if err := a.startSession(c, user.ID); err != nil {
			return err
		}
		return c.Redirect().To(a.AdminURL)
	})

	if a.DevLogin {
		router.Post("/auth/dev-login", func(c fiber.Ctx) error {
			user, err := a.Store.SignIn(c.Context(), Profile{DiscordID: DevDiscordID, Name: "開発用ユーザー"})
			if err != nil {
				return err
			}
			if err := a.startSession(c, user.ID); err != nil {
				return err
			}
			return c.JSON(fiber.Map{"me": user})
		})
	}

	router.Get("/auth/me", a.RequireAdmin, func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"me": CurrentUser(c)})
	})

	router.Post("/auth/logout", func(c fiber.Ctx) error {
		if token := c.Cookies(sessionCookie); token != "" {
			if err := a.Store.DeleteSession(c.Context(), token); err != nil {
				return err
			}
		}
		c.ClearCookie(sessionCookie)
		return c.SendStatus(fiber.StatusNoContent)
	})

	users := router.Group("/admin-users", a.RequireAdmin, requireOwner)
	users.Get("/", func(c fiber.Ctx) error {
		list, err := a.Store.List(c.Context())
		if err != nil {
			return err
		}
		return c.JSON(list)
	})
	users.Get("/:id", func(c fiber.Ctx) error {
		user, err := a.Store.Get(c.Context(), fiber.Params[uint](c, "id"))
		if err != nil {
			return httpError(err)
		}
		return c.JSON(user)
	})
	users.Put("/:id", func(c fiber.Ctx) error {
		var in struct {
			Role   string `json:"role"`
			Status string `json:"status"`
		}
		if err := c.Bind().JSON(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "入力の形式が正しくありません")
		}
		user, err := a.Store.SetAccess(c.Context(), CurrentUser(c).ID, fiber.Params[uint](c, "id"), in.Role, in.Status)
		if err != nil {
			return httpError(err)
		}
		return c.JSON(user)
	})
	users.Delete("/:id", func(c fiber.Ctx) error {
		if err := a.Store.Delete(c.Context(), CurrentUser(c).ID, fiber.Params[uint](c, "id")); err != nil {
			return httpError(err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}

// DevDiscordID は開発用ログインの利用者の ID。本物の Discord の ID(数字だけ)とは重ならない。
const DevDiscordID = "dev-login"

// RequireAdmin は、ログイン中の active な管理者だけを通す。
func (a *Auth) RequireAdmin(c fiber.Ctx) error {
	user, err := a.Store.UserBySession(c.Context(), c.Cookies(sessionCookie))
	if errors.Is(err, ErrNotFound) {
		return fiber.NewError(fiber.StatusUnauthorized, "ログインしてください")
	}
	if err != nil {
		return err
	}
	c.Locals(userLocal, user)
	return c.Next()
}

func requireOwner(c fiber.Ctx) error {
	if CurrentUser(c).Role != RoleOwner {
		return fiber.NewError(fiber.StatusForbidden, "この操作はオーナーだけができます")
	}
	return c.Next()
}

// CurrentUser は RequireAdmin を通ったリクエストの管理者を返す。
func CurrentUser(c fiber.Ctx) User {
	user, _ := c.Locals(userLocal).(User)
	return user
}

func (a *Auth) startSession(c fiber.Ctx, userID uint) error {
	token, err := a.Store.CreateSession(c.Context(), userID)
	if err != nil {
		return err
	}
	// SameSite=Lax なので、よそのサイトからの POST / PUT / DELETE にはこの Cookie が付かない
	c.Cookie(&fiber.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: time.Now().Add(SessionLifetime),
		HTTPOnly: true, Secure: a.secureCookie(), SameSite: fiber.CookieSameSiteLaxMode,
	})
	return nil
}

// loginURL は、ログインできなかった理由を付けたログイン画面の URL。
func (a *Auth) loginURL(status string) string {
	return strings.TrimSuffix(a.AdminURL, "/") + "/authentication?status=" + status
}

func httpError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, "管理者が見つかりません")
	case errors.Is(err, ErrInvalid):
		return fiber.NewError(fiber.StatusBadRequest, "権限または状態の値が正しくありません")
	case errors.Is(err, ErrSelfChange):
		return fiber.NewError(fiber.StatusBadRequest, "自分自身の権限や状態は変えられません")
	}
	return err
}

func randomHex(n int) (string, error) {
	raw := make([]byte, n)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}
