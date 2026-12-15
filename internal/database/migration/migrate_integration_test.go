package migration

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/internal/database/deploylock"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

func count(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMySQLBaselinePreservesDataAndChecksSchema(t *testing.T) {
	db := mysqltest.New(t)
	ctx := context.Background()
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range all[0].Statements {
		if _, err = db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec("INSERT INTO sys_user(username,password) VALUES('existing','unchanged-hash')"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("ALTER TABLE sys_user MODIFY username varchar(60) NOT NULL"); err != nil {
		t.Fatal(err)
	}
	if err = Baseline(ctx, db); err == nil || !strings.Contains(err.Error(), "username") {
		t.Fatalf("accepted incompatible schema: %v", err)
	}
	if _, err = db.Exec("ALTER TABLE sys_user MODIFY username varchar(50) NOT NULL"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("ALTER TABLE sys_login_ip_rule MODIFY updated_at datetime NULL DEFAULT CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	if err = Baseline(ctx, db); err == nil || !strings.Contains(err.Error(), "sys_login_ip_rule.updated_at") {
		t.Fatalf("accepted missing ON UPDATE: %v", err)
	}
	if _, err = db.Exec("ALTER TABLE sys_login_ip_rule MODIFY updated_at datetime NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("ALTER TABLE sys_user DROP INDEX uniq_username, ADD UNIQUE INDEX uniq_username(username,id)"); err != nil {
		t.Fatal(err)
	}
	if err = Baseline(ctx, db); err == nil {
		t.Fatal("接受了被扩展而失去原唯一约束的索引")
	}
	if _, err = db.Exec("ALTER TABLE sys_user DROP INDEX uniq_username, ADD UNIQUE INDEX uniq_username(username)"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("ALTER TABLE sys_user ENGINE=MyISAM"); err != nil {
		t.Fatal(err)
	}
	if err = Baseline(ctx, db); err == nil {
		t.Fatal("接受了不支持事务的表引擎")
	}
	if _, err = db.Exec("ALTER TABLE sys_user ENGINE=InnoDB, ADD COLUMN upgrade_marker int NULL, ADD KEY idx_upgrade_marker(upgrade_marker)"); err != nil {
		t.Fatal(err)
	}
	if err = Baseline(ctx, db); err != nil {
		t.Fatal(err)
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_schema_migration") != 1 {
		t.Fatal("baseline skipped incremental migration")
	}
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if got := count(t, db, "SELECT COUNT(*) FROM sys_schema_migration WHERE state='applied'"); got != len(all) {
		t.Fatalf("applied migrations=%d want=%d", got, len(all))
	}
	if count(t, db, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='sys_schedule_request' AND column_name='heartbeat_at'") != 1 {
		t.Fatal("missing request heartbeat")
	}
	if count(t, db, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='sys_schedule_task' AND column_name IN ('limited_run_count', 'limited_run_generation')") != 2 {
		t.Fatal("missing limited run budget")
	}
	if count(t, db, "SELECT COUNT(*) FROM sys_user WHERE username='existing' AND password='unchanged-hash'") != 1 {
		t.Fatal("existing data changed")
	}
	if err = Baseline(ctx, db); err == nil {
		t.Fatal("baseline allowed initialized history")
	}
}

func TestMySQLDeploymentLockAndDirtyFailure(t *testing.T) {
	db := mysqltest.New(t)
	ctx := context.Background()
	if err := deploylock.WithLock(ctx, db, func(_ *sql.Conn) error {
		if err := deploylock.WithLock(ctx, db, func(_ *sql.Conn) error { return nil }); err == nil {
			t.Fatal("concurrent operation acquired deployment lock")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	// 先执行真实迁移，再使用一个不会与已登记版本冲突的故障探针。
	version := "999999"
	all = append(all, Migration{Version: version, Name: version + "_failure.sql", Checksum: "test", Statements: []string{"CREATE TABLE failure_probe (id int)", "ALTER TABLE nonexistent_probe ADD value int"}})
	if err = deploylock.WithLock(ctx, db, func(conn *sql.Conn) error { return applyMigrations(ctx, conn, all) }); err == nil {
		t.Fatal("expected migration failure")
	}
	if count(t, db, fmt.Sprintf("SELECT statement_index FROM sys_schema_migration WHERE version='%s' AND state='dirty'", version)) != 2 {
		t.Fatal("failure location not persisted")
	}
	if count(t, db, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='failure_probe'") != 1 {
		t.Fatal("DDL unexpectedly rolled back")
	}
	if err = deploylock.WithLock(ctx, db, func(conn *sql.Conn) error { return applyMigrations(ctx, conn, all) }); err == nil || !strings.Contains(err.Error(), "dirty") {
		t.Fatalf("dirty migration retried: %v", err)
	}
	if _, err = db.Exec("UPDATE sys_schema_migration SET checksum='tampered' WHERE version='000001'"); err != nil {
		t.Fatal(err)
	}
	if _, err = MigrationStatuses(ctx, db); err == nil || !strings.Contains(err.Error(), "000001_system_schema.sql changed") {
		t.Fatalf("modified checksum not detected: %v", err)
	}
}

func TestMySQLExistingSchemaRequiresBaseline(t *testing.T) {
	db := mysqltest.New(t)
	ctx := context.Background()
	if _, err := db.Exec("CREATE TABLE sys_user (id int)"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err == nil || !strings.Contains(err.Error(), "baseline") {
		t.Fatalf("existing schema accepted: %v", err)
	}
}
