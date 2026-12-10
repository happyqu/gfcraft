// Package migrations 将部署迁移文件嵌入程序。
package migrations

import "embed"

// Files 保存有序迁移；发布后只能追加文件，不得修改已有迁移。
//
//go:embed *.sql
var Files embed.FS
