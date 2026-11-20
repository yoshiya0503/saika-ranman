package services_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/services"
)

func TestLocalSaveAndDelete(t *testing.T) {
	root := t.TempDir()
	local := services.NewLocal(filepath.Join(root, "uploads"), "/uploads/")
	outside := filepath.Join(root, "secret.txt")
	require.NoError(t, os.WriteFile(outside, []byte("keep"), 0o644))

	url, err := local.Save(t.Context(), "abc.png", "image/png", bytes.NewReader([]byte("png-bytes")))
	require.NoError(t, err)
	assert.Equal(t, "/uploads/abc.png", url)
	saved, err := os.ReadFile(filepath.Join(local.Dir, "abc.png"))
	require.NoError(t, err)
	assert.Equal(t, "png-bytes", string(saved))

	_, err = local.Save(t.Context(), "abc.png", "image/png", strings.NewReader("other"))
	assert.Error(t, err, "同じ名前を上書きしない")
	_, err = local.Save(t.Context(), "../escape.png", "image/png", strings.NewReader("x"))
	assert.Error(t, err, "保存先の外に書かない")

	for _, target := range []string{"/uploads/../secret.txt", "/uploads/a/../../secret.txt", "https://example.com/abc.png", "", url, url} {
		assert.NoError(t, local.Delete(t.Context(), target), target)
	}
	assert.NoFileExists(t, filepath.Join(local.Dir, "abc.png"))
	assert.FileExists(t, outside, "保存先の外のファイルは消さない")
}

func TestDetectImageLooksAtTheBytes(t *testing.T) {
	_, ext, ok := services.DetectImage([]byte("\x89PNG\r\n\x1a\n"))
	assert.True(t, ok)
	assert.Equal(t, ".png", ext)

	for name, content := range map[string]string{
		"html":  "<html><script>alert(1)</script></html>",
		"svg":   `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		"gif":   "GIF89a",
		"empty": "",
	} {
		_, _, ok := services.DetectImage([]byte(content))
		assert.False(t, ok, name)
	}
}

func TestRandomNameIsDifferentEachTime(t *testing.T) {
	a, err := services.RandomName(".png")
	require.NoError(t, err)
	b, err := services.RandomName(".png")
	require.NoError(t, err)
	assert.NotEqual(t, a, b, "差し替えた画像は URL が変わる")
	assert.True(t, strings.HasSuffix(a, ".png"))
}
