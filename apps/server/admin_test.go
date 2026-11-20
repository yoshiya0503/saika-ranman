package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/admin"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/dbtest"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/storage"
)

const (
	ownerDiscordID    = "1001"
	strangerDiscordID = "2002"
)

// fakeDiscord は Discord の代わりをするサーバー。code に Discord のユーザー ID を渡すと、その人としてログインできる。
func fakeDiscord(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_secret") != "secret" || r.FormValue("grant_type") != "authorization_code" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"access_token": "token-for-" + r.FormValue("code")})
	})
	mux.HandleFunc("GET /api/users/@me", func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer token-for-")
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"id": id, "username": "user" + id, "global_name": "表示名" + id, "avatar": "abc"})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

type adminEnv struct {
	t       *testing.T
	cfg     Config
	store   *admin.Store
	uploads string
}

func newAdminEnv(t *testing.T) *adminEnv {
	t.Helper()
	conn := dbtest.Open(t)
	store := admin.NewStore(conn, []string{ownerDiscordID})
	uploads := t.TempDir()
	adminDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(adminDir, "index.html"), []byte("<h1>admin app</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	return &adminEnv{t: t, store: store, uploads: uploads, cfg: Config{
		StaticDir: newTestSite(t),
		AdminDir:  adminDir,
		Members:   member.NewStore(conn),
		Uploads:   &storage.Local{Dir: uploads, URLPrefix: "/uploads"},
		Auth: &admin.Auth{
			Store: store,
			Discord: admin.Discord{
				ClientID: "client", ClientSecret: "secret",
				RedirectURL: "http://example.com/api/admin/v1/auth/discord/callback",
				BaseURL:     fakeDiscord(t).URL,
			},
			AdminURL: "/admin/",
		},
	}}
}

type response struct {
	status  int
	body    string
	header  http.Header
	cookies []*http.Cookie
}

