// Package menu 提供随框架发布的系统菜单。
package menu

import _ "embed"

// System 保存系统菜单，业务模块菜单由业务项目维护。
//
//go:embed modules/system.yaml
var System []byte
