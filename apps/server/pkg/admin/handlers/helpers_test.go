package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/app"
	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/fiberx/appctx"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

const (
	ownerDiscordID    = "1001"
	strangerDiscordID = "2002"
)

// fakeDiscord は Discord の代わり。code に Discord のユーザー ID を渡すと、その人としてログインできる。
type fakeDiscord struct{}

func (fakeDiscord) AuthorizeURL(state string) string {
	return "https://discord.test/oauth2/authorize?state=" + state
}

func (fakeDiscord) FetchProfile(_ context.Context, code string) (services.DiscordProfile, error) {
	if code == "rejected" {
		return services.DiscordProfile{}, errors.New("discord rejected the code")
	}
	return services.DiscordProfile{ID: code, Name: "表示名" + code, AvatarURL: "https://cdn.discordapp.com/avatars/" + code + "/abc.png"}, nil
}

// newTestApp は Discord ログインを設定したアプリと、オーナーのログイン済み Cookie を返す。
func newTestApp(t *testing.T, configure ...func(*config.Config)) (*fiber.App, *gorm.DB, *http.Cookie) {
	t.Helper()
	a, db, _ := newTestAppWithoutLogin(t, configure...)
	return a, db, login(t, a, ownerDiscordID)
}

// newTestAppWithoutLogin は、まだ誰もログインしていないアプリを返す。
func newTestAppWithoutLogin(t *testing.T, configure ...func(*config.Config)) (*fiber.App, *gorm.DB, *config.Config) {
	t.Helper()
	db := testutil.SetupDB(t)
	cfg := testutil.Config(t)
	cfg.DiscordClientID, cfg.DiscordClientSecret = "client", "secret"
	cfg.DiscordRedirectURL = "http://example.com/admin/v1/auth/discord/callback"
	cfg.AdminOwnerDiscordIDs = ownerDiscordID
	for _, f := range configure {
		f(cfg)
	}
	a := app.New(cfg, db)
	appctx.SetDiscord(a, fakeDiscord{})
	return a, db, cfg
}

type multipartBody struct {
	buf         bytes.Buffer
	contentType string
}

// fileUpload は、ファイル 1 つのアップロード (multipart の file) の本文。
func fileUpload(t *testing.T, name string, content []byte) *multipartBody {
	t.Helper()
	body := &multipartBody{}
	w := multipart.NewWriter(&body.buf)
	part, err := w.CreateFormFile("file", name)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	body.contentType = w.FormDataContentType()
	return body
}

// imageUpload は画像のアップロード (multipart の file) の本文。
func imageUpload(t *testing.T, content []byte) *multipartBody {
	t.Helper()
	body := &multipartBody{}
	w := multipart.NewWriter(&body.buf)
	part, err := w.CreateFormFile("file", "art.png")
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	body.contentType = w.FormDataContentType()
	return body
}

// do は body が string なら JSON として、*multipartBody ならそのまま送る。
func do(t *testing.T, a *fiber.App, method, path string, body any, cookies ...*http.Cookie) *http.Response {
	t.Helper()
	var reader io.Reader
	contentType := ""
	switch b := body.(type) {
	case nil:
	case string:
		if b != "" {
			reader, contentType = strings.NewReader(b), "application/json"
		}
	case *multipartBody:
		reader, contentType = &b.buf, b.contentType
	}
	req := httptest.NewRequest(method, path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for _, c := range cookies {
		if c != nil {
			req.AddCookie(c)
		}
	}
	res, err := a.Test(req)
	require.NoError(t, err)
	return res
}

func decode[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	var v T
	require.NoError(t, json.NewDecoder(res.Body).Decode(&v))
	return v
}

func cookie(res *http.Response, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name && c.Value != "" {
			return c
		}
	}
	return nil
}

// discordLogin は Discord ログインを最後まで通し、戻ってきたときのレスポンスを返す。
func discordLogin(t *testing.T, a *fiber.App, discordID string) *http.Response {
	t.Helper()
	start := do(t, a, http.MethodGet, "/admin/v1/auth/discord", nil)
	location, err := url.Parse(start.Header.Get("Location"))
	require.NoError(t, err)
	callback := "/admin/v1/auth/discord/callback?code=" + discordID + "&state=" + location.Query().Get("state")
	return do(t, a, http.MethodGet, callback, nil, cookie(start, constants.OAuthStateCookie))
}

// login はログイン済みの Cookie を返す。入れない人なら失敗させる。
func login(t *testing.T, a *fiber.App, discordID string) *http.Cookie {
	t.Helper()
	session := cookie(discordLogin(t, a, discordID), constants.SessionCookie)
	require.NotNil(t, session, "discord user %s did not get a session", discordID)
	return session
}

// loginEditor は、Discord でログインしてオーナーに承認された編集者のログイン済み Cookie を返す。
func loginEditor(t *testing.T, a *fiber.App, db *gorm.DB, discordID string) (*http.Cookie, models.Admin) {
	t.Helper()
	discordLogin(t, a, discordID)
	rows := gorm.G[models.Admin](db).Where("discord_id = ?", discordID)
	_, err := rows.Update(t.Context(), "status", constants.StatusActive)
	require.NoError(t, err)
	admin, err := rows.First(t.Context())
	require.NoError(t, err)
	return login(t, a, discordID), admin
}
