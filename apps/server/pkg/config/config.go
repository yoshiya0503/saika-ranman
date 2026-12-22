// Package config は設定の置き場所。環境ごとに違う値も、挙動を調整する値もここにまとめる。
// 優先順位は 環境変数 > 設定ファイル (config.yaml、任意) > 既定値 (setDefaults)。
// キーは snake_case で、環境変数は同名の大文字 (例: SESSION_TTL=48h)。
package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/samber/lo"
	"github.com/spf13/viper"
)

type Config struct {
	Port        string `mapstructure:"port"`
	DatabaseURL string `mapstructure:"database_url"`
	Env         string `mapstructure:"env"`

	// サイト (apps/web) と管理画面 (apps/admin) のビルド結果の場所。このサーバーが配信する
	// サイトの、内容が変わらないファイル (apps/web の dist/client)
	StaticDir string `mapstructure:"static_dir"`
	// サイトのページを作るプロセス (apps/web の Astro) の場所。入れると、ページの URL をそこへ渡す。
	// 手元で Astro の開発サーバーを直接開くなら、入れなくてよい
	SiteURL string `mapstructure:"site_url"`
	// サイトのプロセスが応えないとき、立ち上がるのを待つ長さ (マシンが起きた直後は、サイトのほうが数秒遅れて立ち上がる)
	SiteStartTimeout time.Duration `mapstructure:"site_start_timeout"`
	// 入れると、このサーバーがサイトのプロセスを起動して見張る (止まったら、このサーバーも止まる)
	SiteCommand string `mapstructure:"site_command"`
	AdminDir    string `mapstructure:"admin_dir"`
	// 指定すると www. 付きのアクセスをこのホストへ転送する
	CanonicalHost string `mapstructure:"canonical_host"`

	// 公開前の確認用の鍵 (Basic 認証)。入れると、サイトも管理画面も画像も API も、この名前と合言葉が無いと開けない。
	// 開発環境の外では、site_public を true にするまで必須 (鍵を掛け忘れたまま公開されないようにする)
	BasicAuthUser     string `mapstructure:"basic_auth_user"`
	BasicAuthPassword string `mapstructure:"basic_auth_password"`
	// サイトを誰でも見られるようにしてよいか。true にして初めて、鍵なしで動かせる
	SitePublic bool `mapstructure:"site_public"`

	PageSizeDefault int `mapstructure:"page_size_default"`
	PageSizeMax     int `mapstructure:"page_size_max"`

	UploadDir      string `mapstructure:"upload_dir"`
	UploadBaseURL  string `mapstructure:"upload_base_url"`
	UploadMaxBytes int64  `mapstructure:"upload_max_bytes"`
	// アップロードされた画像は、長辺を image_max_edge に縮めた WebP (品質 image_quality) にして保存する。
	// image_max_pixels を超える画像は、展開する前に断る (メモリを守る)
	ImageMaxEdge   int `mapstructure:"image_max_edge"`
	ImageMaxPixels int `mapstructure:"image_max_pixels"`
	ImageQuality   int `mapstructure:"image_quality"`

	// 管理画面の Discord ログイン。client_id と client_secret が無ければ Discord ログインは出さない
	DiscordClientID     string `mapstructure:"discord_client_id"`
	DiscordClientSecret string `mapstructure:"discord_client_secret"`
	// ログインのあと Discord から戻ってくる URL。Discord 側のアプリにも同じものを登録する
	DiscordRedirectURL string `mapstructure:"discord_redirect_url"`
	DiscordBaseURL     string `mapstructure:"discord_base_url"`
	// 承認なしでオーナーとして入れる Discord のユーザー ID (カンマ区切り)
	AdminOwnerDiscordIDs string `mapstructure:"admin_owner_discord_ids"`
	// 管理画面の URL。ログインのあとここへ戻す
	AdminURL string `mapstructure:"admin_url"`
	// 手元の開発用。Discord なしでオーナーとして入れるログインを出す。開発環境の外では起動を止める
	AdminDevLogin bool `mapstructure:"admin_dev_login"`
	// 管理画面にログインしたままでいられる期間
	SessionTTL time.Duration `mapstructure:"session_ttl"`

	// 推しコメ Thanks の「たくさん応援してくださった皆さま」に載せる人数
	OshiTopCount int `mapstructure:"oshi_top_count"`

	// 配信ポータル。メンバーのリンクの YouTube から、配信と動画を定期的に取る。キーが無ければ取らない
	YouTubeAPIKey  string `mapstructure:"youtube_api_key"`
	YouTubeBaseURL string `mapstructure:"youtube_base_url"`
	// 取りにいく間隔。0 で定期的には取らない (管理画面の「今すぐ更新」だけ)
	StreamsSyncInterval time.Duration `mapstructure:"streams_sync_interval"`
	// メンバー 1 人につき、新しいほうから何本を持つか (YouTube が 1 回で返せるのは 50 本まで)
	StreamsPerMember int `mapstructure:"streams_per_member"`

	// リーグの公式サイトの「日程・結果」のページ。リーグ戦の予定の配信の URL とゲストを、ここから定期的に写す。空なら写さない
	LeagueScheduleURL string `mapstructure:"league_schedule_url"`
	// 取りにいく間隔。0 で写さない
	LeagueSyncInterval time.Duration `mapstructure:"league_sync_interval"`
}

