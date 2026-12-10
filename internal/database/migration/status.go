package migration

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/happyqu/gfcraft/manifest/migrations"
)

func readHistory(ctx context.Context, conn *sql.Conn) (map[string]migrationRecord, error) {
	return readNamedHistory(ctx, conn, systemHistoryName)
}

func readNamedHistory(ctx context.Context, conn *sql.Conn, table string) (map[string]migrationRecord, error) {
	var exists int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?`, table).Scan(&exists); err != nil {
		return nil, err
	}
	result := map[string]migrationRecord{}
	if exists == 0 {
		return result, nil
	}
	rows, err := conn.QueryContext(ctx, "SELECT version,name,checksum,state,statement_index FROM "+table+" ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var version string
		var r migrationRecord
		if err = rows.Scan(&version, &r.Name, &r.Checksum, &r.State, &r.Index); err != nil {
			return nil, err
		}
		result[version] = r
	}
	return result, rows.Err()
}

func validateHistory(all []Migration, records map[string]migrationRecord) error {
	known := map[string]bool{}
	pending := false
	for _, m := range all {
		known[m.Version] = true
		r, ok := records[m.Version]
		if !ok {
			pending = true
			continue
		}
		if pending {
			return fmt.Errorf("migration history has a gap before %s", m.Name)
		}
		if r.Name != m.Name || r.Checksum != m.Checksum {
			return fmt.Errorf("migration %s changed after registration; restore the original file", m.Name)
		}
		if r.State != "applied" && r.State != "dirty" {
			return fmt.Errorf("unknown migration state for %s: %s", m.Name, r.State)
		}
	}
	for version := range records {
		if !known[version] {
			return fmt.Errorf("database contains unknown migration %s; use the matching/newer binary", version)
		}
	}
	return nil
}

func MigrationStatuses(ctx context.Context, db *sql.DB) ([]MigrationStatus, error) {
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		return nil, err
	}
	return historyStatuses(ctx, db, all, systemHistoryName)
}

func historyStatuses(ctx context.Context, db *sql.DB, all []Migration, table string) ([]MigrationStatus, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	records, err := readNamedHistory(ctx, conn, table)
	if err != nil {
		return nil, err
	}
	if err = validateHistory(all, records); err != nil {
		return nil, err
	}
	var result []MigrationStatus
	for _, m := range all {
		r, ok := records[m.Version]
		if !ok {
			r.State = "pending"
		}
		result = append(result, MigrationStatus{m.Version, m.Name, r.State, r.Index})
	}
	return result, nil
}
