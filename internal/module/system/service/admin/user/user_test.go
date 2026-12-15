package user

import (
	"os"
	"slices"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/happyqu/gfcraft/internal/testutil/mysqltest"
)

func TestListRoleIDs(t *testing.T) {
	if rows, err := listRoleIDs(t.Context(), nil); err != nil || rows != nil {
		t.Fatalf("empty page = %v, %v", rows, err)
	}

	db := mysqltest.New(t)
	if _, err := db.Exec(`CREATE TABLE sys_user_role (
		id INT PRIMARY KEY, user_id INT NOT NULL, role_id INT NOT NULL, deleted_at DATETIME NULL
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sys_user_role VALUES
		(1, 1, 9, NULL), (2, 1, 7, NULL), (3, 1, 8, NOW()), (4, 2, 4, NULL)`); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := db.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	config, err := mysqltest.ParseConfig(os.Getenv("GFCRAFT_BOOTSTRAP_TEST_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	config.Name = name
	previous := gdb.GetAllConfig()
	if err := gdb.SetConfig(gdb.Config{"default": {config}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gdb.SetConfig(previous) })

	got, err := listRoleIDs(t.Context(), []int{1, 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !slices.Equal(got[1], []int{9, 7}) || got[3] != nil {
		t.Fatalf("parsed role IDs = %v", got)
	}
}
