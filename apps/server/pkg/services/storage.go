// Package services は複数のモデルをまたぐ手続きと、外部との接続。fiber を知らない。
// 入力に起因する失敗は validation.Errorf で返す (ErrorHandler が 400 にする)。
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
)

// Storage はアップロードされた画像の保存先。
type Storage interface {
	Save(ctx context.Context, name string, contentType string, r io.Reader) (url string, err error)
	// この保存先の URL でなければ何もしない。
	Delete(ctx context.Context, url string) error
}

// RandomName は保存するときのファイル名。推測できず、保存し直すたびに変わる (キャッシュに残った古い画像が出ない)。
func RandomName(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b) + ext, nil
}

var imageExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

// DetectImage は先頭のバイト列から画像の種類を判定する。拡張子や申告された Content-Type は信用しない。
func DetectImage(head []byte) (contentType, ext string, ok bool) {
	contentType = http.DetectContentType(head)
	ext, ok = imageExtensions[contentType]
	return contentType, ext, ok
}
