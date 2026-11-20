// Package dbtest は DB を使うテストの準備をする。
package dbtest

import (
	"os"
	"testing"

	"gorm.io/gorm"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/db"
)

// Open は全テーブルを空にしたテスト用 DB を返す。TEST_DATABASE_URL がなければテストを飛ばす。
// パッケージ間で同じ DB を使うので、テストは go test -p 1 で走らせる。
func Open(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	conn, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	const truncate = "TRUNCATE admin_sessions, admin_users, members, oshi_comments, rounds, teams RESTART IDENTITY CASCADE"
	if err := conn.Exec(truncate).Error; err != nil {
		t.Fatal(err)
	}
	return conn
}