// viper の Unmarshal は既定値などで登録済みのキーにしか AutomaticEnv の環境変数を反映しないので、
// Config に足したフィールドは必ずここにも足す。
func setDefaults(v *viper.Viper) {
	v.SetDefault("port", "8080")
	v.SetDefault("database_url", "postgres://postgres:postgres@localhost:5439/saika_development?sslmode=disable")
	v.SetDefault("env", "development")

	v.SetDefault("static_dir", "../web/dist/client")
	v.SetDefault("site_url", "")
	v.SetDefault("site_start_timeout", 15*time.Second)
	v.SetDefault("site_command", "")
	v.SetDefault("admin_dir", "../admin/dist")
	v.SetDefault("canonical_host", "")

	v.SetDefault("basic_auth_user", "")
	v.SetDefault("basic_auth_password", "")
	v.SetDefault("site_public", false)

	v.SetDefault("page_size_default", 100)
	v.SetDefault("page_size_max", 500)

	v.SetDefault("upload_dir", "./uploads")
	v.SetDefault("upload_base_url", "/uploads")
	v.SetDefault("upload_max_bytes", 20*1024*1024)
	v.SetDefault("image_max_edge", 2000)
	v.SetDefault("image_max_pixels", 64_000_000)
	v.SetDefault("image_quality", 85)

	v.SetDefault("discord_client_id", "")
	v.SetDefault("discord_client_secret", "")
	v.SetDefault("discord_redirect_url", "")
	v.SetDefault("discord_base_url", "https://discord.com")
	v.SetDefault("admin_owner_discord_ids", "")
	v.SetDefault("admin_url", "/admin/")
	v.SetDefault("admin_dev_login", false)
	v.SetDefault("session_ttl", 30*24*time.Hour)

	v.SetDefault("oshi_top_count", 10)

	v.SetDefault("youtube_api_key", "")
	v.SetDefault("youtube_base_url", "https://www.googleapis.com/youtube/v3")
	v.SetDefault("streams_sync_interval", 5*time.Minute)
	v.SetDefault("streams_per_member", 25)

	v.SetDefault("league_schedule_url", "https://ytama-league.com/schedule")
	v.SetDefault("league_sync_interval", 30*time.Minute)
}

func Load() (*Config, error) {
	v := viper.New()
	setDefaults(v)

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	_ = v.BindEnv("env", "APP_ENV", "ENV")

	if file := v.GetString("config_file"); file != "" {
		v.SetConfigFile(file)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
	}
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("config: failed to read config file: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: failed to unmarshal: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

func (c *Config) validate() error {
	if c.PageSizeDefault <= 0 || c.PageSizeMax < c.PageSizeDefault {
		return errors.New("config: page_size_default must be positive and <= page_size_max")
	}
	if c.UploadDir == "" || c.UploadBaseURL == "" || c.UploadMaxBytes <= 0 {
		return errors.New("config: upload_dir, upload_base_url and a positive upload_max_bytes are required")
	}
	if c.ImageMaxEdge <= 0 || c.ImageMaxPixels <= 0 || c.ImageQuality <= 0 || c.ImageQuality > 100 {
		return errors.New("config: image_max_edge and image_max_pixels must be positive, image_quality must be 1-100")
	}
	if c.SessionTTL <= 0 || c.OshiTopCount <= 0 {
		return errors.New("config: session_ttl and oshi_top_count must be positive")
	}
	if c.StreamsSyncInterval < 0 || c.StreamsPerMember <= 0 || c.StreamsPerMember > 50 {
		return errors.New("config: streams_sync_interval must not be negative and streams_per_member must be 1-50")
	}
	if c.LeagueSyncInterval < 0 {
		return errors.New("config: league_sync_interval must not be negative")
	}
	if (c.BasicAuthUser == "") != (c.BasicAuthPassword == "") {
		return errors.New("config: basic_auth_user and basic_auth_password must be set together")
	}
	if c.AdminDevLogin && !c.IsDevelopment() {
		return errors.New("config: admin_dev_login is only for env=development")
	}
	if !c.IsDevelopment() && !c.SitePublic && !c.BasicAuthEnabled() {
		return errors.New("config: basic_auth_user and basic_auth_password are required outside development until site_public is true")
	}
	if c.DiscordEnabled() && c.DiscordRedirectURL == "" {
		return errors.New("config: discord_redirect_url is required when discord_client_id and discord_client_secret are set")
	}
	return nil
}

func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

func (c *Config) BasicAuthEnabled() bool {
	return c.BasicAuthUser != "" && c.BasicAuthPassword != ""
}

func (c *Config) DiscordEnabled() bool {
	return c.DiscordClientID != "" && c.DiscordClientSecret != ""
}

func (c *Config) YouTubeEnabled() bool {
	return c.YouTubeAPIKey != ""
}

func (c *Config) LeagueSyncEnabled() bool {
	return c.LeagueScheduleURL != "" && c.LeagueSyncInterval > 0
}

func (c *Config) OwnerDiscordIDs() []string {
	return lo.Compact(lo.Map(strings.Split(c.AdminOwnerDiscordIDs, ","), func(id string, _ int) string { return strings.TrimSpace(id) }))
}
