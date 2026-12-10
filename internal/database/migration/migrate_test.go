package migration

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/happyqu/gfcraft/manifest/migrations"
)

func TestSQLStatements(t *testing.T) {
	sql := "-- comment;\nCREATE TABLE a (v varchar(10) COMMENT 'a;it''s'); /* ; */ INSERT INTO a VALUES ('x;\\'y'); # ignored;\nSELECT `semi;colon`;"
	stmts, err := SplitSQL(sql)
	if err != nil || len(stmts) != 3 {
		t.Fatalf("split: %v %v", stmts, err)
	}
	for _, bad := range []string{"SELECT 'unclosed", "/* unclosed", "/*! DROP TABLE a */;", "DELIMITER $$"} {
		if _, err := SplitSQL(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestMigrationChecksumsAndHistory(t *testing.T) {
	file := func(s string) fstest.MapFS { return fstest.MapFS{"000001_base.sql": {Data: []byte(s)}} }
	lf, err := LoadMigrations(file("CREATE TABLE a (id int);\n"))
	if err != nil {
		t.Fatal(err)
	}
	crlf, _ := LoadMigrations(file("CREATE TABLE a (id int);\r\n"))
	if lf[0].Checksum != crlf[0].Checksum {
		t.Fatal("platform dependent checksum")
	}
	record := migrationRecord{Name: lf[0].Name, Checksum: lf[0].Checksum, State: "applied"}
	if err := validateHistory(lf, map[string]migrationRecord{"000001": record}); err != nil {
		t.Fatal(err)
	}
	record.Checksum = "changed"
	if err := validateHistory(lf, map[string]migrationRecord{"000001": record}); err == nil {
		t.Fatal("accepted altered migration")
	}
	if err := validateHistory(lf, map[string]migrationRecord{"999999": record}); err == nil {
		t.Fatal("accepted unknown migration")
	}
	second := lf[0]
	second.Version = "000002"
	record.Name = second.Name
	record.Checksum = second.Checksum
	if err := validateHistory(append(lf, second), map[string]migrationRecord{"000002": record}); err == nil {
		t.Fatal("accepted migration gap")
	}
	if _, err := LoadMigrations(fstest.MapFS{"000001_a.sql": {Data: []byte("SELECT 1;")}, "000001_b.sql": {Data: []byte("SELECT 1;")}}); err == nil {
		t.Fatal("accepted duplicate version")
	}
}

func TestBaselineContainsOnlySchema(t *testing.T) {
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	if len(all[0].Statements) != 14 {
		t.Fatalf("unexpected system baseline statement count: %d", len(all[0].Statements))
	}
	tables := 0
	for _, stmt := range all[0].Statements {
		if trigger, ok := createdTrigger(stmt); ok {
			if trigger != "trg_sys_schedule_task_limit_reset" {
				t.Fatalf("unexpected baseline trigger: %s", trigger)
			}
			continue
		}
		name, err := createdTable(stmt)
		if err != nil || name == "test_models" || name == "admin_operation_log" || strings.Contains(stmt, "AUTO_INCREMENT =") {
			t.Fatalf("unclean baseline: %s %v", name, err)
		}
		tables++
	}
	if tables != 13 {
		t.Fatalf("unexpected system table count: %d", tables)
	}
}
