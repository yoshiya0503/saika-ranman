package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"index.html":       "<h1>home</h1>",
		"news/index.html":  "<h1>news</h1>",
		"404.html":         "<h1>not found</h1>",
		"_astro/style.css": "body{}",
	}
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func get(t *testing.T, cfg Config, host, path string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = host
	res, err := NewApp(cfg).Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(body)
}

func TestServesSite(t *testing.T) {
	cfg := Config{StaticDir: newTestSite(t), CanonicalHost: "example.com"}

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"top", "/", http.StatusOK, "home"},
		{"directory index", "/news/", http.StatusOK, "news"},
		{"missing page shows the 404 page", "/nope/", http.StatusNotFound, "not found"},
		{"health check", "/healthz", http.StatusOK, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, body := get(t, cfg, "example.com", tt.path)
			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
			if !strings.Contains(body, tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", body, tt.wantBody)
			}
		})
	}
}

func TestHashedAssetsAreCachedForever(t *testing.T) {
	cfg := Config{StaticDir: newTestSite(t)}

	res, _ := get(t, cfg, "example.com", "/_astro/style.css")
	if got := res.Header.Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("Cache-Control for hashed asset = %q, want immutable", got)
	}

	res, _ = get(t, cfg, "example.com", "/")
	if got := res.Header.Get("Cache-Control"); strings.Contains(got, "immutable") {
		t.Errorf("Cache-Control for page = %q, must not be immutable", got)
	}
}

func TestRedirectsWWWToCanonicalHost(t *testing.T) {
	cfg := Config{StaticDir: newTestSite(t), CanonicalHost: "example.com"}

	res, _ := get(t, cfg, "www.example.com", "/news/?a=1")
	if res.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusMovedPermanently)
	}
	if got, want := res.Header.Get("Location"), "https://example.com/news/?a=1"; got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
}
