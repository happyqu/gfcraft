# GFCraft

基于 [GoFrame v2](https://goframe.org) 的模块化全栈开发套件。

框架负责可版本化升级的核心系统、配置型后台（AdminX）、通用基础设施与后台前端；
业务项目只维护自己的业务模块、数据模型和配置，保持 GoFrame 原有的开发规范。

## 特性

- **可版本化升级**：框架以 Go 模块形式引入，系统表结构变更随版本发布，`migrate:up` 即可升级。
- **配置型后台**：AdminX 用代码声明页面，自动产出列表、表单、详情、导出、上传与字段级权限。
- **开箱即用**：`install` 一条命令生成配置与权限模型，无需手工复制模板。
- **可替换登录**：`LoginHandler` 可整体替换，支持任意请求体与多步认证（邮箱验证码、SSO 等）。
- **内置基础设施**：会话、缓存、分布式锁、定时任务、对象存储、数据库迁移。

## 环境要求

| 依赖 | 版本 |
| --- | --- |
| Go | 1.26+ |
| MySQL | 8.0+ |
| Redis | 6.0+ |
| Node.js | `^20.19.0` 或 `>=22.12.0`（仅前端） |

## 快速开始

业务项目不需要克隆本仓库，直接引用 Go 模块即可。

### 1. 创建项目

```bash
mkdir myapp && cd myapp
go mod init myapp
go get github.com/happyqu/gfcraft@latest
```

创建 `cmd/server/main.go`：

```go
package main

import "github.com/happyqu/gfcraft"

func main() {
	gfcraft.Run()
}
```

业务模块和应用级全局操作通过独立的注册函数声明：

```go
func main() {
	shop.Register()
	actions.Register()
	gfcraft.Run()
}
```

模块使用 `gfcraft.RegisterModule("shop")` 注册路由和任务；全局操作使用 `gfcraft.GlobalActions().Action(...)`。
注册完成后再启动，不需要配置集合或启动参数。详见 [业务模块接入](docs/modules.md)。

### 2. 初始化

```bash
go run ./cmd/server install
```

生成 `manifest/config/config.local.yaml`（含随机密码密钥）与 `manifest/casbin/model.conf`。
该命令不连接数据库，可重复执行；`--force` 覆盖前会确认，且始终保留原密码密钥。

### 3. 配置并建库

只需提供数据库连接，其余已由 `install` 处理：

```bash
export DB_DSN="mysql:user:pass@tcp(127.0.0.1:3306)/myapp?charset=utf8mb4&parseTime=true"
mysql -e "CREATE DATABASE myapp DEFAULT CHARSET utf8mb4"
```

### 4. 初始化数据并启动

```bash
go run ./cmd/server migrate:up                    # 建系统表
go run ./cmd/server seed:system                   # 内置角色与权限
go run ./cmd/server admin:create --username=admin # 创建超级管理员
go run ./cmd/server menu:sync                     # 写入后台菜单
go run ./cmd/server                               # 启动，默认 :8000
```

### 5. 前端

```bash
npm install @happyqu/gfcraft-admin vue vue-router pinia element-plus
```

```js
// src/main.js
import { mountAdmin } from '@happyqu/gfcraft-admin'
import '@happyqu/gfcraft-admin/style.css'

mountAdmin('#app', {})
```

开发代理和生产网关都需要将 `/api/admin/...` 转发到 Go 服务的 `/admin/...`。详见 [前端接入](docs/frontend.md#代理)。

## 命令行

| 命令 | 说明 |
| --- | --- |
| `install` | 初始化项目：生成本地配置与权限模型 |
| `migrate:up` / `migrate:status` | 执行 / 查看数据库迁移 |
| `migrate:baseline` | 接管已有数据库时登记基线 |
| `seed:system` | 初始化内置角色与权限 |
| `admin:create` / `admin:reset-password` | 创建管理员 / 重置密码 |
| `menu:check` / `menu:sync` | 校验与同步菜单配置 |
| `schedule:list` / `run` / `sync` | 定时任务管理与执行 |
| `version` | 打印版本 |

启动组件由 `--mode` 控制：`http` / `schedule` / `all`（默认）。

## 自定义登录

默认使用用户名 + 密码。通过公开的 `auth.SetLoginHandler` 可以完全替换登录流程，
自定义请求体、邮箱验证码、2FA、LDAP、企业 SSO 等，不需要引用框架的 `internal` 包。

```go
import "github.com/happyqu/gfcraft/auth"

func configureLogin() {
	auth.SetLoginHandler(myLogin) // 业务实现，在 gfcraft.Run 前调用
}
```

业务端可复用 `FindLoginAccount`、`account.VerifyPassword`、`CheckLoginRate`、
`CheckLoginIP`、`CompleteLogin`、`RecordLoginAttempt`，无需手动生成 Token 或写 Session。
只有所有认证因子和业务安全策略都通过后，才调用 `CompleteLogin`。

完整示例和二次验证注意事项见 [业务模块接入](docs/modules.md#自定义登录)。

前端可用 `loginComponent` 替换内置登录页：

```js
mountAdmin('#app', { loginComponent: TwoStepLogin })
```

## 目录结构

```
gfcraft/
├── cmd/            业务入口（由业务项目提供）
├── adminx/         配置型后台引擎
├── api/            请求/响应结构
├── cache/          Redis 缓存封装
├── config/         配置加载与校验
├── handler/        HTTP 响应封装
├── internal/       系统模块、路由、迁移
├── manifest/       配置模板、casbin 模型、菜单与迁移 SQL
├── redislock/      分布式锁
├── schedule/       定时任务
├── storage/        通用文件存储与内置 local 驱动
├── drivers/oss/    可选 OSS 扩展（独立 Go module）
├── utils/          工具库
└── web/            后台前端（@happyqu/gfcraft-admin）
```

## 文档

完整文档见 [docs/](docs/README.md)。

| 文档 | 内容 |
| --- | --- |
| [overview.md](docs/overview.md) | 定位、分层、框架与业务的边界 |
| [getting-started.md](docs/getting-started.md) | 从零到可登录后台 |
| [configuration.md](docs/configuration.md) | 配置文件与环境变量 |
| [commands.md](docs/commands.md) | 命令行总览 |
| [modules.md](docs/modules.md) | 业务模块接入与菜单配置 |
| [adminx.md](docs/adminx.md) | 配置型后台页面 |
| [schedule.md](docs/schedule.md) | 定时任务 |
| [architecture.md](docs/architecture.md) | 内部约定与实现细节 |
| [frontend.md](docs/frontend.md) | 前端构建与扩展 |

## 开发

```bash
go build ./...      # 构建
go vet ./...        # 静态检查
go test ./...       # 单元测试
```

可选存储驱动由业务显式注册，核心不依赖云存储 SDK。阿里云 OSS 驱动已移至独立 module，
见 [drivers/oss/README.md](drivers/oss/README.md)，驱动测试单独执行 `cd drivers/oss && go test ./...`。

需要 MySQL / Redis 的集成测试通过环境变量启用（如 `GFCRAFT_BOOTSTRAP_TEST_DSN`），
未设置时自动跳过。

前端：

```bash
cd web
npm ci
npm run dev         # 开发
npm test            # 单元测试
npm run build:lib   # 构建发布包
npm run release     # 测试 → 检查 npm 登录 → 升补丁版本 → 发布并推送 tag
```

`npm run release` 会自动完成整个发布流程，不需要手工改版本号：
升 `patch` 版本（用 `npm run release:minor` / `npm run release:major` 升次版本/主版本）→ 更新
`package.json` 与 `package-lock.json` → 提交并打 `vX.Y.Z` tag → `npm publish` → 推送分支与 tag 到 GitHub。
升版本前会检查 npm 登录状态。凭证缺失或失效时，按 `npm login` 的提示完成登录，发布会自动继续。
npm 版本号与 GitHub 上的 `vX.Y.Z` tag 始终一致；发布前会要求工作区干净、本地与远程无分叉，
并拒绝发布 npm 上已存在的版本或与远端 tag 冲突的版本。发布脚本见 `web/scripts/release.mjs`。

## 状态

早期开发阶段，API 可能调整。核心与前端包版本以各自的已发布版本为准，升级前请查看对应版本的接入文档。

