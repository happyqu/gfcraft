package cmd

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/happyqu/gfcraft/internal/database/migration"
)

func deploymentDB() (*sql.DB, error) { return g.DB().Master() }

func newDatabaseCommands() []*gcmd.Command {
	command := func(name, brief string, run func(context.Context, *sql.DB) error) *gcmd.Command {
		return &gcmd.Command{Name: name, Usage: name, Brief: brief, Func: func(ctx context.Context, _ *gcmd.Parser) error {
			db, err := deploymentDB()
			if err != nil {
				return err
			}
			if err = run(ctx, db); err != nil {
				return err
			}
			fmt.Println(name + "：执行完成")
			return nil
		}}
	}
	return []*gcmd.Command{
		{Name: "migrate:status", Usage: "migrate:status", Brief: "查看数据库迁移状态（只读）", Func: func(ctx context.Context, _ *gcmd.Parser) error {
			db, err := deploymentDB()
			if err != nil {
				return err
			}
			statuses, err := migration.MigrationStatuses(ctx, db)
			if err != nil {
				return err
			}
			for _, s := range statuses {
				fmt.Printf("%s\t%s\tstatement=%d\n", s.Name, s.State, s.StatementIndex)
			}
			return nil
		}},
		command("migrate:up", "执行待应用的数据库迁移", migration.Migrate),
		command("migrate:baseline", "核对已有数据库结构并登记基线", migration.Baseline),
		command("app:migrate:up", "执行业务数据库迁移", migration.MigrateApp),
		{Name: "app:migrate:status", Usage: "app:migrate:status", Brief: "查看业务数据库迁移状态（只读）", Func: func(ctx context.Context, _ *gcmd.Parser) error {
			db, err := deploymentDB()
			if err != nil {
				return err
			}
			statuses, err := migration.AppMigrationStatuses(ctx, db)
			if err != nil {
				return err
			}
			for _, s := range statuses {
				fmt.Printf("%s\t%s\tstatement=%d\n", s.Name, s.State, s.StatementIndex)
			}
			return nil
		}},
	}
}
