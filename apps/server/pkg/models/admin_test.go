package models_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/testutil"
)

func createAdmin(t *testing.T, db *gorm.DB, discordID, status string) models.Admin {
	t.Helper()
	admin := models.Admin{DiscordID: discordID, Name: "管理者" + discordID, Role: constants.RoleEditor, Status: status}
	require.NoError(t, gorm.G[models.Admin](db).Create(t.Context(), &admin))
	return admin
}

func TestSessionFindsItsActiveAdmin(t *testing.T) {
	db := testutil.SetupDB(t)
	admin := createAdmin(t, db, "1", constants.StatusActive)
	token, err := admin.StartSession(t.Context(), db, time.Hour)
	require.NoError(t, err)

	got, err := models.AdminBySession(t.Context(), db, token)
	require.NoError(t, err)
	assert.Equal(t, admin.ID, got.ID)

	var stored models.Session
	require.NoError(t, db.First(&stored).Error)
	assert.NotEqual(t, token, stored.TokenHash, "DB にはトークンそのものを置かない")

	for name, bad := range map[string]string{"empty": "", "unknown": "nope", "the stored hash": stored.TokenHash} {
		_, err := models.AdminBySession(t.Context(), db, bad)
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound, name)
	}
}

func TestSessionExpires(t *testing.T) {
	db := testutil.SetupDB(t)
	admin := createAdmin(t, db, "1", constants.StatusActive)

	valid, err := admin.StartSession(t.Context(), db, time.Minute)
	require.NoError(t, err)
	_, err = models.AdminBySession(t.Context(), db, valid)
	assert.NoError(t, err)

	expired, err := admin.StartSession(t.Context(), db, -time.Minute)
	require.NoError(t, err)
	_, err = models.AdminBySession(t.Context(), db, expired)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestOnlyActiveAdminsHaveUsableSessions(t *testing.T) {
	db := testutil.SetupDB(t)
	admin := createAdmin(t, db, "1", constants.StatusActive)
	token, err := admin.StartSession(t.Context(), db, time.Hour)
	require.NoError(t, err)

	for _, status := range []string{constants.StatusSuspended, constants.StatusPending} {
		_, err = gorm.G[models.Admin](db).Where("id = ?", admin.ID).Update(t.Context(), "status", status)
		require.NoError(t, err)
		_, err = models.AdminBySession(t.Context(), db, token)
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound, "%s の管理者は、トークンが残っていても入れない", status)
	}
}

func TestEndSessionLogsOutOnlyThatSession(t *testing.T) {
	db := testutil.SetupDB(t)
	admin := createAdmin(t, db, "1", constants.StatusActive)
	phone, err := admin.StartSession(t.Context(), db, time.Hour)
	require.NoError(t, err)
	laptop, err := admin.StartSession(t.Context(), db, time.Hour)
	require.NoError(t, err)

	require.NoError(t, models.EndSession(t.Context(), db, phone))
	_, err = models.AdminBySession(t.Context(), db, phone)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = models.AdminBySession(t.Context(), db, laptop)
	assert.NoError(t, err, "ほかの端末のログインは残る")
}

func TestDeletingAnAdminDeletesTheirSessions(t *testing.T) {
	db := testutil.SetupDB(t)
	admin := createAdmin(t, db, "1", constants.StatusActive)
	_, err := admin.StartSession(t.Context(), db, time.Hour)
	require.NoError(t, err)

	_, err = gorm.G[models.Admin](db).Where("id = ?", admin.ID).Delete(t.Context())
	require.NoError(t, err)
	count, err := gorm.G[models.Session](db).Count(t.Context(), "*")
	require.NoError(t, err)
	assert.Zero(t, count)
}
