package cmd

import "sync"

// 离线命令不读取配置文件、也不连接数据库，只操作磁盘文件。
// 这类命令（如创建迁移模板）在全新项目上必须可用，而此时配置里的
// 环境变量往往尚未就绪，因此需要跳过配置加载。
var offlineCommands = map[string]bool{}

var offlineMu sync.RWMutex

// IsOfflineCommand 判断给定命令名是否属于离线命令。
// name 只取第一个非选项参数，避免把子命令误判为命令名。
func IsOfflineCommand(name string) bool {
	offlineMu.RLock()
	defer offlineMu.RUnlock()
	return offlineCommands[name]
}

func registerOfflineCommands(names ...string) {
	offlineMu.Lock()
	defer offlineMu.Unlock()
	for _, name := range names {
		offlineCommands[name] = true
	}
}
