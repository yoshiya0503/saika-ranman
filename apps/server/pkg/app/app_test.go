package app_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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

// fakeSite はサイトのプロセスの代わり。ページを返し、覚えているページを捨てろと言われた回数を数える。
type fakeSite struct {
	*httptest.Server
	revalidated atomic.Int32
}

func newFakeSite(t *testing.T) *fakeSite {
	t.Helper()
	site := &fakeSite{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<h1>home</h1>")) })
	mux.HandleFunc("GET /news/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<h1>news</h1> " + r.URL.RawQuery))
	})
	mux.HandleFunc("POST /internal/revalidate", func(w http.ResponseWriter, _ *http.Request) {
		site.revalidated.Add(1)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<h1>not found</h1>"))
	})
	site.Server = httptest.NewServer(mux)
	t.Cleanup(site.Close)
	return site
}

func newTestApp(t *testing.T, configure ...func(*config.Config)) (*fiber.App, *fakeSite) {
	t.Helper()
	site := newFakeSite(t)
	cfg := testutil.Config(t)
	cfg.CanonicalHost = "example.com"
	cfg.SiteURL = site.URL
	cfg.AdminDevLogin = true
	write(t, cfg.StaticDir, map[string]string{"_astro/style.css": "body{}", "favicon.png": "icon"})
	write(t, cfg.AdminDir, map[string]string{"index.html": "<h1>admin app</h1>", "assets/app.js": "console.log(1)"})
	for _, fn := range configure {
		fn(cfg)
	}
	return app.New(cfg, testutil.SetupDB(t)), site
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

func TestPagesComeFromTheSiteProcess(t *testing.T) {
	a, _ := newTestApp(t)
	tests := []struct {
		name, path string
		status     int
		body       string
	}{
		{"top", "/", http.StatusOK, "home"},
		{"query is passed along", "/news/?page=2", http.StatusOK, "news</h1> page=2"},
		{"missing page shows the site's 404 page", "/nope/", http.StatusNotFound, "not found"},
		{"static file is served without asking the site", "/favicon.png", http.StatusOK, "icon"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, body := get(t, a, "example.com", tt.path)
			assert.Equal(t, tt.status, res.StatusCode)
			assert.Contains(t, body, tt.body)
		})
	}
}

func TestSiteInternalsAreNotReachableFromOutside(t *testing.T) {
	a, site := newTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "/internal/revalidate", nil)
	res, err := a.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
	assert.Zero(t, site.revalidated.Load())
}

func TestWithoutASiteProcessPagesAreNotFound(t *testing.T) {
	cfg := testutil.Config(t)
	a := app.New(cfg, testutil.SetupDB(t))
	res, _ := get(t, a, "example.com", "/")
	assert.Equal(t, http.StatusNotFound, res.StatusCode, "手元では Astro の開発サーバーを直接開く")
}

func TestSiteProcessDownIsABadGateway(t *testing.T) {
	a, site := newTestApp(t)
	site.Close()
	res, _ := get(t, a, "example.com", "/")
	assert.Equal(t, http.StatusBadGateway, res.StatusCode)
}

func TestPagesWaitForTheSiteProcessToComeUp(t *testing.T) {
	// サイトの場所だけ決めておき、まだ立ち上げない
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()
	require.NoError(t, listener.Close())

	a, _ := newTestApp(t, func(cfg *config.Config) {
		cfg.SiteURL = "http://" + addr
		cfg.SiteStartTimeout = 5 * time.Second
	})
	go func() {
		time.Sleep(300 * time.Millisecond)
		l, err := net.Listen("tcp", addr)
		if err != nil {
			return
		}
		site := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<h1>home</h1>")) }))
		site.Listener = l
		site.Start()
		t.Cleanup(site.Close)
	}()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res, err := a.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode, "立ち上がるのを待ってから、ページを返す")
}

func TestAdminWritesTellTheSiteToForgetItsPages(t *testing.T) {
	a, site := newTestApp(t)
	send := func(method, path, body string, cookie *http.Cookie) *http.Response {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res, err := a.Test(req)
		require.NoError(t, err)
		return res
	}
	login := send(http.MethodPost, "/admin/v1/auth/dev-login", "", nil)
	require.Equal(t, http.StatusOK, login.StatusCode)
	session := login.Cookies()[0]
	site.revalidated.Store(0)

	require.Equal(t, http.StatusOK, send(http.MethodGet, "/admin/v1/members", "", session).StatusCode)
	assert.Zero(t, site.revalidated.Load(), "読むだけでは捨てさせない")

	require.Equal(t, http.StatusBadRequest, send(http.MethodPost, "/admin/v1/members", `{}`, session).StatusCode)
	assert.Zero(t, site.revalidated.Load(), "失敗した書き込みでは捨てさせない")

	require.Equal(t, http.StatusCreated, send(http.MethodPost, "/admin/v1/members", `{"slug":"miki","name":"紬華ミキ"}`, session).StatusCode)
	assert.EqualValues(t, 1, site.revalidated.Load(), "保存したら、サイトにページを作り直させる")

	site.Close()
	res := send(http.MethodPut, "/admin/v1/members/1", `{"slug":"miki","name":"紬華ミキ"}`, session)
	assert.Equal(t, http.StatusOK, res.StatusCode, "サイトに伝えられなくても、保存は成功する")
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
	assert.JSONEq(t, `{"discord":false,"dev_login":true}`, body)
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

func TestBasicAuthLocksEverythingButTheHealthCheck(t *testing.T) {
	a, _ := newTestApp(t, func(cfg *config.Config) {
		cfg.BasicAuthUser, cfg.BasicAuthPassword = "saika", "secret"
		write(t, cfg.UploadDir, map[string]string{"art.webp": "art"})
	})
	request := func(path string, auth func(*http.Request)) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "example.com"
		if auth != nil {
			auth(req)
		}
		res, err := a.Test(req)
		require.NoError(t, err)
		return res.StatusCode
	}

	// ページ、画像、サイトのファイル、API、管理画面とその API
	locked := []string{"/", "/news/", "/uploads/art.webp", "/favicon.png", "/_astro/style.css", "/api/v1/members", "/admin/", "/admin/v1/auth/config"}
	for _, path := range locked {
		assert.Equal(t, http.StatusUnauthorized, request(path, nil), path)
		assert.Equal(t, http.StatusUnauthorized, request(path, func(r *http.Request) { r.SetBasicAuth("saika", "wrong") }), path)
		assert.Equal(t, http.StatusUnauthorized, request(path, func(r *http.Request) { r.SetBasicAuth("someone", "secret") }), path)
		assert.Equal(t, http.StatusOK, request(path, func(r *http.Request) { r.SetBasicAuth("saika", "secret") }), path)
	}
	assert.Equal(t, http.StatusOK, request("/healthz", nil), "死活監視は鍵なしで通る")

	// 手で打つときのゆれは通す: 前後の空白、大文字、全角、ハイフンに似た線
	for _, auth := range [][2]string{{"Saika ", "secret"}, {"ｓａｉｋａ", " SECRET"}} {
		assert.Equal(t, http.StatusOK, request("/", func(r *http.Request) { r.SetBasicAuth(auth[0], auth[1]) }), auth)
	}
}
