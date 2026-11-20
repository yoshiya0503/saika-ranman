package services_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/constants"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

var owners = []string{"111"}

func TestStrangerSignsInAsPending(t *testing.T) {
	db := testutil.SetupDB(t)
	admin, err := services.SignIn(t.Context(), db, services.DiscordProfile{ID: "999", Name: "部外者", AvatarURL: "https://cdn.example/a.png"}, owners)
	require.NoError(t, err)
	assert.Equal(t, constants.StatusPending, admin.Status)
	assert.Equal(t, constants.RoleEditor, admin.Role)
	assert.False(t, admin.IsActive())
	assert.Equal(t, "部外者", admin.Name)
	assert.Equal(t, "https://cdn.example/a.png", admin.AvatarURL)
	assert.NotNil(t, admin.LoginAt)
}

func TestConfiguredOwnerSignsInAsActiveOwner(t *testing.T) {
	db := testutil.SetupDB(t)
	admin, err := services.SignIn(t.Context(), db, services.DiscordProfile{ID: "111", Name: "オーナー"}, owners)
	require.NoError(t, err)
	assert.True(t, admin.IsOwner())
	assert.True(t, admin.IsActive())
}

func TestOwnerAddedToTheConfigLaterIsPromotedOnNextSignIn(t *testing.T) {
	db := testutil.SetupDB(t)
	profile := services.DiscordProfile{ID: "111", Name: "あとからオーナー"}
	first, err := services.SignIn(t.Context(), db, profile, nil)
	require.NoError(t, err)
	require.False(t, first.IsActive())

	again, err := services.SignIn(t.Context(), db, profile, owners)
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID)
	assert.True(t, again.IsOwner() && again.IsActive())
}

func TestSigningInAgainKeepsAccessAndRefreshesTheProfile(t *testing.T) {
	db := testutil.SetupDB(t)
	first, err := services.SignIn(t.Context(), db, services.DiscordProfile{ID: "222", Name: "編集者"}, owners)
	require.NoError(t, err)
	_, err = gorm.G[models.Admin](db).Where("id = ?", first.ID).Update(t.Context(), "status", constants.StatusSuspended)
	require.NoError(t, err)

	again, err := services.SignIn(t.Context(), db, services.DiscordProfile{ID: "222", Name: "改名した"}, owners)
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID, "同じ人は同じ行")
	assert.Equal(t, "改名した", again.Name)
	assert.Equal(t, constants.StatusSuspended, again.Status, "ログインし直しても、止めた人は入れるようにならない")

	count, err := gorm.G[models.Admin](db).Count(t.Context(), "*")
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}
