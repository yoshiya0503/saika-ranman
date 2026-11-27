package handlers_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/cmd/seed"
	"saika-ranman/server/pkg/app"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

func newTestApp(t *testing.T) (*fiber.App, *gorm.DB) {
	t.Helper()
	db := testutil.SetupDB(t)
	return app.New(testutil.Config(t), db), db
}

func get(t *testing.T, a *fiber.App, path string) (*http.Response, string) {
	t.Helper()
	res, err := a.Test(httptest.NewRequest(http.MethodGet, path, nil))
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res, string(body)
}

func TestListMembers(t *testing.T) {
	a, db := newTestApp(t)

	res, body := get(t, a, "/api/v1/members")
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.JSONEq(t, `[]`, body, "誰もいなければ null ではなく []")

	require.NoError(t, seed.Members(t.Context(), db))
	require.NoError(t, seed.Members(t.Context(), db), "2 回流しても増えない")
	_, body = get(t, a, "/api/v1/members")
	var members []models.Member
	require.NoError(t, json.Unmarshal([]byte(body), &members))
	require.Len(t, members, 5)
	assert.Equal(t, "miki", members[0].Slug, "一覧の並び順")
	assert.Equal(t, "明月之珠", members[0].Title)
	assert.Equal(t, "youtube", members[0].Links[0].Kind)
	assert.Contains(t, body, `"details":[]`)
	assert.Contains(t, body, `"images":[]`, "立ち絵が無ければ null ではなく []")
}

func TestSeedMembersKeepsEdits(t *testing.T) {
	a, db := newTestApp(t)
	require.NoError(t, seed.Members(t.Context(), db))
	_, err := gorm.G[models.Member](db).Where("slug = ?", "miki").Update(t.Context(), "profile", "編集済み")
	require.NoError(t, err)

	require.NoError(t, seed.Members(t.Context(), db))
	_, body := get(t, a, "/api/v1/members")
	assert.Contains(t, body, `"profile":"編集済み"`, "すでにいるメンバーは書き換えない")
}

func TestOshiThanks(t *testing.T) {
	a, db := newTestApp(t)

	t.Run("no team yet is an empty summary, not an error", func(t *testing.T) {
		res, body := get(t, a, "/api/v1/oshi/thanks")
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"season":0,"rounds":[],"top":[]}`, body)
	})

	require.NoError(t, seed.Demo(t.Context(), db))

	t.Run("latest season by default", func(t *testing.T) {
		res, body := get(t, a, "/api/v1/oshi/thanks")
		require.Equal(t, http.StatusOK, res.StatusCode)
		var summary services.OshiSummary
		require.NoError(t, json.Unmarshal([]byte(body), &summary))
		assert.Equal(t, 1, summary.Season)
		require.Len(t, summary.Rounds, 3)
		assert.Equal(t, 3, summary.Rounds[0].Round, "新しい節が先")
		assert.Len(t, summary.Top, 10, "上位は設定 oshi_top_count 人まで")
	})

	t.Run("a season with no rounds", func(t *testing.T) {
		_, body := get(t, a, "/api/v1/oshi/thanks?season=99")
		assert.JSONEq(t, `{"season":99,"rounds":[],"top":[]}`, body)
	})
}

func TestGetAbout(t *testing.T) {
	a, db := newTestApp(t)

	res, body := get(t, a, "/api/v1/about")
	require.Equal(t, http.StatusOK, res.StatusCode)
	var about struct {
		models.About
		OshiPhrase string `json:"oshi_phrase"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &about))
	assert.Empty(t, about.OshiPhrase, "チームがまだ無い間は、合言葉は空")

	require.NoError(t, db.Create(&models.Team{Slug: "rival", Name: "ほかのチーム", Phrase: "ほか推し"}).Error)
	require.NoError(t, db.Create(&models.Team{Slug: "saika-ranman", Name: "彩華爛漫", Phrase: "彩華推し", IsOwn: true}).Error)
	_, body = get(t, a, "/api/v1/about")
	assert.Contains(t, body, `"oshi_phrase":"彩華推し"`, "合言葉はサイトのチームのもの")
}

func TestUnknownAPIPathIsJSONNotTheSitePage(t *testing.T) {
	a, _ := newTestApp(t)
	for _, path := range []string{"/api/v1/nope", "/api/nope"} {
		res, body := get(t, a, path)
		assert.Equal(t, http.StatusNotFound, res.StatusCode, path)
		assert.JSONEq(t, `{"error":"Not Found"}`, body, path)
	}
}
