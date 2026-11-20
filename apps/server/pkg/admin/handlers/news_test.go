package handlers_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/models"
)

func TestNewsDraftsAndScheduledPostsStayPrivate(t *testing.T) {
	a, _, owner := newTestApp(t)
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	older := time.Now().Add(-48 * time.Hour).Format(time.RFC3339)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)

	create := func(title, publishedAt string) models.News {
		body := fmt.Sprintf(`{"title":%q,"body":" 本文 ","published_at":%s}`, title, publishedAt)
		res := do(t, a, http.MethodPost, "/admin/v1/news", body, owner)
		require.Equal(t, http.StatusCreated, res.StatusCode)
		return decode[models.News](t, res)
	}
	draft := create("下書き", "null")
	create("古い公開", `"`+older+`"`)
	live := create("公開中", `"`+past+`"`)
	scheduled := create("予約", `"`+future+`"`)
	assert.Equal(t, "本文", live.Body)
	assert.Nil(t, draft.PublishedAt)

	t.Run("admin sees everything, drafts first", func(t *testing.T) {
		res := do(t, a, http.MethodGet, "/admin/v1/news", nil, owner)
		assert.Equal(t, "4", res.Header.Get("X-Total-Count"))
		list := decode[[]models.News](t, res)
		assert.Equal(t, []string{"下書き", "予約", "公開中", "古い公開"}, []string{list[0].Title, list[1].Title, list[2].Title, list[3].Title})
	})

	t.Run("the site only gets published posts, newest first", func(t *testing.T) {
		res := do(t, a, http.MethodGet, "/api/v1/news", nil)
		assert.Equal(t, "2", res.Header.Get("X-Total-Count"))
		list := decode[[]models.News](t, res)
		require.Len(t, list, 2)
		assert.Equal(t, "公開中", list[0].Title)
		assert.Equal(t, "古い公開", list[1].Title)

		assert.Equal(t, http.StatusOK, do(t, a, http.MethodGet, fmt.Sprintf("/api/v1/news/%d", live.ID), nil).StatusCode)
		for name, id := range map[string]uint{"draft": draft.ID, "scheduled": scheduled.ID, "missing": 999} {
			assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodGet, fmt.Sprintf("/api/v1/news/%d", id), nil).StatusCode, "%s は ID を知っていても見えない", name)
		}
	})

	t.Run("publishing and unpublishing", func(t *testing.T) {
		path := fmt.Sprintf("/admin/v1/news/%d", draft.ID)
		res := do(t, a, http.MethodPut, path, `{"title":"下書き","body":"書けた","published_at":"`+past+`"}`, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "3", do(t, a, http.MethodGet, "/api/v1/news", nil).Header.Get("X-Total-Count"))

		res = do(t, a, http.MethodPut, path, `{"title":"下書き","body":"書けた"}`, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Nil(t, decode[models.News](t, res).PublishedAt, "公開日時を送らなければ下書きに戻る")
		assert.Equal(t, "2", do(t, a, http.MethodGet, "/api/v1/news", nil).Header.Get("X-Total-Count"))
	})

	t.Run("validation and delete", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, "/admin/v1/news", `{"title":" ","body":"x"}`, owner).StatusCode)
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, "/admin/v1/news", `{"title":"x","published_at":"あした"}`, owner).StatusCode)
		assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, fmt.Sprintf("/admin/v1/news/%d", scheduled.ID), nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, fmt.Sprintf("/admin/v1/news/%d", scheduled.ID), nil, owner).StatusCode)
	})

	t.Run("image", func(t *testing.T) {
		path := fmt.Sprintf("/admin/v1/news/%d/image", live.ID)
		res := do(t, a, http.MethodPost, "/admin/v1/news", `{"title":"画像つき","image":"https://evil.example/x.png"}`, owner)
		assert.Nil(t, decode[models.News](t, res).Image, "外部の URL を画像に差し込めない")

		res = do(t, a, http.MethodPost, path, imageUpload(t, png), owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		first := decode[models.News](t, res).Image
		require.NotNil(t, first)
		res = do(t, a, http.MethodPost, path, imageUpload(t, png), owner)
		assert.NotEqual(t, *first, *decode[models.News](t, res).Image, "差し替えると URL が変わる")
		res = do(t, a, http.MethodDelete, path, nil, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Nil(t, decode[models.News](t, res).Image)
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPost, path, imageUpload(t, []byte("<html>")), owner).StatusCode)
	})
}

