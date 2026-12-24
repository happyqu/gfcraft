// Package manifest 把框架自带的安装模板编入二进制。
//
// 这些模板随 Go 模块一起发布，但业务项目应当在任意工作目录下都能执行
// install，因此不能用相对路径读取磁盘文件。
package manifest

import "embed"

// FS 包含框架模板：
//
//	config/config.<env>.yaml.example
//	casbin/model.conf
//	hack/config.yaml.tmpl、hack/hack-cli.mk、hack/hack.mk、hack/.gitignore
//	main.go.tmpl 和 Makefile
//
//go:embed config/.gitignore config/*.yaml.example casbin/model.conf hack/config.yaml.tmpl hack/hack-cli.mk hack/hack.mk hack/.gitignore main.go.tmpl Makefile
var FS embed.FS
