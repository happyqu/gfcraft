// Package manifest 把框架自带的配置文件与权限模型模板编入二进制。
//
// 这些模板随 Go 模块一起发布，但业务项目应当在任意工作目录下都能执行
// install，因此不能用相对路径读取磁盘文件。
package manifest

import "embed"

// FS 包含框架模板：
//
//	config/config.<env>.yaml.example
//	casbin/model.conf
//
//go:embed config/*.yaml.example casbin/model.conf
var FS embed.FS
