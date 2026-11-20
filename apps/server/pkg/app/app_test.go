package app_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/app"
	"saika-ranman/server/pkg/config"
	"saika-ranman/server/testutil"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	}
}

func newTestApp(t *testing.T) (*fiber.App, *config.Config) {
	t.Helper()
	cfg := testutil.Config(t)
	cfg.CanonicalHost = "example.com"
	write(t, cfg.StaticDir, map[string]string{
		"index.html":       "<h1>home</h1>",
		"news/index.html":  "<h1>news</h1>",
		"404.html":         "<h1>not found</h1>",
		"_astro/style.css": "body{}",
	})
	write(t, cfg.AdminDir, map[string]string{"index.html": "<h1>admin app</h1>", "assets/app.js": "console.log(1)"})
	return app.New(cfg, testutil.SetupDB(t)), cfg
}

func get(t *testing.T, a *fiber.App, host, path string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = host
	res, err := a.Test(req)
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res, string(body)
}

func TestServesSite(t *testing.T) {
	a, _ := newTestApp(t)
	tests := []struct {
		name, path string
		status     int
		body       string
	}{
		{"top", "/", http.StatusOK, "home"},
		{"directory index", "/news/", http.StatusOK, "news"},
		{"missing page shows the 404 page", "/nope/", http.StatusNotFound, "not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, body := get(t, a, "example.com", tt.path)
			assert.Equal(t, tt.status, res.StatusCode)
			assert.Contains(t, body, tt.body)
		})
	}
}

func TestHashedAssetsAreCachedForever(t *testing.T) {
	a, _ := newTestApp(t)
	res, _ := get(t, a, "example.com", "/_astro/style.css")
	assert.Contains(t, res.Header.Get("Cache-Control"), "immutable")
	res, _ = get(t, a, "example.com", "/")
	assert.NotContains(t, res.Header.Get("Cache-Control"), "immutable", "ページは更新が反映されるように")
}

func TestRedirectsWWWToCanonicalHost(t *testing.T) {
	a, _ := newTestApp(t)
	res, _ := get(t, a, "www.example.com", "/news/?a=1")
	assert.Equal(t, http.StatusMovedPermanently, res.StatusCode)
	assert.Equal(t, "https://example.com/news/?a=1", res.Header.Get("Location"))
}

func TestAdminAppIsServedForAnyAdminPath(t *testing.T) {
	a, _ := newTestApp(t)
	for _, path := range []string{"/admin/", "/admin/members", "/admin/members/3", "/admin/authentication?status=pending"} {
		res, body := get(t, a, "example.com", path)
		assert.Equal(t, http.StatusOK, res.StatusCode, path)
		assert.Contains(t, body, "admin app", path)
	}
	_, body := get(t, a, "example.com", "/admin/assets/app.js")
	assert.Contains(t, body, "console.log", "ファイルがあればそれを返す")

	// 管理画面の配信が、管理 API を隠さない
	res, body := get(t, a, "example.com", "/admin/v1/auth/config")
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.JSONEq(t, `{"discord":false,"dev_login":false}`, body)
	res, body = get(t, a, "example.com", "/admin/v1/members")
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.JSONEq(t, `{"error":"Unauthorized"}`, body)
}

func TestHealthz(t *testing.T) {
	a, _ := newTestApp(t)
	res, body := get(t, a, "example.com", "/healthz")
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.JSONEq(t, `{"status":"ok"}`, body)
	res, _ = get(t, a, "www.example.com", "/healthz")
	assert.Equal(t, http.StatusOK, res.StatusCode, "死活監視は転送しない")
}
