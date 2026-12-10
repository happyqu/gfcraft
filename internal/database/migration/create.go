package migration

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// 迁移文件名必须满足：六位版本号 + 小写下划线名称。
var newMigrationName = regexp.MustCompile(`^[a-z0-9]+(?:_[a-z0-9]+)*$`)

// ErrMigrationExists 表示目标版本号的文件已存在。
var ErrMigrationExists = errors.New("migration already exists")

// lockSuffix 是创建迁移时使用的互斥文件名，本身不会被当成迁移加载。
const lockSuffix = ".migrate-create.lock"

// CreateOptions 描述一次迁移文件创建请求。
type CreateOptions struct {
	// Dir 迁移目录，不存在时会自动创建。
	Dir string
	// Name 迁移名称，写进文件名的描述部分，例如 create_order_table。
	Name string
	// Body SQL 内容。为空时写入注释模板，避免产出无法解析的空迁移。
	Body string
}

// CreateResult 返回创建结果，FilePath 为写入的完整路径。
type CreateResult struct {
	Version  string
	FileName string
	FilePath string
}

// CreateMigration 在 Dir 下创建下一个版本号的迁移文件。
//
// 版本号取自目录内已有迁移的最大值加一，而非当前时间，因此与
// LoadMigrations 的排序语义保持一致；目录里存在无法识别的 SQL 文件时
// 直接报错，避免跳号造成难以察觉的乱序。
//
// "读取最大版本号" 与 "写文件" 之间存在竞态窗口，多个进程/协程同时创建会
// 算出相同版本号。这里通过目录内互斥锁把整段过程串行化，并用 O_EXCL 兜底。
func CreateMigration(options CreateOptions) (CreateResult, error) {
	dir := strings.TrimSpace(options.Dir)
	if dir == "" {
		return CreateResult{}, errors.New("migration dir is required")
	}
	name := strings.TrimSpace(options.Name)
	if !newMigrationName.MatchString(name) {
		return CreateResult{}, fmt.Errorf("invalid migration name %q: use lower-case letters, digits and underscores", options.Name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return CreateResult{}, fmt.Errorf("create migration dir: %w", err)
	}

	release, err := acquireCreateLock(dir)
	if err != nil {
		return CreateResult{}, err
	}
	defer release()

	version, err := nextVersion(dir)
	if err != nil {
		return CreateResult{}, err
	}

	fileName := version + "_" + name + ".sql"
	filePath := filepath.Join(dir, fileName)

	body := options.Body
	if strings.TrimSpace(body) == "" {
		body = defaultMigrationBody(name)
	}

	file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return CreateResult{}, fmt.Errorf("%w: %s", ErrMigrationExists, filePath)
		}
		return CreateResult{}, fmt.Errorf("create migration file: %w", err)
	}
	defer file.Close()

	if _, err = file.WriteString(body); err != nil {
		return CreateResult{}, fmt.Errorf("write migration file: %w", err)
	}
	return CreateResult{Version: version, FileName: fileName, FilePath: filePath}, nil
}

// acquireCreateLock 串行化"读最大版本号 + 写文件"。
//
// 进程内用互斥锁覆盖同进程并发；进程间用 O_EXCL 锁文件覆盖多进程并发。
// 锁文件用有限重试等待，避免短暂的竞争者直接报错。
func acquireCreateLock(dir string) (func(), error) {
	// 进程内互斥：先拿到这一层的调用者才去争抢文件锁。
	inProcessLock(dir).Lock()

	lockPath := filepath.Join(dir, lockSuffix)
	const attempts = 200
	for attempt := 0; attempt < attempts; attempt++ {
		file, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			_, _ = fmt.Fprintf(file, "%d\n", os.Getpid())
			_ = file.Close()
			return func() {
				_ = os.Remove(lockPath)
				inProcessLock(dir).Unlock()
			}, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			inProcessLock(dir).Unlock()
			return nil, fmt.Errorf("acquire migration lock: %w", err)
		}

		// 进程异常退出会留下锁文件；超过合理时长仍未释放则视为残留并清理。
		if info, statErr := os.Stat(lockPath); statErr == nil && time.Since(info.ModTime()) > staleLockAge {
			_ = os.Remove(lockPath)
			continue
		}
		time.Sleep(lockRetryInterval)
	}

	inProcessLock(dir).Unlock()
	return nil, errors.New("migration dir is locked by another process")
}

// inProcessLock 返回 dir 对应的进程级互斥锁。
func inProcessLock(dir string) *sync.Mutex {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		absolute = dir
	}
	value, _ := createLocks.LoadOrStore(absolute, &sync.Mutex{})
	return value.(*sync.Mutex)
}

var createLocks sync.Map

const (
	lockRetryInterval = 10 * time.Millisecond
	staleLockAge      = 30 * time.Second
)

// nextVersion 返回目录内下一个可用的六位版本号。
func nextVersion(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read migration dir: %w", err)
	}

	var versions []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		parts := migrationName.FindStringSubmatch(entry.Name())
		if parts == nil {
			return "", fmt.Errorf("unrecognized migration file %q in %s", entry.Name(), dir)
		}
		versions = append(versions, parts[1])
	}
	if len(versions) == 0 {
		return "000001", nil
	}
	sort.Strings(versions)

	last := versions[len(versions)-1]
	number := 0
	if _, err = fmt.Sscanf(last, "%06d", &number); err != nil {
		return "", fmt.Errorf("invalid migration version %q: %w", last, err)
	}
	number++
	if number > 999999 {
		return "", fmt.Errorf("migration version exhausted after %s", last)
	}
	return fmt.Sprintf("%06d", number), nil
}

// defaultMigrationBody 生成带说明的迁移模板。
// 迁移必须至少包含一条语句，否则 LoadMigrations 会拒绝加载。
func defaultMigrationBody(name string) string {
	return fmt.Sprintf(`-- %s
-- 迁移按分号拆分执行，不支持存储过程与 DELIMITER。
-- 该文件在启动前由 migrate:up 应用，执行后不可修改（校验值会变化）。

SELECT 1;
`, name)
}
