# 快速开始

本文从创建业务项目开始，把 GFCraft 跑成一个可登录的后台。

## 0. 前置条件

- Go 1.26+
- MySQL 5.7+/8.0（InnoDB）
- Redis
- Node.js `^20.19.0` 或 `>=22.12.0`，以及 npm（仅前端需要）

## 1. 创建业务项目并引入框架

业务项目是一个普通的 GoFrame 项目，在 `go.mod` 中引用框架：

```bash
mkdir myapp && cd myapp
go mod init myapp
go get github.com/happyqu/gfcraft@latest
```

开发阶段也可以直接用 `replace` 指向本地仓库：

```
require github.com/happyqu/gfcraft v0.0.0
replace github.com/happyqu/gfcraft => ../gfcraft
```

## 2. 安装项目并注册业务模块

在 `go.mod` 所在目录执行：

```bash
go run github.com/happyqu/gfcraft/cmd/gfcraft install
```

安装生成与 `go.mod` 同级的 `main.go`、`Makefile`、`hack/` 和 `manifest/`。最小入口会调用 `gfcraft.Run()`。有业务模块时，在入口中添加注册代码：

```go
// main.go
package main

import (
	"github.com/happyqu/gfcraft"
	"myapp/internal/module/example"
)

func main() {
	example.Register()
	gfcraft.Run()
}
```

模块在自己的包中主动注册需要的功能：

```go
// internal/module/example/register.go
package example

import "github.com/happyqu/gfcraft"

func Register() {
	module := gfcraft.RegisterModule("example")
	module.API(RegisterAPI)
	module.Admin(RegisterAdmin)
	module.Task("example.cleanup", "清理任务", cleanup).DailyAt("02:30")
}
```

其中 `RegisterAPI`、`RegisterAdmin` 和 `cleanup` 由业务实现。没有业务模块时，直接调用 `gfcraft.Run()`。

- 注册过程只声明定义，不连接数据库或启动服务；路由注册函数在 HTTP 初始化时执行。
- 模块标识作为路由前缀；`module.Disable()` 停用模块路由和任务，但仍参与菜单过滤。
- 全局操作由应用独立注册，见 [AdminX 全局操作](adminx.md#全局操作)。
- 所有注册必须在 `Run` 前串行完成；每个进程只能调用一次 `Run`，启动失败以退出码 1 结束。

## 3. 准备配置

安装会生成 `manifest/config/config.local.yaml`（含随机密码密钥、仅配置本地存储）、
`manifest/casbin/model.conf`，以及 `hack/config.yaml`、`hack/hack-cli.mk` 和 `hack/hack.mk`。详见 [命令行](commands.md#初始化项目)。

生成业务表 DAO 时，在 `hack/config.yaml` 填写连接串，从项目根目录运行 `gf gen dao` 或 `make dao`。模板排除了 `sys_*` 和 `casbin_rule`。本地 `hack/config.yaml` 已被生成的 `hack/.gitignore` 排除，不要把真实连接串复制到示例或文档中。

生成后只需确认数据库连接：

```yaml
app:
  app_name: myapp
  env: local          # 必须与文件名里的 env 一致
  timezone: Asia/Shanghai

server:
  address: ":8000"

database:
  default:
    link: "mysql:root:root@tcp(127.0.0.1:3306)/myapp"

redis:
  default:
  session:

session:
  driver: redis
```

真实配置不入库，`config.local.yaml` 只用于本地。详见 [configuration.md](configuration.md)。

## 4. 建库并执行业务框架迁移

```bash
# 建库（MySQL 里手工创建空库即可）
mysql -uroot -p -e "CREATE DATABASE myapp DEFAULT CHARSET utf8mb4"

# 查看待执行迁移
go run . migrate:status

# 执行框架迁移（系统表结构，无任何示例数据）
go run . migrate:up
```

仅当库里已有 `sys_user` 等系统表、但**尚无 GFCraft 迁移记录**时，才用基线登记接管存量库：

```bash
go run . migrate:baseline
```

基线模式会用临时参考表逐列、逐索引比对已有表结构，不一致直接报错，不修改任何数据。

已有迁移记录的库先用目标版本运行 `migrate:status`，校验通过后再执行 `migrate:up`。
v0.1.0 至 v0.1.4 的基线与 v0.1.5 起的基线不同，不能直接升级。遇到校验值不符或未知版本时，
请保留原迁移记录，用原版本核对历史，在备份副本上验证升级方案。不要清空迁移记录或跳过校验。

## 5. 初始化系统数据

```bash
# 补充内置角色（admin:administrator / admin:admin / admin:user）和超级管理员基础权限
go run . seed:system

# 创建第一个超级管理员（密码交互输入，或通过环境变量）
go run . admin:create --username=admin

# 自动化部署时：
export GFCRAFT_ADMIN_PASSWORD='...'   # Bash；Windows PowerShell 使用 $env:GFCRAFT_ADMIN_PASSWORD
```

密码规则：8–100 字符；用户名 3–50 字符、无首尾空白。

## 6. 同步系统菜单

系统菜单随框架编译发布，需要写入数据库才能在后台显示：

```bash
go run . menu:check    # 校验内置与业务菜单配置
go run . menu:sync     # 写入缺失菜单
```

菜单同步只新增和更新配置里的展示字段，保留数据库中的菜单 ID 与角色关联；已存在且未变化的菜单保持原样。

## 7. 启动

```bash
go run . serve        # 只启动 HTTP
go run .              # 按 app.mode 启动（默认 all）
go run . --mode=all   # 显式指定
```

启动成功后 stderr 会打印一行：

```
app_name=myapp environment=local config=/abs/path/manifest/config/config.local.yaml
```

可用探针验证：

```bash
curl http://127.0.0.1:8000/healthz   # 存活
curl http://127.0.0.1:8000/readyz    # 系统迁移及 Redis 就绪（未就绪时 503）
```

两个探针由 `server.healthEnabled` 控制（默认 `true`）。不需要这两个路由时设为 `false`，重启后它们不再注册（请求返回 404），`server` 段其余配置保持不变。

## 8. 启动前端

```bash
cd web
npm ci
npm run dev
```

开发代理：`/api` → `DEV_API_TARGET`（默认 `http://localhost:8000`），并剥离首个 `/api`，因此前端请求 `/api/admin/user/list` 会命中后端 `/admin/user/list`。

用第 5 步创建的账号登录，能看到系统管理、用户与权限、运维管理三个菜单分组。前端细节见 [frontend.md](frontend.md)。

## 常见启动失败

| 现象 | 原因 |
| --- | --- |
| `read configuration ...: no such file` | 没复制 `config.<env>.yaml.example`，或 `--env` 拼错 |
| `configuration app.env "x" does not match selected environment "y"` | 文件名与文件内 `app.env` 不一致 |
| `invalid config session.driver=...` | 配置了 redis 以外的驱动 |
| Casbin 模型文件找不到 | 进程工作目录不含 `manifest/casbin/model.conf` |
| `existing table sys_user found; run migrate:baseline first` | 库里已有同名表，改用基线登记 |
| `enabled super administrator role missing; run seed:system first` | 未执行 `seed:system` |
