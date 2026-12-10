package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/database/migration"
)

// 默认业务迁移目录，与 docs 中 //go:embed migrations/*.sql 的约定一致。
const defaultMigrationDir = "migrations"

// 迁移名称：小写字母、数字与下划线，可分段。用于从位置参数中识别名称，
// 与 migration.CreateMigration 的校验规则保持一致。
var migrateNamePattern = regexp.MustCompile(`^[a-z0-9]+(?:_[a-z0-9]+)*$`)

func newMigrateCreateCommand() *gcmd.Command {
	return &gcmd.Command{
		Name:  "migrate:create",
		Usage: "migrate:create <name> [--dir=migrations]",
		Brief: "创建下一个版本号的迁移文件（不连接数据库）",
		Arguments: []gcmd.Argument{
			{Name: "name", Brief: "迁移名称，如 create_order_table", IsArg: true},
			{Name: "dir", Brief: "迁移目录，默认 " + defaultMigrationDir},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) error {
			name := strings.TrimSpace(parser.GetOpt("name", "").String())
			if name == "" {
				// 位置参数中可能夹杂可执行文件名与子命令名，取第一个像迁移名的值。
				for index := 0; index < 8; index++ {
					candidate := strings.TrimSpace(parser.GetArg(index).String())
					if candidate == "" {
						continue
					}
					if migrateNamePattern.MatchString(candidate) {
						name = candidate
						break
					}
				}
			}
			if name == "" {
				return fmt.Errorf("migrate:create requires a migration name, e.g. migrate:create create_order_table")
			}
			dir := strings.TrimSpace(parser.GetOpt("dir", defaultMigrationDir).String())
			if dir == "" {
				dir = defaultMigrationDir
			}

			result, err := migration.CreateMigration(migration.CreateOptions{Dir: dir, Name: name})
			if err != nil {
				return err
			}

			relative := result.FilePath
			if abs, absErr := filepath.Abs(result.FilePath); absErr == nil {
				if wd, wdErr := os.Getwd(); wdErr == nil {
					if rel, relErr := filepath.Rel(wd, abs); relErr == nil && !strings.HasPrefix(rel, "..") {
						relative = rel
					}
				}
			}
			fmt.Printf("已创建迁移文件：%s\n", relative)
			// 业务迁移通过 go:embed 编入二进制，提示保持同步。
			// 该命令不加载配置，因此只用标准输出而不走 g.Log。
			if _, statErr := os.Stat(filepath.Join(filepath.Dir(dir), "main.go")); statErr == nil {
				fmt.Printf("提示：请确认 %s 中已声明 //go:embed %s/*.sql\n",
					filepath.Join(filepath.Dir(dir), "main.go"), filepath.Base(dir))
			}
			return nil
		},
	}
}