func TestEventHandlers(t *testing.T) {
	a, _, owner := newTestApp(t)
	at := func(d time.Duration) string { return time.Now().Add(d).Format(time.RFC3339) }

	create := func(body string) *http.Response { return do(t, a, http.MethodPost, "/admin/v1/events", body, owner) }
	require.Equal(t, http.StatusCreated, create(`{"kind":"match","title":"第1節","starts_at":"`+at(48*time.Hour)+`","url":"https://www.youtube.com/watch?v=abc"}`).StatusCode)
	require.Equal(t, http.StatusCreated, create(`{"kind":"event","title":"終わったイベント","starts_at":"`+at(-72*time.Hour)+`","ends_at":"`+at(-70*time.Hour)+`"}`).StatusCode)
	require.Equal(t, http.StatusCreated, create(`{"kind":"stream","title":"いま配信中","starts_at":"`+at(-time.Hour)+`","ends_at":"`+at(time.Hour)+`"}`).StatusCode)
	require.Equal(t, http.StatusCreated, create(`{"kind":"event","title":"来週のイベント","description":" 説明 ","starts_at":"`+at(24*time.Hour)+`"}`).StatusCode)

	t.Run("validation", func(t *testing.T) {
		for name, body := range map[string]string{
			"unknown kind":      `{"kind":"party","title":"x","starts_at":"` + at(time.Hour) + `"}`,
			"no title":          `{"kind":"event","starts_at":"` + at(time.Hour) + `"}`,
			"no start":          `{"kind":"event","title":"x"}`,
			"ends before start": `{"kind":"event","title":"x","starts_at":"` + at(2*time.Hour) + `","ends_at":"` + at(time.Hour) + `"}`,
			"bad url":           `{"kind":"event","title":"x","starts_at":"` + at(time.Hour) + `","url":"javascript:alert(1)"}`,
		} {
			assert.Equal(t, http.StatusBadRequest, create(body).StatusCode, name)
		}
	})

	titles := func(path string) []string {
		list := decode[[]models.Event](t, do(t, a, http.MethodGet, path, nil))
		out := make([]string, len(list))
		for i, e := range list {
			out[i] = e.Title
		}
		return out
	}

	t.Run("the site lists events in time order", func(t *testing.T) {
		assert.Equal(t, []string{"終わったイベント", "いま配信中", "来週のイベント", "第1節"}, titles("/api/v1/events"))
		assert.Equal(t, []string{"いま配信中", "来週のイベント", "第1節"}, titles("/api/v1/events?upcoming=true"), "終わったものは出さない。配信中のものは出す")
		assert.Equal(t, []string{"来週のイベント"}, titles("/api/v1/events?upcoming=true&kind=event"))
		assert.Equal(t, []string{"いま配信中"}, titles("/api/v1/events?upcoming=true&limit=1"), "次の 1 件")
	})

	t.Run("update and delete", func(t *testing.T) {
		res := do(t, a, http.MethodPut, "/admin/v1/events/4", `{"kind":"event","title":"延期したイベント","starts_at":"`+at(96*time.Hour)+`"}`, owner)
		require.Equal(t, http.StatusOK, res.StatusCode)
		updated := decode[models.Event](t, res)
		assert.Empty(t, updated.Description, "送らなかった説明は空になる")
		assert.Equal(t, []string{"いま配信中", "第1節", "延期したイベント"}, titles("/api/v1/events?upcoming=true"))

		assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, "/admin/v1/events/1", nil, owner).StatusCode)
		assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodPut, "/admin/v1/events/1", `{"kind":"event","title":"x","starts_at":"`+at(time.Hour)+`"}`, owner).StatusCode)
		assert.Equal(t, "3", do(t, a, http.MethodGet, "/admin/v1/events", nil, owner).Header.Get("X-Total-Count"))
	})
}
