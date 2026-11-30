package handlers_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

func TestTeamHandlers(t *testing.T) {
	a, _, owner := newTestApp(t)

	t.Run("create", func(t *testing.T) {
		res := do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"saika-ranman","name":" 彩華爛漫 ","phrase":"彩華推し","is_own":true}`, owner)
		require.Equal(t, http.StatusCreated, res.StatusCode)
		team := decode[models.Team](t, res)
		assert.Equal(t, "彩華爛漫", team.Name)
		assert.True(t, team.IsOwn)
		require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"rival","name":"ライバル","phrase":"ライバル推し"}`, owner).StatusCode)
	})

	t.Run("validation", func(t *testing.T) {
		for name, body := range map[string]string{
			"no phrase": `{"slug":"x","name":"x","phrase":" "}`,
			"bad slug":  `{"slug":"X Y","name":"x","phrase":"x推し"}`,
			"no name":   `{"slug":"x","phrase":"x推し"}`,
		} {
			assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, "/admin/v1/teams", body, owner).StatusCode, name)
		}
		assert.Equal(t, http.StatusConflict, do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"rival","name":"別","phrase":"別推し"}`, owner).StatusCode, "slug は重複できない")
	})

	t.Run("only one team can be own", func(t *testing.T) {
		res := do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"third","name":"三つ目","phrase":"三推し","is_own":true}`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		res = do(t, a, http.MethodPut, "/admin/v1/teams/2", `{"slug":"rival","name":"ライバル","phrase":"ライバル推し","is_own":true}`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		res = do(t, a, http.MethodPut, "/admin/v1/teams/1", `{"slug":"saika-ranman","name":"彩華爛漫","phrase":"彩華推し！","is_own":true}`, owner)
		assert.Equal(t, http.StatusOK, res.StatusCode, "自分自身が own のままの更新は通る")
	})

	t.Run("update writes false and list", func(t *testing.T) {
		res := do(t, a, http.MethodPut, "/admin/v1/teams/1", `{"slug":"saika-ranman","name":"彩華爛漫","phrase":"彩華推し"}`, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.False(t, decode[models.Team](t, res).IsOwn, "送らなかった is_own は false になる (PUT は全項目を送る)")

		list := do(t, a, http.MethodGet, "/admin/v1/teams", nil, owner)
		assert.Equal(t, "2", list.Header.Get("X-Total-Count"))
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodGet, "/admin/v1/teams/999", nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodPut, "/admin/v1/teams/999", `{"slug":"n","name":"n","phrase":"n"}`, owner).StatusCode)
	})

	t.Run("delete", func(t *testing.T) {
		assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/teams/2", nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, "/admin/v1/teams/2", nil, owner).StatusCode)
	})
}

func TestRoundHandlers(t *testing.T) {
	a, _, owner := newTestApp(t)

	res := do(t, a, http.MethodPost, "/admin/v1/rounds", `{"season":1,"number":1,"stream_url":"https://www.youtube.com/watch?v=abc"}`, owner)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/rounds", `{"season":1,"number":2}`, owner).StatusCode, "配信の URL は後から入れられる")

	for name, body := range map[string]string{
		"season zero":  `{"season":0,"number":1}`,
		"no number":    `{"season":1}`,
		"bad url":      `{"season":1,"number":3,"stream_url":"javascript:alert(1)"}`,
		"not a number": `{"season":"一","number":1}`,
	} {
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, "/admin/v1/rounds", body, owner).StatusCode, name)
	}
	assert.Equal(t, http.StatusConflict, do(t, a, http.MethodPost, "/admin/v1/rounds", `{"season":1,"number":2}`, owner).StatusCode, "同じシーズンの同じ節は 1 つだけ")

	list := decode[[]models.Round](t, do(t, a, http.MethodGet, "/admin/v1/rounds", nil, owner))
	require.Len(t, list, 2)
	assert.Equal(t, 2, list[0].Number, "新しい節が先")

	res = do(t, a, http.MethodPut, "/admin/v1/rounds/1", `{"season":1,"number":1}`, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Empty(t, decode[models.Round](t, res).StreamURL, "送らなかった URL は空になる")
	assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/rounds/2", nil, owner).StatusCode)
}

