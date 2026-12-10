package cmd

import "testing"

// TestMigrateCreateIsOffline 创建迁移的命令不得依赖配置文件。
// 全新项目在创建第一个迁移时，配置里的环境变量往往尚未就绪。
func TestMigrateCreateIsOffline(t *testing.T) {
	if !IsOfflineCommand("migrate:create") {
		t.Fatal("migrate:create must be registered as an offline command")
	}
}

// TestDatabaseCommandsAreNotOffline 连接数据库的命令必须加载配置。
func TestDatabaseCommandsAreNotOffline(t *testing.T) {
	for _, name := range []string{"migrate:up", "migrate:status", "migrate:baseline", "app:migrate:up"} {
		if IsOfflineCommand(name) {
			t.Fatalf("%s must not be treated as offline; it needs database configuration", name)
		}
	}
}

// TestUnknownCommandIsNotOffline 未注册的命令按需要配置处理，避免误跳过校验。
func TestUnknownCommandIsNotOffline(t *testing.T) {
	if IsOfflineCommand("serve") {
		t.Fatal("serve must not be treated as offline")
	}
	if IsOfflineCommand("") {
		t.Fatal("empty command must not be treated as offline")
	}
}
