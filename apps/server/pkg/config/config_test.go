package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/config"
)

func TestDefaultsLoad(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.True(t, cfg.IsDevelopment())
	assert.False(t, cfg.DiscordEnabled(), "Discord ログインは client id と secret を入れるまで出さない")
	assert.False(t, cfg.AdminDevLogin, "開発用ログインは明示したときだけ")
}

func TestEnvironmentOverridesDefaults(t *testing.T) {
	t.Setenv("SESSION_TTL", "48h")
	t.Setenv("ADMIN_OWNER_DISCORD_IDS", " 111 ,222,, ")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "48h0m0s", cfg.SessionTTL.String())
	assert.Equal(t, []string{"111", "222"}, cfg.OwnerDiscordIDs())
}

func TestDevLoginIsRefusedOutsideDevelopment(t *testing.T) {
	t.Setenv("ADMIN_DEV_LOGIN", "true")
	_, err := config.Load()
	require.NoError(t, err, "開発環境では使える")

	t.Setenv("APP_ENV", "production")
	_, err = config.Load()
	assert.ErrorContains(t, err, "admin_dev_login", "本番で開発用ログインが開いたまま起動させない")
}

func TestDiscordNeedsARedirectURL(t *testing.T) {
	t.Setenv("DISCORD_CLIENT_ID", "id")
	t.Setenv("DISCORD_CLIENT_SECRET", "secret")
	_, err := config.Load()
	assert.ErrorContains(t, err, "discord_redirect_url")

	t.Setenv("DISCORD_REDIRECT_URL", "https://example.com/admin/v1/auth/discord/callback")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.True(t, cfg.DiscordEnabled())
}

func TestOutsideDevelopmentTheSiteIsLockedUntilItIsMadePublic(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	_, err := config.Load()
	assert.ErrorContains(t, err, "basic_auth", "鍵を掛け忘れたまま、本番で起動させない")

	t.Setenv("BASIC_AUTH_USER", "saika")
	_, err = config.Load()
	assert.ErrorContains(t, err, "set together", "名前だけでは鍵にならない")

	t.Setenv("BASIC_AUTH_PASSWORD", "secret")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.True(t, cfg.BasicAuthEnabled())

	t.Setenv("BASIC_AUTH_USER", "")
	t.Setenv("BASIC_AUTH_PASSWORD", "")
	t.Setenv("SITE_PUBLIC", "true")
	cfg, err = config.Load()
	require.NoError(t, err, "公開すると決めたら、鍵なしで動かせる")
	assert.False(t, cfg.BasicAuthEnabled())
}
