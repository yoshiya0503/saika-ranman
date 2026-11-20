package handlers_test

import (
	"bytes"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/models"
)

var png = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("p"), 3000)...)

func TestMemberHandlers(t *testing.T) {
	a, _, owner := newTestApp(t)

	t.Run("create", func(t *testing.T) {
		res := do(t, a, http.MethodPost, "/admin/v1/members", `{
			"slug":"miki","name":" 紬華ミキ ","color":"#E72323","sort_order":2,
			"details":[{"label":"誕生日","value":"6月7日"},{"label":"","value":""}],
			"links":[{"kind":"booth","url":"https://miki-v.booth.pm/"}]}`, owner)
		require.Equal(t, http.StatusCreated, res.StatusCode)
		created := decode[models.Member](t, res)
		assert.EqualValues(t, 1, created.ID)
		assert.Equal(t, "紬華ミキ", created.Name, "前後の空白は落とす")
		assert.Equal(t, []models.MemberDetail{{Label: "誕生日", Value: "6月7日"}}, created.Details, "空の行は捨てる")
		assert.Equal(t, "booth", created.Links[0].Kind)
		assert.Nil(t, created.Image, "立ち絵は画像の API でだけ入る")

		res = do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"yura","name":"珠恋狗ゆら","sort_order":1}`, owner)
		require.Equal(t, http.StatusCreated, res.StatusCode)
		body, _ := io.ReadAll(res.Body)
		assert.Contains(t, string(body), `"details":[]`, "詳細とリンクが無ければ null ではなく []")
		assert.Contains(t, string(body), `"links":[]`)
	})

	t.Run("create validation", func(t *testing.T) {
		res := do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"Bad Slug","name":"","color":"red"}`, owner)
		require.Equal(t, http.StatusBadRequest, res.StatusCode)
		got := decode[struct {
			Error  string            `json:"error"`
			Fields map[string]string `json:"fields"`
		}](t, res)
		assert.Equal(t, "validation failed", got.Error)
		assert.Equal(t, map[string]string{"slug": "slug", "name": "required", "color": "color"}, got.Fields)

		res = do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"x","name":"x","links":[{"kind":"other","url":"javascript:alert(1)"}]}`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode, "http(s) でないリンクは受け付けない")
		res = do(t, a, http.MethodPost, "/admin/v1/members", `{broken`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})

	t.Run("slug must be unique", func(t *testing.T) {
		res := do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"miki","name":"別人"}`, owner)
		assert.Equal(t, http.StatusConflict, res.StatusCode)
		res = do(t, a, http.MethodPut, "/admin/v1/members/2", `{"slug":"miki","name":"珠恋狗ゆら"}`, owner)
		assert.Equal(t, http.StatusConflict, res.StatusCode)
	})

	t.Run("list ordered", func(t *testing.T) {
		res := do(t, a, http.MethodGet, "/admin/v1/members", nil, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "2", res.Header.Get("X-Total-Count"))
		list := decode[[]models.Member](t, res)
		require.Len(t, list, 2)
		assert.Equal(t, "yura", list[0].Slug, "sort_order 順")

		res = do(t, a, http.MethodGet, "/admin/v1/members?limit=1&offset=1", nil, owner)
		assert.Equal(t, "2", res.Header.Get("X-Total-Count"))
		page := decode[[]models.Member](t, res)
		require.Len(t, page, 1)
		assert.Equal(t, "miki", page[0].Slug)
	})

	t.Run("get", func(t *testing.T) {
		assert.Equal(t, http.StatusOK, do(t, a, http.MethodGet, "/admin/v1/members/1", nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodGet, "/admin/v1/members/999", nil, owner).StatusCode)
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodGet, "/admin/v1/members/abc", nil, owner).StatusCode)
	})

	t.Run("update replaces every writable column", func(t *testing.T) {
		res := do(t, a, http.MethodPut, "/admin/v1/members/1", `{"slug":"miki","name":"紬華ミキ","profile":"リーダーです"}`, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		updated := decode[models.Member](t, res)
		assert.Equal(t, "リーダーです", updated.Profile)
		assert.Empty(t, updated.Color, "送らなかった項目は空になる (PUT は全項目を送る)")
		assert.Empty(t, updated.Details)
		assert.Empty(t, updated.Links)
		assert.Zero(t, updated.SortOrder)

		res = do(t, a, http.MethodPut, "/admin/v1/members/999", `{"slug":"nobody","name":"x"}`, owner)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
		res = do(t, a, http.MethodPut, "/admin/v1/members/1", `{"slug":"miki","name":""}`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})

	t.Run("public api shows the edit", func(t *testing.T) {
		res := do(t, a, http.MethodGet, "/api/v1/members", nil)
		require.Equal(t, http.StatusOK, res.StatusCode)
		body, _ := io.ReadAll(res.Body)
		assert.Contains(t, string(body), `"profile":"リーダーです"`)
	})

	t.Run("delete", func(t *testing.T) {
		assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/members/2", nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, "/admin/v1/members/2", nil, owner).StatusCode)
	})
}

func TestMemberServerManagedColumnsCannotBeWritten(t *testing.T) {
	a, _, owner := newTestApp(t)
	body := `{"id":77,"created_at":"2000-01-01T00:00:00Z","image":"https://evil.example/x.png","slug":"miki","name":"紬華ミキ"}`

	res := do(t, a, http.MethodPost, "/admin/v1/members", body, owner)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	created := decode[models.Member](t, res)
	assert.EqualValues(t, 1, created.ID, "id はサーバーが決める")
	assert.Greater(t, created.CreatedAt.Year(), 2000)
	assert.Nil(t, created.Image, "外部の URL を立ち絵に差し込めない")

	require.Equal(t, http.StatusOK, do(t, a, http.MethodPost, "/admin/v1/members/1/image", imageUpload(t, png), owner).StatusCode)
	res = do(t, a, http.MethodPut, "/admin/v1/members/1", body, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	updated := decode[models.Member](t, res)
	assert.EqualValues(t, 1, updated.ID)
	assert.Equal(t, created.CreatedAt.Unix(), updated.CreatedAt.Unix())
	require.NotNil(t, updated.Image)
	assert.True(t, strings.HasPrefix(*updated.Image, "/uploads/"), "更新しても立ち絵はそのまま: %s", *updated.Image)
}

func TestMemberImage(t *testing.T) {
	var uploadDir string
	a, _, owner := newTestApp(t, func(cfg *config.Config) {
		cfg.UploadMaxBytes = 4000
		uploadDir = cfg.UploadDir
	})
	// 配信は少しのあいだファイルを覚えているので、消えたかどうかは保存先のファイルで確かめる
	file := func(url string) string { return filepath.Join(uploadDir, strings.TrimPrefix(url, "/uploads/")) }
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"miki","name":"紬華ミキ"}`, owner).StatusCode)
	const path = "/admin/v1/members/1/image"

	t.Run("rejects what is not an image", func(t *testing.T) {
		res := do(t, a, http.MethodPost, path, imageUpload(t, []byte("<script>alert(1)</script>")), owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		res = do(t, a, http.MethodPost, path, `{}`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode, "file が無い")
		res = do(t, a, http.MethodPost, path, imageUpload(t, append(png, bytes.Repeat([]byte("x"), 2000)...)), owner)
		assert.Equal(t, http.StatusRequestEntityTooLarge, res.StatusCode)
		res = do(t, a, http.MethodPost, "/admin/v1/members/999/image", imageUpload(t, png), owner)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
	})

	var first string
	t.Run("upload serves the image", func(t *testing.T) {
		res := do(t, a, http.MethodPost, path, imageUpload(t, png), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		member := decode[models.Member](t, res)
		require.NotNil(t, member.Image)
		first = *member.Image
		assert.True(t, strings.HasPrefix(first, "/uploads/") && strings.HasSuffix(first, ".png"), first)

		served := do(t, a, http.MethodGet, first, nil)
		require.Equal(t, http.StatusOK, served.StatusCode)
		body, _ := io.ReadAll(served.Body)
		assert.Equal(t, png, body)
		assert.Contains(t, served.Header.Get("Cache-Control"), "immutable")
	})

	var second string
	t.Run("replacing changes the url and removes the old file", func(t *testing.T) {
		res := do(t, a, http.MethodPost, path, imageUpload(t, png), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		second = *decode[models.Member](t, res).Image
		assert.NotEqual(t, first, second, "URL が変わるので、キャッシュに残った古い絵が出ない")
		assert.FileExists(t, file(second))
		assert.NoFileExists(t, file(first))
	})

	t.Run("delete image", func(t *testing.T) {
		res := do(t, a, http.MethodDelete, path, nil, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Nil(t, decode[models.Member](t, res).Image)
		assert.NoFileExists(t, file(second))
	})

	t.Run("deleting the member removes the image", func(t *testing.T) {
		res := do(t, a, http.MethodPost, path, imageUpload(t, png), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		image := *decode[models.Member](t, res).Image
		require.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/members/1", nil, owner).StatusCode)
		assert.NoFileExists(t, file(image))
	})
}
