package migration

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/happyqu/gfcraft/manifest/migrations"
)

// RequireReady 确保所有迁移完成，避免在旧结构或迁移失败的数据库上初始化。
func RequireReady(ctx context.Context, conn *sql.Conn) error {
	all, err := LoadMigrations(migrations.Files)
	if err != nil {
		return err
	}
	records, err := readHistory(ctx, conn)
	if err != nil {
		return err
	}
	if err = validateHistory(all, records); err != nil {
		return err
	}
	for _, m := range all {
		if records[m.Version].State != "applied" {
			return fmt.Errorf("run migrate:up first (%s is not applied)", m.Name)
		}
	}
	return nil
}
