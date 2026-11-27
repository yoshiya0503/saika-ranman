package database_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"saika-ranman/server/pkg/models"
	"saika-ranman/server/testutil"
)

// ddlRecorder は、流れた SQL のうちテーブル定義を変えるものだけを集める。
type ddlRecorder struct {
	logger.Interface
	ddl []string
}

func (r *ddlRecorder) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	sql, _ := fc()
	head := strings.ToUpper(strings.TrimSpace(sql))
	if strings.HasPrefix(head, "CREATE") || strings.HasPrefix(head, "ALTER") || strings.HasPrefix(head, "DROP") {
		r.ddl = append(r.ddl, sql)
	}
}

// モデルを変えたのに SQL を書き忘れると落ちる。マイグレーション済みの DB に AutoMigrate をかけ、
// テーブル定義を変える SQL が 1 つでも出たら、モデルと migrations/ がずれている。
func TestSchemaMatchesModels(t *testing.T) {
	db := testutil.SetupDB(t)
	rec := &ddlRecorder{Interface: logger.Discard}
	dry := db.Session(&gorm.Session{Logger: rec})

	// スキーマの正本は migrations/ の SQL で、AutoMigrate は使わない。この一覧は SQL とモデルの突き合わせ用。
	// モデルを足したら、ここにも足す。
	allModels := []any{
		&models.Member{}, &models.MemberImage{}, &models.Admin{}, &models.Session{},
		&models.Team{}, &models.Round{}, &models.OshiComment{},
		&models.News{}, &models.Event{}, &models.Stream{}, &models.About{},
	}
	require.NoError(t, dry.AutoMigrate(allModels...))

	if len(rec.ddl) > 0 {
		t.Fatalf("モデルと migrations/ の SQL がずれています。次の DDL に相当するマイグレーションを書いてください:\n  %s",
			strings.Join(rec.ddl, "\n  "))
	}
}
