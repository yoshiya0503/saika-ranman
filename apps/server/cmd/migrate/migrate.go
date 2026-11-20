// Package migrate は migrate サブコマンド。
package migrate

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/samber/lo"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/database"
)

func Run(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: migrate <up|down|version|create NAME>")
		os.Exit(2)
	}
	if args[0] == "create" {
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: migrate create NAME")
			os.Exit(2)
		}
		if err := createMigration(args[1]); err != nil {
			slog.Error("failed to create migration", "error", err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	switch args[0] {
	case "up":
		err = database.MigrateUp(db)
	case "down":
		err = database.MigrateDown(db)
	case "version":
		var v uint
		var dirty bool
		v, dirty, err = database.MigrateVersion(db)
		if err == nil {
			fmt.Printf("version=%d dirty=%v\n", v, dirty)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown migrate command: %s\n", args[0])
		os.Exit(2)
	}
	if err != nil {
		slog.Error("migrate failed", "error", err)
		os.Exit(1)
	}
	if v, dirty, err := database.MigrateVersion(db); err == nil {
		slog.Info("migrate done", "command", args[0], "version", v, "dirty", dirty)
	}
}

var migrationName = regexp.MustCompile(`^[a-z0-9_]+$`)

// createMigration は次の連番で、空の up / down ファイルを作る。
func createMigration(name string) error {
	if !migrationName.MatchString(name) {
		return fmt.Errorf("name must be snake_case (a-z, 0-9, _): %q", name)
	}
	dir := "migrations"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	versions := lo.FilterMap(entries, func(e os.DirEntry, _ int) (int, bool) {
		var v int
		n, ok := strings.CutSuffix(e.Name(), ".up.sql")
		if !ok {
			return 0, false
		}
		_, err := fmt.Sscanf(n, "%d_", &v)
		return v, err == nil
	})
	next := lo.Max(versions) + 1
	for _, suffix := range []string{"up", "down"} {
		path := filepath.Join(dir, fmt.Sprintf("%06d_%s.%s.sql", next, name, suffix))
		if err := os.WriteFile(path, []byte("-- "+name+" ("+suffix+")\n"), 0o644); err != nil {
			return err
		}
		fmt.Println("created", path)
	}
	return nil
}
