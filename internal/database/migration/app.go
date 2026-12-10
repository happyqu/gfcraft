package migration

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/happyqu/gfcraft/internal/database/deploylock"
)

// 业务项目的迁移在启动前装配，与框架迁移各自维护版本和校验记录。
var appMigrations []Migration

func ConfigureAppMigrations(source fs.FS) error {
	if source == nil {
		appMigrations = nil
		return nil
	}
	all, err := LoadMigrations(source)
	if err != nil {
		return fmt.Errorf("business migrations: %w", err)
	}
	appMigrations = all
	return nil
}

func MigrateApp(ctx context.Context, db *sql.DB) error {
	if len(appMigrations) == 0 {
		return fmt.Errorf("no business migrations configured")
	}
	return deploylock.WithLock(ctx, db, func(conn *sql.Conn) error {
		if err := RequireReady(ctx, conn); err != nil {
			return err
		}
		return applyHistory(ctx, conn, appMigrations, appHistoryName)
	})
}

func AppMigrationStatuses(ctx context.Context, db *sql.DB) ([]MigrationStatus, error) {
	if len(appMigrations) == 0 {
		return nil, fmt.Errorf("no business migrations configured")
	}
	return historyStatuses(ctx, db, appMigrations, appHistoryName)
}
