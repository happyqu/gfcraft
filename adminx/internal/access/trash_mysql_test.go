//go:build integration

package access_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
)

func TestMySQLTrashRestoreAndForceDelete(t *testing.T) {
	db := mysqltest.NewDB(t, "ADMINX_MYSQL_TEST_DSN")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := db.Exec(ctx, "CREATE TABLE items (id INT PRIMARY KEY, tenant_id INT NOT NULL, deleted_at DATETIME NULL) ENGINE=InnoDB"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO items VALUES (1,42,NOW()),(2,43,NOW()),(3,42,NULL),(4,42,NOW()),(5,42,NOW())"); err != nil {
		t.Fatal(err)
	}
	page := &trashPage{
		BasePage: pageconfig.NewBasePage("item").WithDao(&trashDAO{db: db}),
		grid:     pageconfig.NewGrid().WithTrashed().WithRestore().WithForceDelete(),
	}
	// 每个并发请求独立持有权限上下文。
	request := func() context.Context {
		return access.WithTestAuthorizer(ctx, func(string) bool { return true }, nil)
	}
	for _, id := range []int{2, 3} {
		if _, err := engine.ForceDeleteRecord(request(), page, id); err == nil {
			t.Fatalf("deleted protected item %d", id)
		}
	}
	if _, err := engine.RestoreRecord(request(), page, 4); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.ForceDeleteRecord(request(), page, 5); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	restored := make(chan error, 1)
	go func() {
		<-start
		_, err := engine.RestoreRecord(request(), page, 1)
		restored <- err
	}()
	close(start)
	_, deleteErr := engine.ForceDeleteRecord(request(), page, 1)
	restoreErr := <-restored
	if (restoreErr == nil) == (deleteErr == nil) {
		t.Fatalf("expected one winner: restore=%v delete=%v", restoreErr, deleteErr)
	}
	for _, err := range []error{restoreErr, deleteErr} {
		if err != nil && !strings.Contains(err.Error(), "记录不存在或已恢复") {
			t.Fatal(err)
		}
	}
	rows, err := db.GetAll(ctx, "SELECT id, deleted_at FROM items ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]bool{2: true, 3: false, 4: false}
	if restoreErr == nil {
		want[1] = false
	}
	for _, row := range rows {
		id := row["id"].Int()
		if deleted, ok := want[id]; !ok || deleted != !row["deleted_at"].IsNil() {
			t.Fatalf("unexpected row: %v", row)
		}
		delete(want, id)
	}
	if len(want) != 0 {
		t.Fatalf("missing records: %v", want)
	}
}
