package handlers_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
)

func TestDiscordLoginSendsTheUserToDiscordWithAState(t *testing.T) {
	a, _, _ := newTestApp(t)
	res := do(t, a, http.MethodGet, "/admin/v1/auth/discord", nil)

	location, err := url.Parse(res.Header.Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "discord.test", location.Host)
	state := cookie(res, constants.OAuthStateCookie)
	require.NotNil(t, state)
	assert.GreaterOrEqual(t, len(state.Value), 16)
	assert.Equal(t, location.Query().Get("state"), state.Value, "URL の state と Cookie の値が同じ")
	assert.True(t, state.HttpOnly)
}

func TestOwnerLogsInThroughDiscord(t *testing.T) {
	a, _, _ := newTestApp(t)
	res := discordLogin(t, a, ownerDiscordID)

	assert.Equal(t, "/admin/", res.Header.Get("Location"))
	session := cookie(res, constants.SessionCookie)
	require.NotNil(t, session)
	assert.True(t, session.HttpOnly, "JavaScript から読めない")
	assert.Equal(t, http.SameSiteLaxMode, session.SameSite)

	me := do(t, a, http.MethodGet, "/admin/v1/auth/me", nil, session)
	require.Equal(t, http.StatusOK, me.StatusCode)
	admin := decode[models.Admin](t, me)
	assert.Equal(t, ownerDiscordID, admin.DiscordID)
	assert.Equal(t, "表示名1001", admin.Name)
	assert.Equal(t, constants.RoleOwner, admin.Role)
	assert.Equal(t, "https://cdn.discordapp.com/avatars/1001/abc.png", admin.AvatarURL)
}

func TestSessionCookieIsSecureOutsideDevelopment(t *testing.T) {
	a, _, _ := newTestApp(t, func(cfg *config.Config) { cfg.Env = "production" })
	assert.True(t, cookie(discordLogin(t, a, ownerDiscordID), constants.SessionCookie).Secure)
}

func TestStrangerCanPassDiscordButGetsNoSession(t *testing.T) {
	a, db, _ := newTestApp(t)

	// 承認されるまでは、何度ログインし直しても入れない
	for range 2 {
		res := discordLogin(t, a, strangerDiscordID)
		assert.Equal(t, "/admin/authentication?status=pending", res.Header.Get("Location"))
		assert.Nil(t, cookie(res, constants.SessionCookie))
	}

	strangers, err := gorm.G[models.Admin](db).Where("discord_id = ?", strangerDiscordID).Find(t.Context())
	require.NoError(t, err)
	require.Len(t, strangers, 1, "承認待ちとして 1 回だけ記録される")
	assert.Equal(t, constants.StatusPending, strangers[0].Status)
}

func TestSuspendedAdminIsToldSoAndGetsNoSession(t *testing.T) {
	a, db, _ := newTestApp(t)
	session, editor := loginEditor(t, a, db, strangerDiscordID)
	_, err := gorm.G[models.Admin](db).Where("id = ?", editor.ID).Update(t.Context(), "status", constants.StatusSuspended)
	require.NoError(t, err)

	assert.Equal(t, http.StatusUnauthorized, do(t, a, http.MethodGet, "/admin/v1/auth/me", nil, session).StatusCode, "止めた時点で、ログイン中でも入れなくなる")
	res := discordLogin(t, a, strangerDiscordID)
	assert.Equal(t, "/admin/authentication?status=suspended", res.Header.Get("Location"))
	assert.Nil(t, cookie(res, constants.SessionCookie))
}

func TestCallbackRejectsAForgedOrMissingState(t *testing.T) {
	a, db, _ := newTestApp(t)
	start := do(t, a, http.MethodGet, "/admin/v1/auth/discord", nil)
	state := cookie(start, constants.OAuthStateCookie)
	const callback = "/admin/v1/auth/discord/callback"

	tests := map[string]struct {
		path  string
		state *http.Cookie
	}{
		"state differs from the cookie": {callback + "?code=" + strangerDiscordID + "&state=forged", state},
		"no state cookie":               {callback + "?code=" + strangerDiscordID + "&state=" + state.Value, nil},
		"no state at all":               {callback + "?code=" + strangerDiscordID, nil},
		"no code":                       {callback + "?state=" + state.Value, state},
		"discord rejects the code":      {callback + "?code=rejected&state=" + state.Value, state},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			res := do(t, a, http.MethodGet, tt.path, nil, tt.state)
			assert.Equal(t, "/admin/authentication?status=failed", res.Header.Get("Location"))
			assert.Nil(t, cookie(res, constants.SessionCookie))
		})
	}
	count, err := gorm.G[models.Admin](db).Count(t.Context(), "*")
	require.NoError(t, err)
	assert.EqualValues(t, 1, count, "失敗したログインは管理者を作らない (いるのはオーナーだけ)")
}

