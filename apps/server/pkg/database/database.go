// Package database は PostgreSQL への接続と、migrations/ の適用を扱う。
package database

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"saika-ranman/server/pkg/config"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		// 一意制約の違反などを gorm.ErrDuplicatedKey として受け取れるようにする (ErrorHandler が 409 にする)
		TranslateError: true,
		// 「見つからない」は普通に起きる (未ログインの確認など) ので、ログには出さない
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		}),
	})
}
