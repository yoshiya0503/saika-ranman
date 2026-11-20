package handlers_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
)

func TestOnlyOwnersManageAdmins(t *testing.T) {
	a, db, owner := newTestApp(t)
	editor, editorRow := loginEditor(t, a, db, strangerDiscordID)
	path := fmt.Sprintf("/admin/v1/admins/%d", editorRow.ID)

	for _, r := range []struct{ method, path string }{
		{http.MethodGet, "/admin/v1/admins"},
		{http.MethodGet, path},
		{http.MethodPut, path},
		{http.MethodDelete, path},
	} {
		res := do(t, a, r.method, r.path, `{"role":"owner","status":"active"}`, editor)
		assert.Equal(t, http.StatusForbidden, res.StatusCode, "%s %s as editor", r.method, r.path)
	}
	assert.Equal(t, http.StatusOK, do(t, a, http.MethodGet, "/admin/v1/members", nil, editor).StatusCode, "編集者でもメンバーは編集できる")

	list := do(t, a, http.MethodGet, "/admin/v1/admins", nil, owner)
	require.Equal(t, http.StatusOK, list.StatusCode)
	assert.Equal(t, "2", list.Header.Get("X-Total-Count"))
	assert.Len(t, decode[[]models.Admin](t, list), 2)
}

func TestOwnerApprovesAndSuspendsAdmins(t *testing.T) {
	a, _, owner := newTestApp(t)
	discordLogin(t, a, strangerDiscordID)
	const path = "/admin/v1/admins/2"

	res := do(t, a, http.MethodPut, path, `{"role":"editor","status":"active"}`, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, constants.StatusActive, decode[models.Admin](t, res).Status)
	session := login(t, a, strangerDiscordID)

	for name, body := range map[string]string{
		"unknown role":   `{"role":"god","status":"active"}`,
		"unknown status": `{"role":"editor","status":"banned"}`,
		"missing status": `{"role":"editor"}`,
	} {
		assert.Equal(t, http.StatusBadRequest, do(t, a, http.MethodPut, path, body, owner).StatusCode, name)
	}
	assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodPut, "/admin/v1/admins/999", `{"role":"editor","status":"active"}`, owner).StatusCode)

	// Discord の ID や名前は、送られてきても書き換わらない
	res = do(t, a, http.MethodPut, path, `{"role":"editor","status":"suspended","discord_id":"1001","name":"乗っ取り"}`, owner)
	require.Equal(t, http.StatusOK, res.StatusCode)
	suspended := decode[models.Admin](t, res)
	assert.Equal(t, strangerDiscordID, suspended.DiscordID)
	assert.Equal(t, "表示名2002", suspended.Name)
	assert.Equal(t, http.StatusUnauthorized, do(t, a, http.MethodGet, "/admin/v1/members", nil, session).StatusCode, "停止した人のログインは切れる")
}

func TestOwnerCannotLockThemselvesOut(t *testing.T) {
	a, _, owner := newTestApp(t)

	res := do(t, a, http.MethodPut, "/admin/v1/admins/1", `{"role":"editor","status":"active"}`, owner)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode, "自分の権限は下げられない")
	res = do(t, a, http.MethodDelete, "/admin/v1/admins/1", nil, owner)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode, "自分は消せない")
	assert.Equal(t, http.StatusOK, do(t, a, http.MethodGet, "/admin/v1/admins", nil, owner).StatusCode, "オーナーのまま")
}

func TestDeletingAnAdminEndsTheirSession(t *testing.T) {
	a, db, owner := newTestApp(t)
	editor, editorRow := loginEditor(t, a, db, strangerDiscordID)
	path := fmt.Sprintf("/admin/v1/admins/%d", editorRow.ID)

	assert.Equal(t, http.StatusNoContent, do(t, a, http.MethodDelete, path, nil, owner).StatusCode)
	assert.Equal(t, http.StatusUnauthorized, do(t, a, http.MethodGet, "/admin/v1/members", nil, editor).StatusCode)
	assert.Equal(t, http.StatusNotFound, do(t, a, http.MethodDelete, path, nil, owner).StatusCode)
}
