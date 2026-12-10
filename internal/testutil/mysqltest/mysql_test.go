package mysqltest

import (
	"net/url"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

func TestParseConfig(t *testing.T) {
	for _, test := range []struct {
		name, dsn, host, port, user, password, database, protocol string
	}{
		{"空密码", "root@tcp(127.0.0.1:13367)/", "127.0.0.1", "13367", "root", "", "", "tcp"},
		{"GoFrame格式", "mysql:root:secret@tcp(localhost:13367)/adminx_test_fixture?parseTime=false&timeout=1m&tls=skip-verify", "localhost", "13367", "root", "secret", "adminx_test_fixture", "tcp"},
		{"特殊密码", "user:secret:p@ss?word@tcp(localhost:13367)/", "localhost", "13367", "user", "secret:p@ss?word", "", "tcp"},
		{"默认端口", "root@tcp(localhost)/", "localhost", "3306", "root", "", "", "tcp"},
		{"IPv6", "root@tcp([::1]:13367)/", "[::1]", "13367", "root", "", "", "tcp"},
		{"Unix套接字", "root@unix(/tmp/test-mysql.sock)/", "/tmp/test-mysql.sock", "", "root", "", "", "unix"},
		{"库名解码", "root@tcp(localhost:13367)/adminx%5Ftest_fixture", "localhost", "13367", "root", "", "adminx_test_fixture", "tcp"},
	} {
		t.Run(test.name, func(t *testing.T) {
			config, err := ParseConfig(test.dsn)
			if err != nil {
				t.Fatal(err)
			}
			if config.Host != test.host || config.Port != test.port || config.User != test.user || config.Pass != test.password || config.Name != test.database || config.Protocol != test.protocol {
				t.Fatal("连接配置未正确解析")
			}
			if config.Link != "" || config.Charset != "utf8mb4" {
				t.Fatal("连接配置未移除原始 Link 或未设置字符集")
			}
			params, err := url.ParseQuery(config.Extra)
			if err != nil || params.Get("parseTime") != "true" || params.Get("timeout") != "5s" || params.Get("readTimeout") != "10s" || params.Get("writeTimeout") != "10s" {
				t.Fatal("未应用测试连接的时间解析及超时参数")
			}
			if test.name == "GoFrame格式" && params.Get("tls") != "skip-verify" {
				t.Fatal("丢失了原始 TLS 参数")
			}
			// 更换库名后重新构建 GoFrame 连接，确认原始 DSN 不会覆盖隔离测试库。
			config.Name = "goadmin_test_replaced"
			db, err := gdb.New(config)
			if err != nil {
				t.Fatal(err)
			}
			if db.GetConfig().Name != config.Name {
				t.Fatal("原始连接串覆盖了测试库名")
			}
			t.Cleanup(func() { _ = db.Close(t.Context()) })
		})
	}
}

func TestInvalidConfigDoesNotLeakPassword(t *testing.T) {
	_, err := ParseConfig("root:private-test-password@invalid")
	if err == nil || strings.Contains(err.Error(), "private-test-password") {
		t.Fatal("无效连接未报错或错误中包含密码")
	}
}