func (r response) cookie(name string) *http.Cookie {
	for _, c := range r.cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func (e *adminEnv) do(method, path string, body any, cookies ...*http.Cookie) response {
	e.t.Helper()
	var reader io.Reader
	contentType := ""
	switch b := body.(type) {
	case nil:
	case *multipartBody:
		reader, contentType = &b.buf, b.contentType
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			e.t.Fatal(err)
		}
		reader, contentType = bytes.NewReader(raw), "application/json"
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
	res, err := NewApp(e.cfg).Test(req)
	if err != nil {
		e.t.Fatal(err)
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatal(err)
	}
	return response{status: res.StatusCode, body: string(raw), header: res.Header, cookies: res.Cookies()}
}

type multipartBody struct {
	buf         bytes.Buffer
	contentType string
}

func imageUpload(t *testing.T, content []byte) *multipartBody {
	t.Helper()
	body := &multipartBody{}
	w := multipart.NewWriter(&body.buf)
	part, err := w.CreateFormFile("image", "art.png")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(content)
	w.Close()
	body.contentType = w.FormDataContentType()
	return body
}

// discordLogin は Discord ログインを最後まで通し、戻ってきたときのレスポンスを返す。
func (e *adminEnv) discordLogin(discordID string) response {
	e.t.Helper()
	start := e.do(http.MethodGet, "/api/admin/v1/auth/discord", nil)
	location, err := url.Parse(start.header.Get("Location"))
	if err != nil || start.status != http.StatusSeeOther && start.status != http.StatusFound {
		e.t.Fatalf("login start: status = %d, location = %q", start.status, start.header.Get("Location"))
	}
	state := location.Query().Get("state")
	callback := "/api/admin/v1/auth/discord/callback?code=" + discordID + "&state=" + state
	return e.do(http.MethodGet, callback, nil, start.cookie("saika_admin_oauth_state"))
}

// session はログイン済みの Cookie を返す。
func (e *adminEnv) session(discordID string) *http.Cookie {
	e.t.Helper()
	cookie := e.discordLogin(discordID).cookie("saika_admin_session")
	if cookie == nil || cookie.Value == "" {
		e.t.Fatalf("discord user %s did not get a session", discordID)
	}
	return cookie
}

// editorSession は、owner に承認された editor のログイン済み Cookie を返す。
func (e *adminEnv) editorSession(owner *http.Cookie, discordID string) *http.Cookie {
	e.t.Helper()
	e.discordLogin(discordID)
	var users []admin.User
	json.Unmarshal([]byte(e.do(http.MethodGet, "/api/admin/v1/admin-users", nil, owner).body), &users)
	for _, u := range users {
		if u.DiscordID == discordID {
			approve := map[string]string{"role": admin.RoleEditor, "status": admin.StatusActive}
			if res := e.do(http.MethodPut, "/api/admin/v1/admin-users/"+itoa(u.ID), approve, owner); res.status != http.StatusOK {
				e.t.Fatalf("approve: status = %d, body = %s", res.status, res.body)
			}
		}
	}
	return e.session(discordID)
}

func itoa(id uint) string {
	raw, _ := json.Marshal(id)
	return string(raw)
}

func TestDiscordLoginSendsTheUserToDiscordWithAState(t *testing.T) {
	e := newAdminEnv(t)
	res := e.do(http.MethodGet, "/api/admin/v1/auth/discord", nil)

	location, err := url.Parse(res.header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	q := location.Query()
	if !strings.HasPrefix(location.String(), e.cfg.Auth.Discord.BaseURL+"/oauth2/authorize?") ||
		q.Get("client_id") != "client" || q.Get("scope") != "identify" || q.Get("response_type") != "code" ||
		q.Get("redirect_uri") != e.cfg.Auth.Discord.RedirectURL {
		t.Errorf("Location = %s, want Discord's authorize page with client_id, identify scope and redirect_uri", location)
	}
	state := res.cookie("saika_admin_oauth_state")
	if state == nil || len(state.Value) < 16 || state.Value != q.Get("state") || !state.HttpOnly {
		t.Errorf("state cookie = %+v, want an HttpOnly cookie equal to the state in the URL (%q)", state, q.Get("state"))
	}
}

func TestOwnerLogsInThroughDiscord(t *testing.T) {
	e := newAdminEnv(t)
	res := e.discordLogin(ownerDiscordID)

	if got := res.header.Get("Location"); got != "/admin/" {
		t.Errorf("Location = %q, want /admin/", got)
	}
	session := res.cookie("saika_admin_session")
	if session == nil || session.Value == "" || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie = %+v, want an HttpOnly SameSite=Lax cookie", session)
	}

	me := e.do(http.MethodGet, "/api/admin/v1/auth/me", nil, session)
	var got struct{ Me admin.User }
	json.Unmarshal([]byte(me.body), &got)
	if me.status != http.StatusOK || got.Me.DiscordID != ownerDiscordID || got.Me.Name != "表示名1001" || got.Me.Role != admin.RoleOwner {
		t.Errorf("me: status = %d, body = %s; want the owner with the Discord display name", me.status, me.body)
	}
	if got.Me.AvatarURL != "https://cdn.discordapp.com/avatars/1001/abc.png" {
		t.Errorf("avatar = %q", got.Me.AvatarURL)
	}
}

func TestStrangerCanPassDiscordButGetsNoSession(t *testing.T) {
	e := newAdminEnv(t)
	res := e.discordLogin(strangerDiscordID)

	if got := res.header.Get("Location"); got != "/admin/authentication?status=pending" {
		t.Errorf("Location = %q, want the login page saying approval is pending", got)
	}
	if c := res.cookie("saika_admin_session"); c != nil && c.Value != "" {
		t.Errorf("stranger got a session cookie: %+v", c)
	}

	// 承認されるまでは、何度ログインし直しても入れない
	if c := e.discordLogin(strangerDiscordID).cookie("saika_admin_session"); c != nil && c.Value != "" {
		t.Errorf("stranger got a session on the second try: %+v", c)
	}
	users, _ := e.store.List(context.Background())
	if len(users) != 1 || users[0].Status != admin.StatusPending {
		t.Errorf("users = %+v, want the stranger recorded once as pending", users)
	}
}

func TestCallbackRejectsAForgedOrMissingState(t *testing.T) {
	e := newAdminEnv(t)
	start := e.do(http.MethodGet, "/api/admin/v1/auth/discord", nil)
	stateCookie := start.cookie("saika_admin_oauth_state")

	tests := map[string]struct {
		path   string
		cookie *http.Cookie
	}{
		"state differs from the cookie": {"/api/admin/v1/auth/discord/callback?code=" + ownerDiscordID + "&state=forged", stateCookie},
		"no state cookie":               {"/api/admin/v1/auth/discord/callback?code=" + ownerDiscordID + "&state=" + stateCookie.Value, nil},
		"no state at all":               {"/api/admin/v1/auth/discord/callback?code=" + ownerDiscordID, nil},
		"no code":                       {"/api/admin/v1/auth/discord/callback?state=" + stateCookie.Value, stateCookie},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			res := e.do(http.MethodGet, tt.path, nil, tt.cookie)
			if got := res.header.Get("Location"); got != "/admin/authentication?status=failed" {
				t.Errorf("Location = %q, want the login page with status=failed", got)
			}
			if c := res.cookie("saika_admin_session"); c != nil && c.Value != "" {
				t.Errorf("got a session cookie: %+v", c)
			}
		})
	}
	if users, _ := e.store.List(context.Background()); len(users) != 0 {
		t.Errorf("rejected callbacks created users: %+v", users)
	}
}

