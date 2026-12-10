package migration

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
)

func TestConfigureAppMigrations(t *testing.T) {
	previous := appMigrations
	t.Cleanup(func() { appMigrations = previous })
	source := fstest.MapFS{
		"000001_example.sql": {Data: []byte("CREATE TABLE example_item (id int);")},
	}
	if err := ConfigureAppMigrations(source); err != nil {
		t.Fatal(err)
	}
	if len(appMigrations) != 1 || appMigrations[0].Version != "000001" {
		t.Fatalf("unexpected business migrations: %+v", appMigrations)
	}
	if err := ConfigureAppMigrations(fstest.MapFS{}); err == nil {
		t.Fatal("accepted empty migration source")
	}
	if err := ConfigureAppMigrations(nil); err != nil || len(appMigrations) != 0 {
		t.Fatal("could not clear business migrations")
	}
}

func TestMySQLAppMigrationsSeparateHistory(t *testing.T) {
	db := mysqltest.New(t)
	ctx := t.Context()
	previous := appMigrations
	t.Cleanup(func() { appMigrations = previous })
	source := fstest.MapFS{
		"000001_example.sql": {Data: []byte("CREATE TABLE example_item (id int);")},
	}
	if err := ConfigureAppMigrations(source); err != nil {
		t.Fatal(err)
	}
	if err := MigrateApp(ctx, db); err == nil {
		t.Fatal("business migration accepted before system migration")
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := MigrateApp(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{systemHistoryName, appHistoryName} {
		var applied int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE version='000001' AND state='applied'").Scan(&applied); err != nil || applied != 1 {
			t.Fatalf("history %s: %d, %v", table, applied, err)
		}
	}
	statuses, err := AppMigrationStatuses(ctx, db)
	if err != nil || len(statuses) != 1 || statuses[0].State != "applied" {
		t.Fatalf("business status: %+v, %v", statuses, err)
	}
	source["000001_example.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE example_item (id bigint);")}
	if err := ConfigureAppMigrations(source); err != nil {
		t.Fatal(err)
	}
	if err := MigrateApp(ctx, db); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("changed business checksum not detected: %v", err)
	}
	if _, err := MigrationStatuses(ctx, db); err != nil {
		t.Fatalf("business history affected system history: %v", err)
	}
}
