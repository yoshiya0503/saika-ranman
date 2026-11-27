package handlers_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/models"
)

func TestAboutHandlers(t *testing.T) {
	a, _, owner := newTestApp(t)
	const path = "/admin/v1/about"

	assert.Equal(t, http.StatusUnauthorized, do(t, a, http.MethodGet, path, nil).StatusCode, "ログインが要る")

	res := do(t, a, http.MethodGet, path, nil, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	first := decode[models.About](t, res)
	assert.NotNil(t, first.OshiRewards, "null ではなく []")

	res = do(t, a, http.MethodPut, path, `{"id":99,"summary":" 短い紹介 ","description":"一段落目\n\n二段落目","league_name":"わいたまりーぐ","league_url":"https://ytama-league.com/","oshi_rewards":[{"label":" 3回 ","value":"壁紙"},{"label":"","value":" "}]}`, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	saved := decode[models.About](t, res)
	assert.Equal(t, first.ID, saved.ID, "行は 1 つのまま")
	assert.Equal(t, "短い紹介", saved.Summary)
	assert.Equal(t, "一段落目\n\n二段落目", saved.Description)
	assert.Empty(t, saved.OshiDescription, "送らなかった項目は空になる")
	assert.Equal(t, []models.OshiReward{{Label: "3回", Value: "壁紙"}}, saved.OshiRewards, "空の行は捨てる")

	public := decode[models.About](t, do(t, a, http.MethodGet, "/api/v1/about", nil))
	assert.Equal(t, "短い紹介", public.Summary, "サイト向けの API に出る")

	assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPut, path, `{"league_url":"javascript:alert(1)"}`, owner).StatusCode)
}