func TestCallbackFailsWhenDiscordRejectsTheCode(t *testing.T) {
	e := newAdminEnv(t)
	e.cfg.Auth.Discord.ClientSecret = "wrong"
	res := e.discordLogin(ownerDiscordID)
	if got := res.header.Get("Location"); got != "/admin/authentication?status=failed" {
		t.Errorf("Location = %q, want the login page with status=failed", got)
	}
	if c := res.cookie("saika_admin_session"); c != nil && c.Value != "" {
		t.Errorf("got a session cookie: %+v", c)
	}
}

func TestAdminAPIRequiresLogin(t *testing.T) {
	e := newAdminEnv(t)
	forged := &http.Cookie{Name: "saika_admin_session", Value: "forged"}
	requests := []struct{ method, path string }{
		{http.MethodGet, "/api/admin/v1/auth/me"},
		{http.MethodGet, "/api/admin/v1/members"},
		{http.MethodPost, "/api/admin/v1/members"},
		{http.MethodPut, "/api/admin/v1/members/1"},
		{http.MethodDelete, "/api/admin/v1/members/1"},
		{http.MethodPost, "/api/admin/v1/members/1/image"},
		{http.MethodGet, "/api/admin/v1/admin-users"},
		{http.MethodPut, "/api/admin/v1/admin-users/1"},
		{http.MethodDelete, "/api/admin/v1/admin-users/1"},
	}
	for _, r := range requests {
		for name, cookie := range map[string]*http.Cookie{"no cookie": nil, "forged cookie": forged} {
			res := e.do(r.method, r.path, nil, cookie)
			if res.status != http.StatusUnauthorized || !strings.Contains(res.body, `"detail"`) {
				t.Errorf("%s %s with %s: status = %d, body = %s; want 401 with a detail message", r.method, r.path, name, res.status, res.body)
			}
		}
	}
}

func TestLogoutEndsTheSession(t *testing.T) {
	e := newAdminEnv(t)
	session := e.session(ownerDiscordID)

	if res := e.do(http.MethodPost, "/api/admin/v1/auth/logout", nil, session); res.status != http.StatusNoContent {
		t.Fatalf("logout: status = %d", res.status)
	}
	if res := e.do(http.MethodGet, "/api/admin/v1/auth/me", nil, session); res.status != http.StatusUnauthorized {
		t.Errorf("me after logout: status = %d, want 401 even if the old cookie is replayed", res.status)
	}
}

func TestDevLoginIsOffUnlessEnabled(t *testing.T) {
	e := newAdminEnv(t)
	res := e.do(http.MethodPost, "/api/admin/v1/auth/dev-login", nil)
	if res.status != http.StatusUnauthorized {
		t.Errorf("dev-login without DevLogin: status = %d, want 401 like any other admin path", res.status)
	}
	if c := res.cookie("saika_admin_session"); c != nil && c.Value != "" {
		t.Errorf("dev-login without DevLogin handed out a session: %+v", c)
	}
	if res := e.do(http.MethodGet, "/api/admin/v1/auth/config", nil); !strings.Contains(res.body, `"dev_login":false`) || !strings.Contains(res.body, `"discord":true`) {
		t.Errorf("config = %s, want discord on and dev_login off", res.body)
	}
}

