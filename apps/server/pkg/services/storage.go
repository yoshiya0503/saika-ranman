// Package services は複数のモデルをまたぐ手続きと、外部との接続。fiber を知らない。
// 入力に起因する失敗は validation.Errorf で返す (ErrorHandler が 400 にする)。
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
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
