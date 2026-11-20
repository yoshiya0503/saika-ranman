package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

// AuthHandler は管理画面のログイン。Discord でログインし、ログイン状態は Cookie に持つ。
type AuthHandler struct {
	*BaseHandler
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{BaseHandler: NewBaseHandler()}
}

// AuthConfig はログイン画面が出すログイン方法。
type AuthConfig struct {
	Discord  bool `json:"discord"`
	DevLogin bool `json:"dev_login"`
}

func (h *AuthHandler) Config(c fiber.Ctx) error {
	cfg := appctx.From(c).Config()
	return c.JSON(AuthConfig{Discord: cfg.DiscordEnabled(), DevLogin: cfg.AdminDevLogin})
}

// DiscordLogin は利用者を Discord のログインページへ送る。
func (h *AuthHandler) DiscordLogin(c fiber.Ctx) error {
	ctx := appctx.From(c)
	if !ctx.Config().DiscordEnabled() {
		return fiber.NewError(fiber.StatusNotFound, "discord login is not configured")
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	state := hex.EncodeToString(raw)
	// 戻ってきたときに同じ値かを確かめ、他人が始めたログインを押し付けられないようにする
	h.setCookie(c, constants.OAuthStateCookie, state, 10*time.Minute)
	return c.Redirect().To(ctx.Discord().AuthorizeURL(state))
}

// DiscordCallback は Discord から戻ってくる先。有効な管理者ならログイン状態を作って管理画面へ戻す。
// Discord の応答を待つあいだ DB を掴まないよう、全体のトランザクションの外で動く (app.ExternalRoutes)。
func (h *AuthHandler) DiscordCallback(c fiber.Ctx) error {
	ctx := appctx.From(c)
	cfg := ctx.Config()
	if !cfg.DiscordEnabled() {
		return fiber.NewError(fiber.StatusNotFound, "discord login is not configured")
	}

	want := c.Cookies(constants.OAuthStateCookie)
	c.ClearCookie(constants.OAuthStateCookie)
	code := c.Query("code")
	if want == "" || code == "" || subtle.ConstantTimeCompare([]byte(want), []byte(c.Query("state"))) != 1 {
		return c.Redirect().To(loginURL(cfg.AdminURL, "failed"))
	}
	profile, err := ctx.Discord().FetchProfile(c.Context(), code)
	if err != nil {
		slog.Warn("discord login failed", "error", err)
		return c.Redirect().To(loginURL(cfg.AdminURL, "failed"))
	}

	admin, err := services.SignIn(c.Context(), ctx.DB(), profile, cfg.OwnerDiscordIDs())
	if err != nil {
		return err
	}
	// Discord の確認が通っても、有効な管理者でなければログイン状態は作らない
	if !admin.IsActive() {
		return c.Redirect().To(loginURL(cfg.AdminURL, admin.Status))
	}
	if err := h.startSession(c, admin); err != nil {
		return err
	}
	return c.Redirect().To(cfg.AdminURL)
}

// DevLogin は Discord なしでオーナーとして入る。設定 admin_dev_login (開発環境だけ) のときにだけルートがある。
func (h *AuthHandler) DevLogin(c fiber.Ctx) error {
	profile := services.DiscordProfile{ID: constants.DevDiscordID, Name: "開発用ユーザー"}
	admin, err := services.SignIn(c.Context(), appctx.From(c).DB(), profile, []string{constants.DevDiscordID})
	if err != nil {
		return err
	}
	if err := h.startSession(c, admin); err != nil {
		return err
	}
	return c.JSON(admin)
}

func (h *AuthHandler) Me(c fiber.Ctx) error {
	return c.JSON(h.Admin(c))
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	if token := c.Cookies(constants.SessionCookie); token != "" {
		if err := models.EndSession(c.Context(), appctx.From(c).DB(), token); err != nil {
			return err
		}
	}
	c.ClearCookie(constants.SessionCookie)
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AuthHandler) startSession(c fiber.Ctx, admin models.Admin) error {
	ctx := appctx.From(c)
	ttl := ctx.Config().SessionTTL
	token, err := admin.StartSession(c.Context(), ctx.DB(), ttl)
	if err != nil {
		return err
	}
	h.setCookie(c, constants.SessionCookie, token, ttl)
	return nil
}

// setCookie は JavaScript から読めない Cookie を置く。
// SameSite=Lax なので、よそのサイトからの POST / PUT / DELETE にはこの Cookie が付かない。
func (h *AuthHandler) setCookie(c fiber.Ctx, name, value string, ttl time.Duration) {
	c.Cookie(&fiber.Cookie{
		Name: name, Value: value, Path: "/", Expires: time.Now().Add(ttl),
		HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode,
		// 手元 (http://localhost) では HTTPS でなくても送る
		Secure: !appctx.From(c).Config().IsDevelopment(),
	})
}

// loginURL は、ログインできなかった理由を付けたログイン画面の URL。
func loginURL(adminURL, status string) string {
	return strings.TrimSuffix(adminURL, "/") + "/authentication?status=" + status
}
