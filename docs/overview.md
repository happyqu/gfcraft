# 框架概览

## 定位

GFCraft 是一个**框架型 Go 模块**（`github.com/happyqu/gfcraft`），不是可直接部署的成品应用。它提供：

- 可版本化升级的核心系统模块：后台登录、用户/角色/权限（Casbin）、菜单、操作日志、站点配置、登录 IP 限制。
- 配置型后台引擎 AdminX：用 Go 代码声明表格、筛选、表单、详情、操作、导出，前端零代码渲染。
- 通用基础设施：配置加载、数据库迁移、文件存储（内置本地驱动、可扩展）、Redis 锁与缓存、计划任务引擎、CSV 导出、工具函数。
- 后台前端包 `@happyqu/gfcraft-admin`（Vue 3 + Element Plus + Vite）。

业务项目负责：业务模块的路由与任务、业务表结构与数据模型、业务数据迁移、业务页面、部署配置。

## 分层结构

```
业务项目（main 包 + 业务模块）
        │  显式 Register() → gfcraft.Run()
        ▼
gfcraft.go           进程入口、启动校验
├── module.go        业务模块主动注册
├── action.go        应用级全局 Action 注册
├── config/          配置解析（--env/--config、环境变量展开）、会话、时区、Redis 前缀
├── internal/app/    运行模式（http/schedule/all）、模块装配、任务注册、信号与退出
├── internal/router/ 路由注册：/admin/*、/api/*、健康检查
├── internal/module/system/  系统模块（admin 控制器 + 页面 + 服务）
├── adminx/          配置型后台页面公共 API（对业务暴露的稳定入口）
├── auth/            业务后台可复用的鉴权中间件
├── schedule/        计划任务引擎公共 API
├── storage/         文件存储抽象与本地驱动
├── drivers/oss/     可选 OSS 扩展（独立 module）
├── cache/           缓存
├── redislock/       基于 Redis 的分布式锁
├── handler/         统一响应与错误包装
├── utils/           日期、枚举、哈希、校验、CSV 等工具
└── manifest/        随框架发布的资源：迁移 SQL、系统菜单 YAML、Casbin 模型
```

`adminx`、`auth`、`schedule`、`storage`、`cache`、`redislock`、`handler`、`utils`、`manifest`、`config`、`gfcraft.go` 是面向业务的公共包；`internal/` 下的包只供框架内部使用，业务项目不应导入。

## 目录说明

| 路径 | 说明 |
| --- | --- |
| `gfcraft.go` / `module.go` / `action.go` | 应用入口 `Run()`、`RegisterModule()` 和 `GlobalActions()` |
| `config/` | 配置文件加载与 `app`/`session`/`redis` 相关配置处理 |
| `manifest/config/` | 配置文件存放位置（`config.<env>.yaml`，示例文件名 `*.yaml.example`，真实配置不入库） |
| `manifest/migrations/` | 框架自带的六位版本号 SQL 迁移，随版本发布、只追加不修改 |
| `manifest/menu/modules/system.yaml` | 内置系统菜单（编译进二进制，业务不可覆盖） |
| `manifest/casbin/model.conf` | Casbin RBAC 模型（运行时从工作目录读取） |
| `internal/` | 框架内部实现：app、cmd、dao、model、module、router、database、service、testutil |
| `adminx/` | 配置型页面公共 API 及 `internal/` 实现 |
| `api/admin/system/v1/` | 系统模块的请求/响应结构体 |
| `schedule/` | 计划任务公共 API（`task` 定义、`consts` 常量） |
| `storage/` | 通用存储抽象、local 驱动及驱动注册接口 |
| `drivers/oss/` | 独立可选的阿里云 OSS 驱动，业务显式注册 |
| `web/` | 后台前端工程（可独立构建为库包） |
| `docs/` | 文档 |

## 依赖与版本

- Go `1.26.0`（见 `go.mod`）
- GoFrame `v2.10.2`，MySQL 驱动 `v2.10.2`
- 数据库：**MySQL**（迁移、基线校验都按 MySQL 语义实现）；Redis 驱动随框架引入，会话、缓存、锁、Casbin 版本广播、调度单节点互斥都依赖 Redis
- Casbin `v2.134.0`（后台权限）
- 前端：Vue 3、Vue Router 4、Pinia 3、Element Plus 2、Vite 7

## 运行时硬性要求

以下由代码直接约束，部署前必须满足：

1. **MySQL**：框架迁移使用 InnoDB、`information_schema`、临时表比对，其他数据库不保证可用。
2. **Redis**：`session.driver` 只接受 `redis`；会话存储、Casbin 策略版本、调度心跳均依赖 Redis。
3. **配置文件必须存在**：不会回退到其他环境文件，也不会回退到默认值。缺失时报错并提示先复制 `config.<env>.yaml.example`。
4. **工作目录需包含 `manifest/casbin/model.conf`**：Casbin 模型按相对路径读取，进程工作目录不对会启动失败。
5. **不托管静态文件**：HTTP 服务关闭了文件服务（`SetFileServerEnabled(false)`），上传文件的公开读取由 nginx 或对象存储负责。
6. **应用时区**：`app.timezone` 默认 `Asia/Shanghai`，数据库时间按该时区格式化写入。

## 与其他方案的边界

- 业务项目**不需要也不应该**复制框架的页面、菜单和系统表结构；升级框架版本即可获得系统功能更新。
- 框架内置页面（系统模块）不可被同名组件覆盖；业务页面放在业务项目自己的 `src/modules/` 下。
- 已发布框架的迁移文件只能追加，不得修改（校验值会与历史记录比对）。
