# 文章管理示例

示例复用仓库根目录的 Go 模块，所有命令在 `example/` 下执行。准备好本地 Redis 和 MySQL 8，使用独立的空数据库。下列命令以 Bash 为例，请替换数据库用户名和密码。

```bash
go run . install
export DB_DSN='mysql:user:pass@tcp(127.0.0.1:3306)/gfcraft_demo?charset=utf8mb4&parseTime=true'
mysql -u user -p -e 'CREATE DATABASE gfcraft_demo DEFAULT CHARSET utf8mb4'
mysql -u user -p gfcraft_demo < article.sql
go run . migrate:up
go run . seed:system
go run . admin:create --username=admin
go run . menu:check
go run . menu:sync
go run . --mode=http
```

另开终端启动[前端模板](../web-starter/README.md)。用超级管理员登录，进入「内容管理 → 文章」。

1. 新建文章，留空标题或正文应触发校验。保存后状态为草稿。
2. 访问 `http://127.0.0.1:8000/api/article/latest`，确认草稿未公开。
3. 在列表点击「发布」并确认。再次访问接口，应能看到这篇文章。接口按 ID 倒序返回最多 10 篇已发布文章。

[文章模块](internal/article/article.go) 用 `article:posts` 注册页面，行操作单独检查 `article:posts:publish`。示例只展示一次发布，已发布文章的编辑会立即公开。普通角色接入时需同时考虑编辑权限。

业务表由 [article.sql](article.sql) 创建，系统迁移只负责框架表。复制到自己的项目时，修改 [main.go](main.go) 的模块导入路径，并将 [菜单索引](manifest/menu/menu.yaml) 中的条目合并到自己的索引。
