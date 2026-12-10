// Package migration manages explicit versioned database schema changes.
package migration

const (
	systemHistoryName = "sys_schema_migration"
	appHistoryName = "app_schema_migration"
	historyTable = "CREATE TABLE IF NOT EXISTS " + systemHistoryName + historyColumns
	historyColumns = ` (
 version varchar(6) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
 name varchar(191) NOT NULL,
 checksum char(64) NOT NULL,
 state varchar(20) NOT NULL,
 statement_index int NOT NULL DEFAULT 0,
 applied_at datetime NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
)

type Migration struct {
	Version, Name, Checksum string
	Statements              []string
}

type MigrationStatus struct {
	Version, Name, State string
	StatementIndex       int
}

type migrationRecord struct {
	Name, Checksum, State string
	Index                 int
}