func TestDevLoginEntersAsOwnerWhenEnabled(t *testing.T) {
	e := newAdminEnv(t)
	e.cfg.Auth.DevLogin = true
	e.cfg.Auth.Store = admin.NewStore(dbtest.Open(t), []string{admin.DevDiscordID})

	res := e.do(http.MethodPost, "/api/admin/v1/auth/dev-login", nil)
	session := res.cookie("saika_admin_session")
	if res.status != http.StatusOK || session == nil {
		t.Fatalf("dev-login: status = %d, body = %s", res.status, res.body)
	}
	if users := e.do(http.MethodGet, "/api/admin/v1/admin-users", nil, session); users.status != http.StatusOK {
		t.Errorf("admin-users after dev-login: status = %d, want 200 (owner)", users.status)
	}
}

func TestOnlyOwnersManageAdminUsers(t *testing.T) {
	e := newAdminEnv(t)
	owner := e.session(ownerDiscordID)
	editor := e.editorSession(owner, strangerDiscordID)

	for _, r := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/v1/admin-users"},
		{http.MethodGet, "/api/admin/v1/admin-users/1"},
		{http.MethodPut, "/api/admin/v1/admin-users/1"},
		{http.MethodDelete, "/api/admin/v1/admin-users/1"},
	} {
		if res := e.do(r.method, r.path, map[string]string{"role": "owner", "status": "active"}, editor); res.status != http.StatusForbidden {
			t.Errorf("%s %s as editor: status = %d, want 403", r.method, r.path, res.status)
		}
	}
	// editor でもメンバーの編集はできる
	if res := e.do(http.MethodGet, "/api/admin/v1/members", nil, editor); res.status != http.StatusOK {
		t.Errorf("members as editor: status = %d, want 200", res.status)
	}

	me := e.do(http.MethodPut, "/api/admin/v1/admin-users/1", map[string]string{"role": "editor", "status": "active"}, owner)
	if me.status != http.StatusBadRequest {
		t.Errorf("owner demoting themselves: status = %d, body = %s; want 400", me.status, me.body)
	}
	if res := e.do(http.MethodDelete, "/api/admin/v1/admin-users/2", nil, owner); res.status != http.StatusNoContent {
		t.Errorf("owner deleting the editor: status = %d, want 204", res.status)
	}
	if res := e.do(http.MethodGet, "/api/admin/v1/members", nil, editor); res.status != http.StatusUnauthorized {
		t.Errorf("deleted editor's session: status = %d, want 401", res.status)
	}
}

func TestMemberEditingThroughTheAdminAPI(t *testing.T) {
	e := newAdminEnv(t)
	session := e.session(ownerDiscordID)

	created := e.do(http.MethodPost, "/api/admin/v1/members", map[string]any{
		"slug": "miki", "name": "紬華ミキ", "color": "#E72323",
		"details": []map[string]string{{"label": "誕生日", "value": "6月7日"}},
		"links":   []map[string]string{{"kind": "booth", "url": "https://miki-v.booth.pm/"}},
	}, session)
	var m member.Member
	json.Unmarshal([]byte(created.body), &m)
	if created.status != http.StatusCreated || m.ID == 0 || m.Details[0].Value != "6月7日" || m.Links[0].Kind != "booth" {
		t.Fatalf("create: status = %d, body = %s", created.status, created.body)
	}
	path := "/api/admin/v1/members/" + itoa(m.ID)

	dup := e.do(http.MethodPost, "/api/admin/v1/members", map[string]string{"slug": "miki", "name": "別人"}, session)
	if dup.status != http.StatusConflict {
		t.Errorf("duplicate slug: status = %d, body = %s; want 409", dup.status, dup.body)
	}
	bad := e.do(http.MethodPut, path, map[string]string{"slug": "miki", "name": "紬華ミキ", "color": "red"}, session)
	if bad.status != http.StatusBadRequest || !strings.Contains(bad.body, "カラー") {
		t.Errorf("bad color: status = %d, body = %s; want 400 naming the color", bad.status, bad.body)
	}

	updated := e.do(http.MethodPut, path, map[string]any{"slug": "miki", "name": "紬華ミキ", "profile": "リーダーです"}, session)
	if updated.status != http.StatusOK || !strings.Contains(updated.body, `"profile":"リーダーです"`) {
		t.Errorf("update: status = %d, body = %s", updated.status, updated.body)
	}
	public := e.do(http.MethodGet, "/api/members", nil)
	if !strings.Contains(public.body, `"profile":"リーダーです"`) {
		t.Errorf("public list = %s, want the edit visible on the public API", public.body)
	}

	if res := e.do(http.MethodDelete, path, nil, session); res.status != http.StatusNoContent {
		t.Errorf("delete: status = %d", res.status)
	}
	if res := e.do(http.MethodGet, path, nil, session); res.status != http.StatusNotFound {
		t.Errorf("get after delete: status = %d, want 404", res.status)
	}
}

