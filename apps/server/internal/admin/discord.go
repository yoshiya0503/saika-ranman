package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Discord は Discord のログイン(OAuth2)の設定。
type Discord struct {
	ClientID     string
	ClientSecret string
	// RedirectURL はログイン後に Discord から戻ってくる URL。Discord 側のアプリにも同じものを登録する。
	RedirectURL string
	// BaseURL は Discord の URL。空なら本物の Discord。テストで差し替える。
	BaseURL string
}

func (d Discord) baseURL() string {
	if d.BaseURL != "" {
		return d.BaseURL
	}
	return "https://discord.com"
}

// AuthorizeURL は、ログインのために利用者を送る Discord のページの URL。
// 求める権限は identify(アカウントの ID、名前、アイコン)だけ。
func (d Discord) AuthorizeURL(state string) string {
	query := url.Values{
		"client_id":     {d.ClientID},
		"redirect_uri":  {d.RedirectURL},
		"response_type": {"code"},
		"scope":         {"identify"},
		"state":         {state},
	}
	return d.baseURL() + "/oauth2/authorize?" + query.Encode()
}

var discordClient = &http.Client{Timeout: 10 * time.Second}

// FetchProfile は、Discord から戻ってきたときの code を使って、ログインした人の情報を取る。
func (d Discord) FetchProfile(ctx context.Context, code string) (Profile, error) {
	form := url.Values{
		"client_id":     {d.ClientID},
		"client_secret": {d.ClientSecret},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {d.RedirectURL},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.baseURL()+"/api/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return Profile{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := doJSON(req, &token); err != nil {
		return Profile{}, fmt.Errorf("exchange discord code: %w", err)
	}

	req, err = http.NewRequestWithContext(ctx, http.MethodGet, d.baseURL()+"/api/users/@me", nil)
	if err != nil {
		return Profile{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	var me struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Avatar     string `json:"avatar"`
	}
	if err := doJSON(req, &me); err != nil {
		return Profile{}, fmt.Errorf("fetch discord user: %w", err)
	}
	if me.ID == "" {
		return Profile{}, fmt.Errorf("fetch discord user: response has no id")
	}

	profile := Profile{DiscordID: me.ID, Name: me.GlobalName}
	if profile.Name == "" {
		profile.Name = me.Username
	}
	if me.Avatar != "" {
		profile.AvatarURL = "https://cdn.discordapp.com/avatars/" + me.ID + "/" + me.Avatar + ".png"
	}
	return profile, nil
}

func doJSON(req *http.Request, out any) error {
	res, err := discordClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: status %d", req.Method, req.URL.Path, res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
