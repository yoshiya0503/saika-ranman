package handlers_test

import (
	"bytes"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/testutil"
)

// png は本物の小さな PNG。アップロードは画像として読めるものしか通らない。
var png = testutil.PNG(16, 24)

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
		assert.Empty(t, created.Images, "立ち絵は画像の API でだけ入る")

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
	body := `{"id":77,"created_at":"2000-01-01T00:00:00Z","images":[{"image":"https://evil.example/x.png","sort_order":1}],"slug":"miki","name":"紬華ミキ"}`

	res := do(t, a, http.MethodPost, "/admin/v1/members", body, owner)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	created := decode[models.Member](t, res)
	assert.EqualValues(t, 1, created.ID, "id はサーバーが決める")
	assert.Greater(t, created.CreatedAt.Year(), 2000)
	assert.Empty(t, created.Images, "外部の URL を立ち絵に差し込めない")

	require.Equal(t, http.StatusOK, do(t, a, http.MethodPost, "/admin/v1/members/1/images", imageUpload(t, png), owner).StatusCode)
	res = do(t, a, http.MethodPut, "/admin/v1/members/1", body, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	updated := decode[models.Member](t, res)
	assert.EqualValues(t, 1, updated.ID)
	assert.Equal(t, created.CreatedAt.Unix(), updated.CreatedAt.Unix())
	require.Len(t, updated.Images, 1, "更新しても立ち絵はそのまま")
	assert.True(t, strings.HasPrefix(updated.Images[0].Image, "/uploads/"), updated.Images[0].Image)
}