func TestAdminAPIRequiresLogin(t *testing.T) {
	a, _, _ := newTestApp(t)
	forged := &http.Cookie{Name: constants.SessionCookie, Value: "forged"}
	requests := []struct{ method, path string }{
		{http.MethodGet, "/admin/v1/auth/me"},
		{http.MethodGet, "/admin/v1/members"},
		{http.MethodPost, "/admin/v1/members"},
		{http.MethodPut, "/admin/v1/members/1"},
		{http.MethodDelete, "/admin/v1/members/1"},
		{http.MethodPost, "/admin/v1/members/1/images"},
		{http.MethodPut, "/admin/v1/members/1/images/order"},
		{http.MethodDelete, "/admin/v1/members/1/images/1"},
		{http.MethodGet, "/admin/v1/news"},
		{http.MethodPost, "/admin/v1/news"},
		{http.MethodPut, "/admin/v1/news/1"},
		{http.MethodDelete, "/admin/v1/news/1"},
		{http.MethodPost, "/admin/v1/news/1/image"},
		{http.MethodGet, "/admin/v1/events"},
		{http.MethodPost, "/admin/v1/events"},
		{http.MethodPut, "/admin/v1/events/1"},
		{http.MethodDelete, "/admin/v1/events/1"},
		{http.MethodGet, "/admin/v1/teams"},
		{http.MethodPost, "/admin/v1/teams"},
		{http.MethodPut, "/admin/v1/teams/1"},
		{http.MethodDelete, "/admin/v1/teams/1"},
		{http.MethodGet, "/admin/v1/rounds"},
		{http.MethodPost, "/admin/v1/rounds"},
		{http.MethodPost, "/admin/v1/rounds/1/comments/import"},
		{http.MethodGet, "/admin/v1/oshi-comments"},
		{http.MethodDelete, "/admin/v1/oshi-comments/1"},
		{http.MethodGet, "/admin/v1/admins"},
		{http.MethodPut, "/admin/v1/admins/1"},
		{http.MethodDelete, "/admin/v1/admins/1"},
		{http.MethodPost, "/admin/v1/auth/dev-login"},
	}
	for _, r := range requests {
		for name, c := range map[string]*http.Cookie{"no cookie": nil, "forged cookie": forged} {
			res := do(t, a, r.method, r.path, nil, c)
			assert.Equal(t, http.StatusUnauthorized, res.StatusCode, "%s %s with %s", r.method, r.path, name)
			assert.Nil(t, cookie(res, constants.SessionCookie))
		}
	}
}

func TestLogoutEndsTheSession(t *testing.T) {
	a, _, owner := newTestApp(t)

	require.Equal(t, http.StatusNoContent, do(t, a, http.MethodPost, "/admin/v1/auth/logout", nil, owner).StatusCode)
	res := do(t, a, http.MethodGet, "/admin/v1/auth/me", nil, owner)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode, "古い Cookie を送り直しても入れない")
}

func TestAuthConfigTellsWhichLoginsExist(t *testing.T) {
	a, _, _ := newTestApp(t)
	got := decode[map[string]bool](t, do(t, a, http.MethodGet, "/admin/v1/auth/config", nil))
	assert.Equal(t, map[string]bool{"discord": true, "dev_login": false}, got)

	noDiscord, _, _ := newTestAppWithoutLogin(t, func(cfg *config.Config) { cfg.DiscordClientID = "" })
	got = decode[map[string]bool](t, do(t, noDiscord, http.MethodGet, "/admin/v1/auth/config", nil))
	assert.False(t, got["discord"])
	assert.Equal(t, http.StatusNotFound, do(t, noDiscord, http.MethodGet, "/admin/v1/auth/discord", nil).StatusCode)
}

func TestDevLoginEntersAsOwnerWhenEnabled(t *testing.T) {
	a, _, _ := newTestAppWithoutLogin(t, func(cfg *config.Config) { cfg.AdminDevLogin = true })

	res := do(t, a, http.MethodPost, "/admin/v1/auth/dev-login", nil)
	require.Equal(t, http.StatusOK, res.StatusCode)
	session := cookie(res, constants.SessionCookie)
	require.NotNil(t, session)
	assert.Equal(t, http.StatusOK, do(t, a, http.MethodGet, "/admin/v1/admins", nil, session).StatusCode, "オーナーとして入る")
}
