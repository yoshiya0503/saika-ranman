// Package testutil はテスト専用。製品コードからは import しない。
package testutil

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/database"
)

const defaultTestDatabaseURL = "postgres://postgres:postgres@localhost:5439/saika_test?sslmode=disable"

// SetupDB は、マイグレーション済みの空のテスト用 DB を返す。
// Postgres が起動している前提 (docker compose up -d postgres)。DB はパッケージごとに自動で作る。
func SetupDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = defaultTestDatabaseURL
	}
	// `go test ./...` はパッケージを別プロセスで並列に走らせ、それぞれがスキーマを作り直すので DB を分ける
	dbURL = perPackageDatabaseURL(t, dbURL)
	ensureDatabase(t, dbURL)

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Discard,
	})
	if err != nil {
		t.Fatalf("failed to connect to test database (run `docker compose up -d postgres`?): %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	if err := db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public").Error; err != nil {
		t.Fatalf("failed to reset schema: %v", err)
	}
	if err := database.MigrateUp(db); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}
	return db
}

// Config はテスト用の設定。既定値に、配信するファイルと画像の置き場所だけ一時ディレクトリを当てる。
func Config(t *testing.T) *config.Config {
	t.Helper()
	cfg := config.MustLoad()
	cfg.StaticDir = t.TempDir()
	cfg.AdminDir = t.TempDir()
	cfg.UploadDir = t.TempDir()
	cfg.SiteStartTimeout = 0 // サイトが落ちている場合のテストを待たせない
	return cfg
}

func perPackageDatabaseURL(t *testing.T, dbURL string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(2)
	if !ok {
		return dbURL
	}
	// pkg/admin/handlers と pkg/api/handlers のように末尾が同じパッケージがあるので、親ディレクトリも含める
	dir := filepath.Dir(file)
	pkg := filepath.Base(filepath.Dir(dir)) + "_" + filepath.Base(dir)
	u, err := url.Parse(dbURL)
	if err != nil {
		return dbURL
	}
	u.Path = u.Path + "_" + strings.ToLower(pkg)
	return u.String()
}

func ensureDatabase(t *testing.T, dbURL string) {
	t.Helper()
	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatalf("invalid TEST_DATABASE_URL: %v", err)
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		t.Fatal("TEST_DATABASE_URL has no database name")
	}

	admin := *u
	admin.Path = "/postgres"
	adminDB, err := gorm.Open(postgres.Open(admin.String()), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("failed to connect to postgres (run `docker compose up -d postgres`?): %v", err)
	}
	defer func() {
		if sqlDB, err := adminDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	var count int64
	if err := adminDB.Raw("SELECT count(*) FROM pg_database WHERE datname = ?", dbName).Scan(&count).Error; err != nil {
		t.Fatalf("failed to check test database existence: %v", err)
	}
	if count == 0 {
		if err := adminDB.Exec(fmt.Sprintf("CREATE DATABASE %q", dbName)).Error; err != nil {
			t.Fatalf("failed to create test database: %v", err)
		}
	}
}

// PNG は width x height の、左から右へ不透明になっていく PNG を作る (左端の列も、うっすら見える)。
func PNG(width, height int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 5), B: 200, A: uint8(32 + 223*x/width)})
		}
	}
	return EncodePNG(img)
}

// EncodePNG は img を PNG にする。
func EncodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