func TestMemberImageUpload(t *testing.T) {
	e := newAdminEnv(t)
	session := e.session(ownerDiscordID)
	created := e.do(http.MethodPost, "/api/admin/v1/members", map[string]string{"slug": "miki", "name": "紬華ミキ"}, session)
	var m member.Member
	json.Unmarshal([]byte(created.body), &m)
	imagePath := "/api/admin/v1/members/" + itoa(m.ID) + "/image"
	png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("p"), 3000)...)

	notImage := e.do(http.MethodPost, imagePath, imageUpload(t, []byte("<script>alert(1)</script>")), session)
	if notImage.status != http.StatusBadRequest {
		t.Errorf("uploading HTML: status = %d, body = %s; want 400", notImage.status, notImage.body)
	}

	first := e.do(http.MethodPost, imagePath, imageUpload(t, png), session)
	json.Unmarshal([]byte(first.body), &m)
	if first.status != http.StatusOK || !strings.HasPrefix(m.ImageURL, "/uploads/members/miki-") {
		t.Fatalf("upload: status = %d, body = %s", first.status, first.body)
	}
	firstURL := m.ImageURL
	served := e.do(http.MethodGet, firstURL, nil)
	if served.status != http.StatusOK || served.body != string(png) || !strings.Contains(served.header.Get("Cache-Control"), "immutable") {
		t.Errorf("GET %s: status = %d, %d bytes, Cache-Control = %q; want the uploaded bytes, cached forever",
			firstURL, served.status, len(served.body), served.header.Get("Cache-Control"))
	}

	second := e.do(http.MethodPost, imagePath, imageUpload(t, png), session)
	json.Unmarshal([]byte(second.body), &m)
	if m.ImageURL == firstURL {
		t.Errorf("replacing the image kept the URL %q; it must change so caches drop the old art", firstURL)
	}
	if res := e.do(http.MethodGet, firstURL, nil); res.status != http.StatusNotFound {
		t.Errorf("old image after replacement: status = %d, want 404 (file deleted)", res.status)
	}

	e.do(http.MethodDelete, "/api/admin/v1/members/"+itoa(m.ID), nil, session)
	if res := e.do(http.MethodGet, m.ImageURL, nil); res.status != http.StatusNotFound {
		t.Errorf("image after deleting the member: status = %d, want 404", res.status)
	}
}

func TestAdminAppIsServedForAnyAdminPath(t *testing.T) {
	e := newAdminEnv(t)
	for _, path := range []string{"/admin/", "/admin/members", "/admin/members/3", "/admin/authentication?status=pending"} {
		res := e.do(http.MethodGet, path, nil)
		if res.status != http.StatusOK || !strings.Contains(res.body, "admin app") {
			t.Errorf("GET %s: status = %d, body = %q; want the admin app", path, res.status, res.body)
		}
	}
	if res := e.do(http.MethodGet, "/", nil); !strings.Contains(res.body, "home") {
		t.Errorf("GET /: body = %q, want the site, not the admin app", res.body)
	}
}
