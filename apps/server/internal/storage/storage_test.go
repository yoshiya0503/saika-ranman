package storage

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngHeader は PNG と判定されるのに十分な先頭のバイト列。
var pngHeader = []byte("\x89PNG\r\n\x1a\n")

func TestSaveImageStoresTheFileAndReturnsItsURL(t *testing.T) {
	local := &Local{Dir: t.TempDir(), URLPrefix: "/uploads"}
	content := append(append([]byte{}, pngHeader...), bytes.Repeat([]byte("x"), 2000)...)

	url, err := local.SaveImage(context.Background(), "members", "miki", bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(url, "/uploads/members/miki-") || !strings.HasSuffix(url, ".png") {
		t.Errorf("url = %q, want /uploads/members/miki-<random>.png", url)
	}
	saved, err := os.ReadFile(filepath.Join(local.Dir, strings.TrimPrefix(url, "/uploads/")))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(saved, content) {
		t.Errorf("saved file has %d bytes, want the %d uploaded bytes unchanged", len(saved), len(content))
	}
}

func TestSaveImageGivesADifferentURLEachTime(t *testing.T) {
	local := &Local{Dir: t.TempDir(), URLPrefix: "/uploads"}
	first, err := local.SaveImage(context.Background(), "members", "miki", bytes.NewReader(pngHeader))
	if err != nil {
		t.Fatal(err)
	}
	second, err := local.SaveImage(context.Background(), "members", "miki", bytes.NewReader(pngHeader))
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Errorf("both uploads got %q; a replaced image must get a new URL", first)
	}
}

func TestSaveImageRejectsNonImages(t *testing.T) {
	local := &Local{Dir: t.TempDir(), URLPrefix: "/uploads"}
	for name, content := range map[string]string{
		"html":  "<html><script>alert(1)</script></html>",
		"svg":   `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		"empty": "",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := local.SaveImage(context.Background(), "members", "x", strings.NewReader(content))
			if !errors.Is(err, ErrUnsupportedType) {
				t.Errorf("err = %v, want ErrUnsupportedType", err)
			}
		})
	}
	if entries, _ := os.ReadDir(local.Dir); len(entries) != 0 {
		t.Errorf("rejected uploads left %d entries in the upload directory", len(entries))
	}
}

func TestDeleteRemovesOnlyFilesInsideTheUploadDirectory(t *testing.T) {
	root := t.TempDir()
	local := &Local{Dir: filepath.Join(root, "uploads"), URLPrefix: "/uploads"}
	outside := filepath.Join(root, "secret.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	url, err := local.SaveImage(context.Background(), "members", "miki", bytes.NewReader(pngHeader))
	if err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{url, url, "/uploads/../secret.txt", "https://example.com/a.png", ""} {
		if err := local.Delete(context.Background(), target); err != nil {
			t.Errorf("Delete(%q) = %v, want nil", target, err)
		}
	}

	if _, err := os.Stat(filepath.Join(local.Dir, strings.TrimPrefix(url, "/uploads/"))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("uploaded file still exists after Delete (err = %v)", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("file outside the upload directory was touched: %v", err)
	}
}
