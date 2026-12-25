# GFCraft

基于 [GoFrame v2](https://goframe.org) 的模块化全栈开发套件。

框架负责可版本化升级的核心系统、配置型后台（AdminX）、通用基础设施与后台前端；
业务项目只维护自己的业务模块、数据模型和配置，保持 GoFrame 原有的开发规范。

## 特性

- **可版本化升级**：框架以 Go 模块形式引入，系统表结构变更随版本发布，`migrate:up` 即可升级。
- **配置型后台**：AdminX 用代码声明页面，自动产出列表、表单、详情、导出、上传与字段级权限。
- **开箱即用**：`install` 生成业务入口、应用配置、权限模型与 GoFrame CLI 文件。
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

已有仓库源码时，可以直接运行[文章管理示例](example/README.md)，搭配 [Vue 启动模板](web-starter/README.md)。

业务项目不需要克隆本仓库，直接引用 Go 模块即可。

### 1. 创建项目

```bash
mkdir myapp && cd myapp
go mod init myapp
go get github.com/happyqu/gfcraft@latest
```

### 2. 初始化

```bash
go run github.com/happyqu/gfcraft/cmd/gfcraft install
```

安装会在 `go.mod` 同级生成 `main.go`、`Makefile` 和 `hack/`，并写入 `manifest/config/config.local.yaml` 与 `manifest/casbin/model.conf`。
已有业务入口可在项目根目录运行 `go run main.go install` 补齐 `Makefile`、`hack/` 和应用配置。入口依赖同目录其他 Go 文件时，用 `go run . install`。
要生成业务表 DAO，填写 `hack/config.yaml` 的数据库连接后运行 `gf gen dao` 或 `make dao`。该文件由生成的 `hack/.gitignore` 排除，不会进入 Git。
`make dao` 在未安装 `gf` 时会按项目的 GoFrame 版本临时运行 CLI，Windows 不需要额外的下载脚本。
业务模块在 `main.go` 中调用 `gfcraft.Run()` 前注册，详见 [业务模块接入](docs/modules.md)。

### 3. 配置并建库

新项目的 `manifest/config/.gitignore` 会排除运行配置。生产环境使用 `install --env=prod` 时，需设置 `APP_PASSWORD_KEY`，同一数据库的所有实例必须长期共用同一个值。已有配置覆盖时会保留原密钥，详见[安装命令](docs/commands.md)。

只需提供数据库连接，其余已由 `install` 处理：

```bash
export DB_DSN="mysql:user:pass@tcp(127.0.0.1:3306)/myapp?charset=utf8mb4&parseTime=true"
mysql -e "CREATE DATABASE myapp DEFAULT CHARSET utf8mb4"
```

### 4. 初始化数据并启动

```bash
go run . migrate:up                    # 建系统表
go run . seed:system                   # 内置角色与权限
go run . admin:create --username=admin --email=admin@example.com # 启用邮箱 MFA 时必须填写实际邮箱
go run . menu:sync                     # 写入后台菜单
go run .                               # 启动，默认 :8000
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
| `install` | 初始化项目配置、权限模型和 GoFrame CLI 文件 |
| `migrate:up` / `migrate:status` | 执行 / 查看数据库迁移 |
| `migrate:baseline` | 接管已有数据库时登记基线 |
| `seed:system` | 初始化内置角色与权限 |
| `admin:create` / `admin:reset-password` | 创建管理员 / 重置密码 |
| `menu:check` / `menu:sync` | 校验与同步菜单配置 |
| `schedule:list` / `run` / `sync` | 定时任务管理与执行 |
| `version` | 打印版本 |

启动组件由 `--mode` 控制：`http` / `schedule` / `all`（默认）。

## 登录验证与找回密码

内置登录支持两个独立开关。邮箱 MFA 默认关闭，开启后所有账号都必须绑定有效邮箱。自助找回密码默认开启，未绑定邮箱的用户需联系管理员重置密码。关闭自助找回会同时隐藏入口并禁止发码和重置请求。

```yaml
adminx:
  login:
    emailMFA:
      enabled: false
    forgotPassword:
      enabled: true
  mail:
    host: "${SMTP_HOST}"
    port: 465
    username: "${SMTP_USERNAME}"
    password: "${SMTP_PASSWORD}"
    from: "${SMTP_FROM}"
```

启用任一邮件功能时需配置隐式 TLS 的 SMTP 服务。原先放在 `adminx.login.emailMFA` 下的 SMTP 参数和 `templates` 请移至 `adminx.mail`，修改后重启服务。模板示例见 [本地配置](manifest/config/config.local.yaml.example)。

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
├── cmd/gfcraft/    GFCraft 项目安装入口
├── adminx/         配置型后台引擎
├── api/            请求/响应结构
├── cache/          Redis 缓存封装
├── config/         配置加载与校验
├── handler/        HTTP 响应封装
├── internal/       系统模块、路由、迁移
├── manifest/       项目模板、Casbin 模型、菜单与迁移 SQL
├── redislock/      分布式锁
├── schedule/       定时任务
├── storage/        通用文件存储与内置 local 驱动
├── drivers/oss/    可选 OSS 驱动（业务显式注册）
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

可选存储驱动由业务显式注册，默认入口不导入云存储 SDK。阿里云 OSS 驱动位于
[drivers/oss](drivers/oss/README.md)，与框架源码同属根 Go module，根目录的
`go test ./...` 会一并覆盖该驱动。

需要 MySQL / Redis 的集成测试通过环境变量启用（如 `GFCRAFT_BOOTSTRAP_TEST_DSN`），
未设置时自动跳过。

前端：

```bash
cd web
npm ci
npm run dev         # 开发
npm test            # 单元测试
npm run build       # 构建发布包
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

