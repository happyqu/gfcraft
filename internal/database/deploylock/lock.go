// Package deploylock serializes explicit database deployment operations.
package deploylock

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"time"
)

// WithLock 固定连接，因为 MySQL 命名锁属于会话而非连接池。
// 数据迁移、初始化和菜单同步共用此锁，避免部署命令并发写入。
func WithLock(ctx context.Context, db *sql.DB, fn func(*sql.Conn) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	var schema string
	if err = conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&schema); err != nil {
		return err
	}
	if schema == "" {
		return fmt.Errorf("deployment lock requires a selected database")
	}
	// 同一数据库的部署命令共享固定锁键。保留历史名称，使旧版与新版部署工具仍互斥。
	name := fmt.Sprintf("go-admin:bootstrap:%x", sha256.Sum256([]byte(schema)))[:63]
	var acquired sql.NullInt64
	if err = conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 0)", name).Scan(&acquired); err != nil {
		return err
	}
	if !acquired.Valid || acquired.Int64 != 1 {
		return fmt.Errorf("another database deployment operation is running")
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// 释放失败时丢弃连接，避免带锁连接回到连接池。
		var released sql.NullInt64
		if err := conn.QueryRowContext(cleanup, "SELECT RELEASE_LOCK(?)", name).Scan(&released); err != nil || !released.Valid || released.Int64 != 1 {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	return fn(conn)
}
