package migration

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCreateMigrationStartsAtOne(t *testing.T) {
	dir := t.TempDir()

	result, err := CreateMigration(CreateOptions{Dir: dir, Name: "create_order_table"})
	if err != nil {
		t.Fatalf("CreateMigration: %v", err)
	}
	if result.Version != "000001" {
		t.Fatalf("version = %q, want 000001", result.Version)
	}
	if result.FileName != "000001_create_order_table.sql" {
		t.Fatalf("filename = %q", result.FileName)
	}
	if _, err = os.Stat(result.FilePath); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}

func TestCreateMigrationIncrementsHighestVersion(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"000001_first.sql", "000007_seventh.sql", "000003_third.sql"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("SELECT 1;\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	result, err := CreateMigration(CreateOptions{Dir: dir, Name: "next_step"})
	if err != nil {
		t.Fatalf("CreateMigration: %v", err)
	}
	// 取最大值加一，而不是数量加一。
	if result.Version != "000008" {
		t.Fatalf("version = %q, want 000008", result.Version)
	}
}

func TestCreateMigrationCreatesMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "migrations")

	result, err := CreateMigration(CreateOptions{Dir: dir, Name: "init"})
	if err != nil {
		t.Fatalf("CreateMigration: %v", err)
	}
	if _, err = os.Stat(result.FilePath); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}

func TestCreateMigrationRejectsUnrecognizedName(t *testing.T) {
	for _, name := range []string{"CreateOrder", "create-order", "create order", "create__order", "_lead", "trail_", ""} {
		if _, err := CreateMigration(CreateOptions{Dir: t.TempDir(), Name: name}); err == nil {
			t.Fatalf("name %q should be rejected", name)
		}
	}
}

func TestCreateMigrationRejectsInvalidExistingFile(t *testing.T) {
	dir := t.TempDir()
	// 存在无法识别的 SQL 文件时宁可报错，也不要跳号产生乱序。
	if err := os.WriteFile(filepath.Join(dir, "readme.sql"), []byte("SELECT 1;"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateMigration(CreateOptions{Dir: dir, Name: "next"}); err == nil {
		t.Fatal("expected error for unrecognized migration file")
	}
}

func TestCreateMigrationBodyIsLoadable(t *testing.T) {
	dir := t.TempDir()
	result, err := CreateMigration(CreateOptions{Dir: dir, Name: "create_table"})
	if err != nil {
		t.Fatalf("CreateMigration: %v", err)
	}

	migrations, err := LoadMigrations(os.DirFS(dir))
	if err != nil {
		t.Fatalf("created migration must be loadable: %v", err)
	}
	if len(migrations) != 1 || migrations[0].Name != result.FileName {
		t.Fatalf("unexpected migrations: %+v", migrations)
	}
	if len(migrations[0].Statements) == 0 {
		t.Fatal("created migration must contain at least one statement")
	}
}

func TestCreateMigrationRoundTripOrdered(t *testing.T) {
	dir := t.TempDir()
	if _, err := CreateMigration(CreateOptions{Dir: dir, Name: "first", Body: "CREATE TABLE a (id int);"}); err != nil {
		t.Fatal(err)
	}
	second, err := CreateMigration(CreateOptions{Dir: dir, Name: "second", Body: "CREATE TABLE b (id int);"})
	if err != nil {
		t.Fatal(err)
	}
	if second.Version != "000002" {
		t.Fatalf("second version = %q, want 000002", second.Version)
	}

	loaded, err := LoadMigrations(os.DirFS(dir))
	if err != nil {
		t.Fatalf("LoadMigrations: %v", err)
	}
	if len(loaded) != 2 || !strings.HasPrefix(loaded[1].Name, "000002_") {
		t.Fatalf("unexpected loaded migrations: %+v", loaded)
	}
}

// TestCreateMigrationConcurrentUsesDistinctVersions 并发创建必须得到互不相同的版本号，
// 且不残留锁文件。这是目录锁的核心回归点。
func TestCreateMigrationConcurrentUsesDistinctVersions(t *testing.T) {
	dir := t.TempDir()
	const workers = 16

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		versions []string
		failures []error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			name := "concurrent_" + strings.Repeat("a", index+1)
			result, err := CreateMigration(CreateOptions{Dir: dir, Name: name})
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failures = append(failures, err)
				return
			}
			versions = append(versions, result.Version)
		}(i)
	}
	wg.Wait()

	if len(failures) > 0 {
		t.Fatalf("concurrent creations failed: %v", failures)
	}

	// 成功的版本号必须唯一且连续。
	sort.Strings(versions)
	for index, version := range versions {
		want := fmt.Sprintf("%06d", index+1)
		if version != want {
			t.Fatalf("versions = %v, index %d want %s", versions, index, want)
		}
	}

	// 磁盘上的实际文件必须与返回值一致，且没有锁文件残留。
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	onDisk := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), lockSuffix) {
			t.Fatalf("lock file was left behind: %s", entry.Name())
		}
		if migrationName.FindStringSubmatch(entry.Name()) == nil {
			t.Fatalf("unexpected file %s", entry.Name())
		}
		onDisk++
	}
	if onDisk != workers {
		t.Fatalf("files on disk = %d, want %d", onDisk, workers)
	}
}

func TestNextVersionExhausted(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "999999_last.sql"), []byte("SELECT 1;"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateMigration(CreateOptions{Dir: dir, Name: "overflow"}); err == nil {
		t.Fatal("expected version exhaustion error")
	}
}

// TestCreateMigrationRemovesStaleLock 上次异常退出残留的锁不应永久阻塞后续创建。
func TestCreateMigrationRemovesStaleLock(t *testing.T) {
	dir := t.TempDir()
	lockPath := filepath.Join(dir, lockSuffix)
	if err := os.WriteFile(lockPath, []byte("stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 把修改时间提前到超过阈值，模拟进程异常退出留下的锁。
	stale := time.Now().Add(-2 * staleLockAge)
	if err := os.Chtimes(lockPath, stale, stale); err != nil {
		t.Fatal(err)
	}

	if _, err := CreateMigration(CreateOptions{Dir: dir, Name: "after_stale"}); err != nil {
		t.Fatalf("stale lock must not block creation: %v", err)
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Fatal("lock file should be removed after creation")
	}
}
