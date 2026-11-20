package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DiscordProfile は Discord から受け取ったアカウントの情報。
type DiscordProfile struct {
	ID        string
	Name      string
	AvatarURL string
}

// Discord は管理画面のログインに使う Discord (OAuth2) との接続。
type Discord interface {
	// AuthorizeURL は、ログインのために利用者を送る Discord のページの URL。
	AuthorizeURL(state string) string
	// FetchProfile は、Discord から戻ってきたときの code を使って、ログインした人の情報を取る。
	FetchProfile(ctx context.Context, code string) (DiscordProfile, error)
}

// DiscordOAuth は本物の Discord に繋ぐ。
type DiscordOAuth struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	BaseURL      string

	client *http.Client
}

func NewDiscordOAuth(clientID, clientSecret, redirectURL, baseURL string) *DiscordOAuth {
	return &DiscordOAuth{
		ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL,
		BaseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// 求める権限は identify (アカウントの ID、名前、アイコン) だけ。
func (d *DiscordOAuth) AuthorizeURL(state string) string {
	query := url.Values{
		"client_id":     {d.ClientID},
		"redirect_uri":  {d.RedirectURL},
		"response_type": {"code"},
		"scope":         {"identify"},
		"state":         {state},
	}
	return d.BaseURL + "/oauth2/authorize?" + query.Encode()
}

func (d *DiscordOAuth) FetchProfile(ctx context.Context, code string) (DiscordProfile, error) {
	form := url.Values{
		"client_id":     {d.ClientID},
		"client_secret": {d.ClientSecret},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {d.RedirectURL},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.BaseURL+"/api/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return DiscordProfile{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := d.doJSON(req, &token); err != nil {
		return DiscordProfile{}, fmt.Errorf("discord: failed to exchange code: %w", err)
	}

	req, err = http.NewRequestWithContext(ctx, http.MethodGet, d.BaseURL+"/api/users/@me", nil)
	if err != nil {
		return DiscordProfile{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	var me struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Avatar     string `json:"avatar"`
	}
	if err := d.doJSON(req, &me); err != nil {
		return DiscordProfile{}, fmt.Errorf("discord: failed to fetch user: %w", err)
	}
	if me.ID == "" {
		return DiscordProfile{}, fmt.Errorf("discord: user has no id")
	}

	profile := DiscordProfile{ID: me.ID, Name: me.GlobalName}
	if profile.Name == "" {
		profile.Name = me.Username
	}
	if me.Avatar != "" {
		profile.AvatarURL = "https://cdn.discordapp.com/avatars/" + me.ID + "/" + me.Avatar + ".png"
	}
	return profile, nil
}

func (d *DiscordOAuth) doJSON(req *http.Request, out any) error {
	res, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: status %d", req.Method, req.URL.Path, res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
