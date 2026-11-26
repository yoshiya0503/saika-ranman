package services

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// SiteRevalidatePath は、サイト (apps/web) が覚えているページを捨てさせる口。サーバーからだけ呼び、外には出さない。
const SiteRevalidatePath = "/internal/revalidate"

// Site は、ページを作って返すサイトのプロセス (apps/web の Astro)。
type Site struct {
	URL    string
	client *http.Client
}

func NewSite(url string) *Site {
	return &Site{URL: strings.TrimRight(url, "/"), client: &http.Client{Timeout: 3 * time.Second}}
}

// Enabled はサイトのプロセスが設定されているか。手元で Astro の開発サーバーを直接開くときは、設定しない。
func (s *Site) Enabled() bool {
	return s.URL != ""
}

// Revalidate は、サイトが覚えているページを捨てさせる。次に開かれたとき、いまのデータで作り直される。
func (s *Site) Revalidate(ctx context.Context) error {
	if !s.Enabled() {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL+SiteRevalidatePath, nil)
	if err != nil {
		return err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("site: failed to revalidate: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return fmt.Errorf("site: revalidate returned %d", res.StatusCode)
	}
	return nil
}
