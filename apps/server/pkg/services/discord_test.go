package services_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/services"
)

// fakeDiscordServer は Discord の代わりをするサーバー。code に Discord のユーザー ID を渡すと、その人として応える。
func fakeDiscordServer(t *testing.T, user map[string]string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_secret") != "secret" || r.FormValue("grant_type") != "authorization_code" || r.FormValue("redirect_uri") != "https://example.com/callback" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "token-for-" + r.FormValue("code")})
	})
	mux.HandleFunc("GET /api/users/@me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-for-1001" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(user)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestDiscordAuthorizeURL(t *testing.T) {
	d := services.NewDiscordOAuth("client", "secret", "https://example.com/callback", "https://discord.com/")
	u, err := url.Parse(d.AuthorizeURL("abc"))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(u.String(), "https://discord.com/oauth2/authorize?"))
	q := u.Query()
	assert.Equal(t, "client", q.Get("client_id"))
	assert.Equal(t, "identify", q.Get("scope"), "求めるのは ID、名前、アイコンだけ")
	assert.Equal(t, "code", q.Get("response_type"))
	assert.Equal(t, "https://example.com/callback", q.Get("redirect_uri"))
	assert.Equal(t, "abc", q.Get("state"))
}

func TestDiscordFetchProfile(t *testing.T) {
	server := fakeDiscordServer(t, map[string]string{"id": "1001", "username": "ruki", "global_name": "るきるき", "avatar": "abc"})
	d := services.NewDiscordOAuth("client", "secret", "https://example.com/callback", server.URL)

	profile, err := d.FetchProfile(t.Context(), "1001")
	require.NoError(t, err)
	assert.Equal(t, services.DiscordProfile{ID: "1001", Name: "るきるき", AvatarURL: "https://cdn.discordapp.com/avatars/1001/abc.png"}, profile)
}

func TestDiscordFetchProfileFallsBackToUsername(t *testing.T) {
	server := fakeDiscordServer(t, map[string]string{"id": "1001", "username": "ruki"})
	d := services.NewDiscordOAuth("client", "secret", "https://example.com/callback", server.URL)

	profile, err := d.FetchProfile(t.Context(), "1001")
	require.NoError(t, err)
	assert.Equal(t, "ruki", profile.Name)
	assert.Empty(t, profile.AvatarURL)
}

func TestDiscordFetchProfileFailures(t *testing.T) {
	server := fakeDiscordServer(t, map[string]string{"username": "no-id"})

	wrongSecret := services.NewDiscordOAuth("client", "wrong", "https://example.com/callback", server.URL)
	_, err := wrongSecret.FetchProfile(t.Context(), "1001")
	assert.ErrorContains(t, err, "exchange code")

	d := services.NewDiscordOAuth("client", "secret", "https://example.com/callback", server.URL)
	_, err = d.FetchProfile(t.Context(), "9999")
	assert.ErrorContains(t, err, "fetch user", "トークンが通らなければ失敗")
	_, err = d.FetchProfile(t.Context(), "1001")
	assert.ErrorContains(t, err, "no id", "ID のない応答は受け付けない")
}
