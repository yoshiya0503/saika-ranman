// Package storage はアップロードされた画像の保存先を扱う。
package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsupportedType は、受け付けていない種類のファイルが渡されたときのエラー。
var ErrUnsupportedType = errors.New("unsupported image type")

// imageExtensions は受け付ける画像の種類と、保存するときの拡張子。
var imageExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

// Local は画像をサーバーのディスクに保存する。
// 保存した画像は、サーバーが URLPrefix 以下で配信する。
type Local struct {
	// Dir は保存先のディレクトリ。
	Dir string
	// URLPrefix は配信するときの URL の先頭(例: /uploads)。
	URLPrefix string
}

// SaveImage は画像を保存し、配信用の URL を返す。
// 中身を見て種類を判定するので、拡張子や申告された Content-Type は信用しない。
// ファイル名には乱数を入れるので、同じ name で保存し直しても URL が変わる(キャッシュに残った古い画像が出ない)。
func (l *Local) SaveImage(ctx context.Context, folder, name string, r io.Reader) (string, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read image: %w", err)
	}
	head = head[:n]
	ext, ok := imageExtensions[http.DetectContentType(head)]
	if !ok {
		return "", ErrUnsupportedType
	}

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return "", err
	}
	rel := filepath.Join(folder, name+"-"+hex.EncodeToString(suffix)+ext)
	path := filepath.Join(l.Dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("create upload directory: %w", err)
	}
	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create image file: %w", err)
	}
	_, err = io.Copy(file, io.MultiReader(strings.NewReader(string(head)), r))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return "", fmt.Errorf("write image file: %w", err)
	}
	return l.URLPrefix + "/" + filepath.ToSlash(rel), nil
}

// Delete は SaveImage が返した URL の画像を消す。この保存先のものでない URL や、すでにない画像は無視する。
func (l *Local) Delete(ctx context.Context, url string) error {
	rel, ok := strings.CutPrefix(url, l.URLPrefix+"/")
	if !ok {
		return nil
	}
	path := filepath.Join(l.Dir, filepath.FromSlash(rel))
	// URL に .. が入っていても、保存先の外は消さない
	if !strings.HasPrefix(path, filepath.Clean(l.Dir)+string(filepath.Separator)) {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete image file: %w", err)
	}
	return nil
}
