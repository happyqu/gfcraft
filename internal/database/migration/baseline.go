package migration

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/happyqu/gfcraft/internal/database/deploylock"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

var tablePattern = regexp.MustCompile("(?i)^CREATE TABLE\\s+`?([a-zA-Z0-9_]+)`?\\s*\\(")
var triggerPattern = regexp.MustCompile("(?i)^CREATE\\s+TRIGGER\\s+`?([a-zA-Z0-9_]+)`?\\b")

func createdTable(stmt string) (string, error) {
	m := tablePattern.FindStringSubmatch(stmt)
	if m == nil {
		return "", fmt.Errorf("baseline must contain only CREATE TABLE or CREATE TRIGGER statements")
	}
	return m[1], nil
}

func createdTrigger(stmt string) (string, bool) {
	m := triggerPattern.FindStringSubmatch(stmt)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// Baseline 通过临时参考表核对已有表的字段和索引。
// 不改动已有表和数据，只登记第一条基线迁移。
func Baseline(ctx context.Context, db *sql.DB) error {
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		return err
	}
	return deploylock.WithLock(ctx, db, func(conn *sql.Conn) error {
		records, err := readHistory(ctx, conn)
		if err != nil {
			return err
		}
		if err = validateHistory(all, records); err != nil {
			return err
		}
		if len(records) > 0 {
			return fmt.Errorf("migration history already exists; use migrate:status / migrate:up")
		}
		for _, stmt := range all[0].Statements {
			if trigger, ok := createdTrigger(stmt); ok {
				var n int
				if err = conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA=DATABASE() AND TRIGGER_NAME=?", trigger).Scan(&n); err != nil {
					return err
				}
				if n != 1 {
					return fmt.Errorf("baseline: missing trigger %s", trigger)
				}
				continue
			}
			table, err := createdTable(stmt)
			if err != nil {
				return err
			}
			reference := "_gfc_baseline_" + table
			definition := tablePattern.ReplaceAllString(stmt, "CREATE TEMPORARY TABLE `"+reference+"` (")
			if _, err = conn.ExecContext(ctx, definition); err != nil {
				return err
			}
			err = compareTable(ctx, conn, table, reference)
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, dropErr := conn.ExecContext(cleanup, "DROP TEMPORARY TABLE `"+reference+"`")
			cancel()
			if err != nil {
				return err
			}
			if dropErr != nil {
				return dropErr
			}
		}
		if _, err = conn.ExecContext(ctx, historyTable); err != nil {
			return err
		}
		m := all[0]
		_, err = conn.ExecContext(ctx, `INSERT INTO sys_schema_migration(version,name,checksum,state,applied_at) VALUES(?,?,?,'applied',UTC_TIMESTAMP())`, m.Version, m.Name, m.Checksum)
		return err
	})
}

func queryMaps(ctx context.Context, conn *sql.Conn, query string) ([]map[string]string, error) {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var result []map[string]string
	for rows.Next() {
		values := make([]sql.NullString, len(names))
		args := make([]any, len(names))
		for i := range values {
			args[i] = &values[i]
		}
		if err = rows.Scan(args...); err != nil {
			return nil, err
		}
		row := map[string]string{}
		for i, name := range names {
			if values[i].Valid {
				row[name] = values[i].String
			} else {
				row[name] = "<NULL>"
			}
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func compareTable(ctx context.Context, conn *sql.Conn, table, reference string) error {
	var engine string
	if err := conn.QueryRowContext(ctx, "SELECT ENGINE FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?", table).Scan(&engine); err != nil {
		return fmt.Errorf("baseline %s: %w", table, err)
	}
	if !strings.EqualFold(engine, "InnoDB") {
		return fmt.Errorf("baseline %s: expected transactional InnoDB engine, found %s", table, engine)
	}
	for _, check := range []struct {
		clause, key string
		fields      []string
	}{
		{"COLUMNS", "Field", []string{"Type", "Null", "Default", "Extra", "Collation"}},
		{"INDEX", "Key_name", []string{"Non_unique", "Column_name", "Sub_part", "Index_type"}},
	} {
		clause := check.clause
		if clause == "COLUMNS" {
			clause = "FULL COLUMNS"
		}
		expected, err := queryMaps(ctx, conn, "SHOW "+clause+" FROM `"+reference+"`")
		if err != nil {
			return err
		}
		actual, err := queryMaps(ctx, conn, "SHOW "+clause+" FROM `"+table+"`")
		if err != nil {
			return fmt.Errorf("baseline %s: %w", table, err)
		}
		available := map[string]map[string]string{}
		expectedIndexParts := map[string]int{}
		actualIndexParts := map[string]int{}
		key := func(row map[string]string) string {
			k := row[check.key]
			if check.clause == "INDEX" {
				k += "/" + row["Seq_in_index"]
			}
			return k
		}
		for _, row := range actual {
			available[key(row)] = row
			actualIndexParts[row[check.key]]++
		}
		for _, want := range expected {
			expectedIndexParts[want[check.key]]++
			got, ok := available[key(want)]
			if !ok {
				return fmt.Errorf("baseline %s: missing %s %s", table, check.clause, key(want))
			}
			for _, field := range check.fields {
				if field == "Extra" && comparableColumnExtra(want) == comparableColumnExtra(got) {
					continue
				}
				if want[field] != got[field] {
					return fmt.Errorf("baseline %s.%s: %s differs (expected %s, found %s)", table, key(want), field, want[field], got[field])
				}
			}
		}
		if check.clause == "INDEX" {
			for name, parts := range expectedIndexParts {
				if actualIndexParts[name] != parts {
					return fmt.Errorf("baseline %s: index %s has unexpected columns", table, name)
				}
			}
		}
	}
	return nil
}

func comparableColumnExtra(column map[string]string) string {
	extra := column["Extra"]
	// MySQL 8.4 的临时表省略时间默认值的 DEFAULT_GENERATED 标记，
	// 但仍报告默认值与 ON UPDATE。只忽略该标记，不忽略其他属性。
	typ := column["Type"]
	if (strings.HasPrefix(typ, "datetime") || strings.HasPrefix(typ, "timestamp")) &&
		strings.HasPrefix(column["Default"], "CURRENT_TIMESTAMP") {
		extra = strings.TrimSpace(strings.TrimPrefix(extra, "DEFAULT_GENERATED"))
	}
	if extra == "<NULL>" || extra == "NULL" {
		return ""
	}
	return extra
}
