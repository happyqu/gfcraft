package migration

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/happyqu/gfcraft/internal/database/deploylock"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

func Migrate(ctx context.Context, db *sql.DB) error {
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		return err
	}
	return deploylock.WithLock(ctx, db, func(conn *sql.Conn) error { return applyMigrations(ctx, conn, all) })
}

func applyMigrations(ctx context.Context, conn *sql.Conn, all []Migration) error {
	return applyHistory(ctx, conn, all, systemHistoryName)
}

// applyHistory 仅使用框架预定义的两种迁移记录表。
func applyHistory(ctx context.Context, conn *sql.Conn, all []Migration, table string) error {
	records, err := readNamedHistory(ctx, conn, table)
	if err != nil {
		return err
	}
	if err = validateHistory(all, records); err != nil {
		return err
	}
	for version, r := range records {
		if r.State == "dirty" {
			return fmt.Errorf("migration %s is dirty at statement %d; inspect and repair before retrying (MySQL DDL is not rolled back)", version, r.Index)
		}
	}
	if table == systemHistoryName && len(records) == 0 {
		for _, stmt := range all[0].Statements {
			if _, ok := createdTrigger(stmt); ok {
				continue
			}
			table, err := createdTable(stmt)
			if err != nil {
				return err
			}
			var n int
			if err = conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?", table).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("existing table %s found; run migrate:baseline first", table)
			}
		}
	}
	if _, err = conn.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS "+table+historyColumns); err != nil {
		return err
	}
	for _, m := range all {
		if _, ok := records[m.Version]; ok {
			continue
		}
		if _, err = conn.ExecContext(ctx, "INSERT INTO "+table+"(version,name,checksum,state) VALUES(?,?,?,\x27dirty\x27)", m.Version, m.Name, m.Checksum); err != nil {
			return err
		}
		for i, stmt := range m.Statements {
			if _, err = conn.ExecContext(ctx, "UPDATE "+table+" SET statement_index=? WHERE version=?", i+1, m.Version); err != nil {
				return err
			}
			if _, err = conn.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("migration %s failed at statement %d (dirty, inspect before retry): %w", m.Name, i+1, err)
			}
		}
		if _, err = conn.ExecContext(ctx, "UPDATE "+table+" SET state=\x27applied\x27,applied_at=UTC_TIMESTAMP() WHERE version=?", m.Version); err != nil {
			return err
		}
	}
	return nil
}
