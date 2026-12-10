package config

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

// 调度轮询、请求心跳这类后台 SQL 每几秒执行一次；开启 database.*.debug 后，
// 这些固定语句会占满终端，掩盖开发者真正关心的业务 SQL。
// BackgroundSQLLogger 为这些查询提供降噪数据库日志器：输出位置与全局 logger 一致，
// 但不输出 Debug 级别，因此跟随 logger.level —— 默认（all）仍能看到，设为 info 及以上时安静。
// 只供代码显式选择的后台查询使用；接口请求仍按 database.debug 原样输出。

// BackgroundSQLLogger 返回用于后台轮询查询的降噪数据库日志器。
func BackgroundSQLLogger() glog.ILogger {
	return quietLogger(g.Log())
}

// quietLogger 克隆全局 logger 并去掉 Debug 级别。Level 返回浅拷贝，
// 修改拷贝不会影响全局 logger，原日志格式与输出目标保持不变。
func quietLogger(base *glog.Logger) *glog.Logger {
	return base.Level(base.GetLevel() & ^glog.LEVEL_DEBU)
}
