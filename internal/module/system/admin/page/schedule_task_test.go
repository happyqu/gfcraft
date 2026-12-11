package page

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

func TestScheduleTaskSavingResetsBudgetInTransaction(t *testing.T) {
	pool := mysqltest.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cfg, err := mysqltest.ParseConfig(os.Getenv("GFCRAFT_BOOTSTRAP_TEST_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&cfg.Name); err != nil {
		t.Fatal(err)
	}
	db, err := gdb.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(context.Background())
	schema, err := migration.LoadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range schema[0].Statements {
		if strings.HasPrefix(statement, "CREATE TABLE `sys_schedule_task`") {
			if _, err := pool.ExecContext(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	result, err := pool.ExecContext(ctx, "INSERT INTO sys_schedule_task (code, cron, mode, limited_run_count, envs) VALUES ('test.task', '0 * * * * *', 'once', 1, 'prod')")
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	other, err := pool.ExecContext(ctx, "INSERT INTO sys_schedule_task (code, cron, mode, limited_run_count, envs) VALUES ('test.other', '0 * * * * *', 'once', 1, 'dev')")
	if err != nil {
		t.Fatal(err)
	}
	otherID, err := other.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	save := NewScheduleTaskPage().Hooks().SavingHook
	checkBudget := func(taskID int64, generation, count int) {
		t.Helper()
		var gotGeneration, gotCount int
		err := pool.QueryRowContext(ctx, "SELECT limited_run_generation, limited_run_count FROM sys_schedule_task WHERE id = ?", taskID).
			Scan(&gotGeneration, &gotCount)
		if err != nil || gotGeneration != generation || gotCount != count {
			t.Fatalf("task %d: generation=%d count=%d, want %d/%d, err=%v", taskID, gotGeneration, gotCount, generation, count, err)
		}
	}
	rollback := errors.New("simulate save failure")
	for _, tc := range []struct {
		data              adminx.FormData
		writeError        error
		generation, count int
	}{
		{adminx.FormData{"remark": "updated"}, nil, 1, 1},
		{adminx.FormData{"cron": "0 * * * * *", "mode": "once", "envs": "prod", "enabled": 1}, nil, 1, 1},
		{adminx.FormData{"envs": "PROD"}, rollback, 1, 1},
		{adminx.FormData{"envs": "PROD"}, nil, 2, 0},
		{adminx.FormData{"envs": "PROD", "enabled": 0}, nil, 3, 0},
	} {
		err := db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			data := adminx.FormData{"id": int(id)}
			for key, value := range tc.data {
				data[key] = value
			}
			if _, err := save(ctx, tx, data); err != nil {
				return err
			}
			if _, err := tx.Model("sys_schedule_task").WherePri(id).Data(map[string]any(tc.data)).Update(); err != nil {
				return err
			}
			return tc.writeError
		})
		if !errors.Is(err, tc.writeError) {
			t.Fatalf("save returned %v, want %v", err, tc.writeError)
		}
		checkBudget(id, tc.generation, tc.count)
		checkBudget(otherID, 1, 1)
	}
}