func TestImportSupporterNames(t *testing.T) {
	a, _, owner := newTestApp(t)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/rounds", `{"season":7,"number":1}`, owner).StatusCode)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/rounds", `{"season":7,"number":2}`, owner).StatusCode)
	const first = "/admin/v1/rounds/1/supporters/import"

	res := do(t, a, http.MethodPost, first, `{"names":"@alice"}`, owner)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode, "サイトのチームが未登録")
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"saika-ranman","name":"彩華爛漫","phrase":"彩華推し","is_own":true}`, owner).StatusCode)

	// 頭の @ は外す。空の行と、同じ人 (大文字と小文字、前後の空白の違い) は 1 人に数える
	res = do(t, a, http.MethodPost, first, `{"names":"@かずま0904\n\n @Alice \n@alice\n@ボブ\n"}`, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, services.ImportResult{Total: 3, Matched: 3, Recorded: 3}, decode[services.ImportResult](t, res))

	// 足りなかった人を足すと、いなかった人だけが増える。並びは入れた順
	res = do(t, a, http.MethodPost, first, `{"names":"@キャロル\n@ALICE"}`, owner)
	assert.Equal(t, services.ImportResult{Total: 2, Matched: 2, Recorded: 1}, decode[services.ImportResult](t, res))
	comments := decode[[]models.OshiComment](t, do(t, a, http.MethodGet, "/admin/v1/oshi-comments?round_id=1", nil, owner))
	require.Len(t, comments, 4)
	assert.Equal(t, []string{"かずま0904", "Alice", "ボブ", "キャロル"}, []string{comments[0].AuthorName, comments[1].AuthorName, comments[2].AuthorName, comments[3].AuthorName})

	// 節が違えば、同じ人をもう一度数える
	res = do(t, a, http.MethodPost, "/admin/v1/rounds/2/supporters/import", `{"names":"@alice"}`, owner)
	assert.Equal(t, services.ImportResult{Total: 1, Matched: 1, Recorded: 1}, decode[services.ImportResult](t, res))
	summary := decode[services.OshiSummary](t, do(t, a, http.MethodGet, "/api/v1/oshi/thanks", nil))
	require.NotEmpty(t, summary.Top)
	assert.Equal(t, services.Supporter{Name: "alice", Count: 2}, summary.Top[0])

	assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, first, `{"names":" \n "}`, owner).StatusCode, "名前が無い")
	assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodPost, "/admin/v1/rounds/999/supporters/import", `{"names":"@alice"}`, owner).StatusCode)
}

func TestImportOshiCommentsFromCSV(t *testing.T) {
	a, _, owner := newTestApp(t)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"saika-ranman","name":"彩華爛漫","phrase":"彩華推し","is_own":true}`, owner).StatusCode)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/teams", `{"slug":"rival","name":"ライバル","phrase":"ライバル推し"}`, owner).StatusCode)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/rounds", `{"season":1,"number":1}`, owner).StatusCode)
	const importPath = "/admin/v1/rounds/1/comments/import"
	const csv = "author_channel_id,author_name,text,commented_at\n" +
		"UC-a,アリス,こんばんは,2027-01-10 20:00:00\n" +
		"UC-a,アリス,彩華推し！,2027-01-10 20:01:00\n" +
		"UC-b,ボブ,ライバル推し,2027-01-10 20:02:00\n" +
		"UC-b,ボブ,やっぱり彩華推し,2027-01-10 20:03:00\n" +
		"UC-c,キャロル,彩華推し,2027-01-10 20:04:00\n"

	t.Run("import counts the first oshi comment per person", func(t *testing.T) {
		res := do(t, a, http.MethodPost, importPath, fileUpload(t, "chat.csv", []byte(csv)), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, services.ImportResult{Total: 5, Matched: 4, Recorded: 3}, decode[services.ImportResult](t, res))

		list := do(t, a, http.MethodGet, "/admin/v1/oshi-comments?round_id=1", nil, owner)
		assert.Equal(t, "3", list.Header.Get("X-Total-Count"))
		comments := decode[[]models.OshiComment](t, list)
		require.Len(t, comments, 3)
		assert.Equal(t, "アリス", comments[0].AuthorName, "早い順")
		assert.Equal(t, "ライバル", comments[1].Team.Name, "ボブは最初に書いたライバルへの 1 件だけ")
		assert.Equal(t, 1, comments[0].Round.Number)

		own := decode[[]models.OshiComment](t, do(t, a, http.MethodGet, "/admin/v1/oshi-comments?team_id=1", nil, owner))
		assert.Len(t, own, 2)
	})

	t.Run("importing the same file again changes nothing", func(t *testing.T) {
		res := do(t, a, http.MethodPost, importPath, fileUpload(t, "chat.csv", []byte(csv)), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, services.ImportResult{Total: 5, Matched: 4, Recorded: 0}, decode[services.ImportResult](t, res))
		assert.Equal(t, "3", do(t, a, http.MethodGet, "/admin/v1/oshi-comments", nil, owner).Header.Get("X-Total-Count"))
	})

	t.Run("a broken file imports nothing and names the line", func(t *testing.T) {
		broken := csv + "UC-d,デイブ,彩華推し,きのう\n"
		res := do(t, a, http.MethodPost, importPath, fileUpload(t, "chat.csv", []byte(broken)), owner)
		require.Equal(t, http.StatusBadRequest, res.StatusCode)
		body, _ := io.ReadAll(res.Body)
		assert.Contains(t, string(body), "line 7")
		assert.Equal(t, "3", do(t, a, http.MethodGet, "/admin/v1/oshi-comments", nil, owner).Header.Get("X-Total-Count"))

		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, importPath, `{}`, owner).StatusCode, "file が無い")
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodPost, "/admin/v1/rounds/999/comments/import", fileUpload(t, "chat.csv", []byte(csv)), owner).StatusCode)
	})

	t.Run("public thanks page shows the own team's supporters", func(t *testing.T) {
		res := do(t, a, http.MethodGet, "/api/v1/oshi/thanks", nil)
		summary := decode[services.OshiSummary](t, res)
		require.Len(t, summary.Rounds, 1)
		assert.Equal(t, []string{"アリス", "キャロル"}, summary.Rounds[0].Names)
	})

	t.Run("teams and rounds with comments cannot be deleted", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodDelete, "/admin/v1/teams/1", nil, owner).StatusCode)
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodDelete, "/admin/v1/rounds/1", nil, owner).StatusCode)
		assert.Equal(t, "3", do(t, a, http.MethodGet, "/admin/v1/oshi-comments", nil, owner).Header.Get("X-Total-Count"), "消そうとして失敗しても、推しコメは残る")
	})

	t.Run("delete a comment", func(t *testing.T) {
		assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/oshi-comments/1", nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, "/admin/v1/oshi-comments/1", nil, owner).StatusCode)
		summary := decode[services.OshiSummary](t, do(t, a, http.MethodGet, "/api/v1/oshi/thanks", nil))
		assert.Equal(t, []string{"キャロル"}, summary.Rounds[0].Names)
	})
}
