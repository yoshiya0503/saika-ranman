package binding_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/fiberx/binding"
	"saika-ranman/server/pkg/models"
)

func TestServerManagedKeysAreDropped(t *testing.T) {
	var m models.Member
	body := `{"id":99,"created_at":"2000-01-01T00:00:00Z","updated_at":"2000-01-01T00:00:00Z","images":[{"image":"https://evil.example/x.png"}],"slug":"miki","name":"紬華ミキ"}`
	require.NoError(t, binding.JSONDecoder([]byte(body), &m))

	assert.Equal(t, "miki", m.Slug)
	assert.Zero(t, m.ID, "id はサーバーが決める")
	assert.True(t, m.CreatedAt.IsZero())
	assert.Empty(t, m.Images, "立ち絵は画像の API でだけ変わる (外部の URL を差し込めない)")
}

func TestNestedKeysAndArraysAreLeftAlone(t *testing.T) {
	var m models.Member
	require.NoError(t, binding.JSONDecoder([]byte(`{"slug":"miki","details":[{"label":"id","value":"x"}]}`), &m))
	assert.Equal(t, "id", m.Details[0].Label)

	var list []int
	require.NoError(t, binding.JSONDecoder([]byte(` [1,2]`), &list))
	assert.Equal(t, []int{1, 2}, list)

	assert.Error(t, binding.JSONDecoder([]byte(`{broken`), &m))
}
