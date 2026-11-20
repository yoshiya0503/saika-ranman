// Package db は PostgreSQL への接続とテーブルの作成を扱う。
package db

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/member"
	"github.com/yoshiya0503/saika-ranman/apps/server/internal/oshi"
)

// Open は DB に接続し、テーブルをモデルの定義に合わせる。
func Open(databaseURL string) (*gorm.DB, error) {
	conn, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := conn.AutoMigrate(append(oshi.Models(), member.Models()...)...); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return conn, nil
}
