// Package mysqltest 仅供集成测试创建独立数据库，不连接项目配置的业务库。
package mysqltest

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

// ParseConfig 通过 GoFrame 解析测试连接，兼容现有 DSN 中省略空密码的写法，不建立连接。
func ParseConfig(dsn string) (gdb.ConfigNode, error) {
	link := strings.TrimPrefix(dsn, "mysql:")
	var address string
	// GoFrame 的连接格式要求用户名后带冒号，而标准 DSN 允许省略空密码。
	for _, protocol := range []string{"tcp", "unix"} {
		if index := strings.LastIndex(link, "@"+protocol+"("); index >= 0 {
			start := index + len("@"+protocol+"(")
			if end := strings.Index(link[start:], ")/"); end >= 0 {
				address = link[start : start+end]
			}
			if !strings.Contains(link[:index], ":") {
				link = link[:index] + ":" + link[index:]
			}
			break
		}
	}
	db, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: link})
	if err != nil {
		// 不回显连接串，避免测试失败时泄漏密码。
		return gdb.ConfigNode{}, fmt.Errorf("测试 MySQL 连接格式无效，请使用 user:password@tcp(host:port)/database 格式")
	}
	defer db.Close(context.Background())
	config := *db.GetConfig()
	// 后续将库名替换为随机测试库；清空 Link，避免原始连接串覆盖新库名。
	config.Link = ""
	// GoFrame 的 Link 解析按冒号拆地址；使用标准库保留 IPv6 和 Unix 地址。
	if config.Protocol == "tcp" && address != "" {
		host, port, splitErr := net.SplitHostPort(address)
		if splitErr != nil {
			if strings.Contains(address, ":") {
				return gdb.ConfigNode{}, fmt.Errorf("测试 MySQL TCP 地址格式无效")
			}
			host, port = address, "3306"
		}
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		config.Host, config.Port = host, port
	} else if config.Protocol == "unix" {
		config.Host, config.Port = address, ""
	}
	config.Name, err = url.PathUnescape(config.Name)
	if err != nil {
		return gdb.ConfigNode{}, fmt.Errorf("测试数据库名称编码无效")
	}
	params, err := url.ParseQuery(config.Extra)
	if err != nil {
		return gdb.ConfigNode{}, fmt.Errorf("测试 MySQL 连接参数格式无效")
	}
	params.Del("charset")
	params.Set("parseTime", "true")
	params.Set("timeout", "5s")
	params.Set("readTimeout", "10s")
	params.Set("writeTimeout", "10s")
	config.Charset = "utf8mb4"
	config.Extra = params.Encode()
	return config, nil
}

// New 要求显式提供不带库名的 DSN，每次创建随机测试库，结束时只删除该库。
func New(t *testing.T) *sql.DB {
	t.Helper()
	pool, err := NewDB(t, "GFCRAFT_BOOTSTRAP_TEST_DSN").Master()
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

// NewDB 使用指定测试环境变量连接 MySQL，并返回独立测试库的 GoFrame 句柄。
func NewDB(t *testing.T, env string) gdb.DB {
	t.Helper()
	dsn := os.Getenv(env)
	if dsn == "" {
		t.Skipf("设置 %s（不带库名）以启用隔离 MySQL 测试", env)
	}
	cfg, err := ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "" {
		t.Fatal("测试 DSN 不得包含数据库名，测试会自行创建独立数据库")
	}
	admin, err := gdb.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	name := fmt.Sprintf("gfcraft_test_%d", time.Now().UnixNano())
	if _, err = admin.Exec(ctx, "CREATE DATABASE `"+name+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP DATABASE `"+name+"`"); err != nil {
			t.Errorf("清理测试库失败: %v", err)
		}
	})
	cfg.Name = name
	db, err := gdb.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	return db
}