func TestMemberImages(t *testing.T) {
	var uploadDir string
	a, _, owner := newTestApp(t, func(cfg *config.Config) {
		cfg.UploadMaxBytes = 4000
		uploadDir = cfg.UploadDir
	})
	// 配信は少しのあいだファイルを覚えているので、消えたかどうかは保存先のファイルで確かめる
	file := func(url string) string { return filepath.Join(uploadDir, strings.TrimPrefix(url, "/uploads/")) }
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"miki","name":"紬華ミキ"}`, owner).StatusCode)
	require.Equal(t, http.StatusCreated, do(t, a, http.MethodPost, "/admin/v1/members", `{"slug":"yura","name":"珠恋狗ゆら"}`, owner).StatusCode)
	const path = "/admin/v1/members/1/images"
	ids := func(m models.Member) []uint {
		return lo.Map(m.Images, func(image models.MemberImage, _ int) uint { return image.ID })
	}

	t.Run("a new member has no images", func(t *testing.T) {
		res := do(t, a, http.MethodGet, "/admin/v1/members/1", nil, owner)
		body, _ := io.ReadAll(res.Body)
		assert.Contains(t, string(body), `"images":[]`, "null ではなく []")
	})

	t.Run("rejects what is not an image", func(t *testing.T) {
		res := do(t, a, http.MethodPost, path, imageUpload(t, []byte("<script>alert(1)</script>")), owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		res = do(t, a, http.MethodPost, path, `{}`, owner)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode, "file が無い")
		res = do(t, a, http.MethodPost, path, imageUpload(t, append(png, bytes.Repeat([]byte("x"), 5000)...)), owner)
		assert.Equal(t, http.StatusRequestEntityTooLarge, res.StatusCode)
		res = do(t, a, http.MethodPost, "/admin/v1/members/999/images", imageUpload(t, png), owner)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
	})

	var member models.Member
	t.Run("uploads are appended in order and served", func(t *testing.T) {
		for range 3 {
			res := do(t, a, http.MethodPost, path, imageUpload(t, png), owner)
			require.Equal(t, http.StatusOK, res.StatusCode)
			member = decode[models.Member](t, res)
		}
		require.Equal(t, []uint{1, 2, 3}, ids(member), "足した順に並ぶ")
		urls := lo.Map(member.Images, func(image models.MemberImage, _ int) string { return image.Image })
		assert.Len(t, lo.Uniq(urls), 3, "1 枚ごとに別の URL")

		served := do(t, a, http.MethodGet, urls[0], nil)
		require.Equal(t, http.StatusOK, served.StatusCode)
		body, _ := io.ReadAll(served.Body)
		assert.True(t, strings.HasSuffix(urls[0], ".webp"), urls[0])
		assert.Equal(t, "image/webp", served.Header.Get("Content-Type"))
		assert.Equal(t, "RIFF", string(body[:4]), "WebP にして保存する")
		assert.Contains(t, served.Header.Get("Cache-Control"), "immutable")
	})

	t.Run("reorder", func(t *testing.T) {
		res := do(t, a, http.MethodPut, path+"/order", `{"ids":[3,1,2]}`, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, []uint{3, 1, 2}, ids(decode[models.Member](t, res)))

		public := decode[[]models.Member](t, do(t, a, http.MethodGet, "/api/v1/members", nil))
		assert.Equal(t, []uint{3, 1, 2}, ids(public[0]), "サイト向けの API も同じ順")
		assert.Empty(t, public[1].Images)

		for name, body := range map[string]string{
			"missing one":           `{"ids":[3,1]}`,
			"unknown id":            `{"ids":[3,1,2,99]}`,
			"repeated id":           `{"ids":[3,1,1]}`,
			"empty":                 `{"ids":[]}`,
			"another member's list": `{"ids":[1,2,3]}`,
		} {
			target := path
			if name == "another member's list" {
				target = "/admin/v1/members/2/images"
			}
			assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPut, target+"/order", body, owner).StatusCode, name)
		}
		assert.Equal(t, []uint{3, 1, 2}, ids(decode[models.Member](t, do(t, a, http.MethodGet, "/admin/v1/members/1", nil, owner))), "失敗した並べ替えは何も変えない")
	})

	t.Run("delete one image", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, "/admin/v1/members/2/images/1", nil, owner).StatusCode, "ほかのメンバーの立ち絵は消せない")
		assert.FileExists(t, file(member.Images[0].Image))

		res := do(t, a, http.MethodDelete, path+"/1", nil, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, []uint{3, 2}, ids(decode[models.Member](t, res)))
		assert.NoFileExists(t, file(member.Images[0].Image))
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, path+"/1", nil, owner).StatusCode)
	})

	var hero string
	t.Run("hero image", func(t *testing.T) {
		const heroPath = "/admin/v1/members/1/hero-image"
		res := do(t, a, http.MethodPut, "/admin/v1/members/1", `{"slug":"miki","name":"紬華ミキ","hero_image":"https://evil.example/x.png"}`, owner)
		assert.Nil(t, decode[models.Member](t, res).HeroImage, "外部の URL をトップの絵に差し込めない")

		res = do(t, a, http.MethodPost, heroPath, imageUpload(t, png), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		first := decode[models.Member](t, res)
		require.NotNil(t, first.HeroImage)
		assert.Len(t, first.Images, 2, "立ち絵はそのまま")

		res = do(t, a, http.MethodPost, heroPath, imageUpload(t, png), owner)
		hero = *decode[models.Member](t, res).HeroImage
		assert.NotEqual(t, *first.HeroImage, hero, "差し替えると URL が変わる")
		assert.NoFileExists(t, file(*first.HeroImage), "前の絵のファイルは消える")

		res = do(t, a, http.MethodPut, "/admin/v1/members/1", `{"slug":"miki","name":"紬華ミキ"}`, owner)
		assert.Equal(t, hero, *decode[models.Member](t, res).HeroImage, "メンバーを保存してもトップの絵はそのまま")
		public := decode[[]models.Member](t, do(t, a, http.MethodGet, "/api/v1/members", nil))
		assert.Equal(t, hero, lo.FromPtr(public[0].HeroImage), "サイト向けの API にも出る")

		res = do(t, a, http.MethodDelete, heroPath, nil, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Nil(t, decode[models.Member](t, res).HeroImage)
		assert.NoFileExists(t, file(hero))

		hero = *decode[models.Member](t, do(t, a, http.MethodPost, heroPath, imageUpload(t, png), owner)).HeroImage
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, heroPath, imageUpload(t, []byte("<html>")), owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodPost, "/admin/v1/members/999/hero-image", imageUpload(t, png), owner).StatusCode)
	})

	t.Run("deleting the member removes its images", func(t *testing.T) {
		require.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/members/1", nil, owner).StatusCode)
		assert.NoFileExists(t, file(hero))
		assert.NoFileExists(t, file(member.Images[1].Image))
		assert.NoFileExists(t, file(member.Images[2].Image))
	})
}
