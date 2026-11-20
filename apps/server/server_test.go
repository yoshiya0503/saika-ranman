package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/db"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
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

func TestAPI(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	conn, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Exec("TRUNCATE oshi_comments, rounds, teams RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatal(err)
	}
	if err := oshi.SeedSample(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	if err := conn.Exec("TRUNCATE members RESTART IDENTITY").Error; err != nil {
		t.Fatal(err)
	}
	if err := member.SeedInitial(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	cfg := Config{StaticDir: newTestSite(t), Oshi: oshi.NewStore(conn), Members: member.NewStore(conn)}

	t.Run("members are listed in display order without internal fields", func(t *testing.T) {
		res, body := get(t, cfg, "example.com", "/api/members")
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, body = %s", res.StatusCode, body)
		}
		var members []map[string]any
		if err := json.Unmarshal([]byte(body), &members); err != nil {
			t.Fatalf("response is not JSON: %v\n%s", err, body)
		}
		if len(members) != 5 || members[0]["slug"] != "miki" || members[0]["title"] != "明月之珠" {
			t.Errorf("members = %v, want 5 members starting with miki", members)
		}
		if _, leaked := members[0]["ID"]; leaked || strings.Contains(body, "CreatedAt") {
			t.Errorf("response exposes internal fields: %s", body)
		}
	})

	t.Run("thanks returns the latest season as JSON", func(t *testing.T) {
		res, body := get(t, cfg, "example.com", "/api/oshi/thanks")
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, body = %s", res.StatusCode, body)
		}
		var summary oshi.Summary
		if err := json.Unmarshal([]byte(body), &summary); err != nil {
			t.Fatalf("response is not JSON: %v\n%s", err, body)
		}
		if summary.Season != 1 || len(summary.Rounds) != 3 || len(summary.Top) != oshi.TopSupporterCount {
			t.Errorf("season = %d, rounds = %d, top = %d; want 1, 3, %d",
				summary.Season, len(summary.Rounds), len(summary.Top), oshi.TopSupporterCount)
		}
		if summary.Rounds[0].Round != 3 {
			t.Errorf("first round = %d, want the newest (3)", summary.Rounds[0].Round)
		}
	})

	t.Run("a season with no rounds returns empty lists, not null", func(t *testing.T) {
		_, body := get(t, cfg, "example.com", "/api/oshi/thanks?season=99")
		if !strings.Contains(body, `"rounds":[]`) || !strings.Contains(body, `"top":[]`) {
			t.Errorf("body = %s, want empty rounds and top arrays", body)
		}
	})

	t.Run("unknown API path is a plain 404, not the site's 404 page", func(t *testing.T) {
		res, body := get(t, cfg, "example.com", "/api/nope")
		if res.StatusCode != http.StatusNotFound || strings.Contains(body, "not found") {
			t.Errorf("status = %d, body = %q; want 404 without the HTML page", res.StatusCode, body)
		}
	})
}
