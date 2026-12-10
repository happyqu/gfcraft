# GFCraft 文档

GFCraft 是基于 GoFrame v2 的模块化全栈开发套件：提供可版本化升级的核心系统、配置型后台（AdminX）、通用基础设施与后台前端。业务项目通过引入 Go 模块和前端包扩展，自身只维护业务模块、数据模型、配置和迁移。

> 当前仍处于开发阶段，尚未形成可安装的发布版本。文档描述的是仓库当前实现，不是已发布 API 承诺。

## 文档索引

| 文档 | 内容 |
| --- | --- |
| [overview.md](overview.md) | 定位、分层结构、目录说明、依赖与运行要求 |
| [getting-started.md](getting-started.md) | 从仓库到可登录后台：配置、建库、迁移、建管理员、启动 |
| [configuration.md](configuration.md) | 配置文件、`--env`/`--config`、环境变量展开、各配置段落 |
| [commands.md](commands.md) | 命令行总览：启动、迁移、菜单、调度、账号命令 |
| [modules.md](modules.md) | 业务模块接入：`gfcraft.Run`、路由挂载、菜单 YAML、业务迁移、权限码 |
| [adminx.md](adminx.md) | 配置型后台页面：Page 接口、Grid/Filter/Form/Detail、Action、导出、上传 |
| [schedule.md](schedule.md) | 计划任务：任务定义、调度模式、执行请求、命令与后台页面 |
| [architecture.md](architecture.md) | 请求链路、鉴权与权限、文件存储、数据库迁移、退出流程等内部约定 |
| [frontend.md](frontend.md) | 后台前端：构建、安装、挂载、业务页面与扩展 |

## 快速开始（TL;DR）

```bash
# 1. 准备配置（仓库内配置文件不入库，按 example 复制）
cp manifest/config/config.local.yaml.example manifest/config/config.local.yaml

# 2. 建库、执行框架迁移、补充内置角色、创建超级管理员
go run ./cmd/<你的入口> migrate:up
go run ./cmd/<你的入口> seed:system
go run ./cmd/<你的入口> admin:create --username=admin

# 3. 启动（默认 app.mode=all）
go run ./cmd/<你的入口>

# 4. 前端
cd web && npm ci && npm run dev
```

本仓库**不包含可直接运行的 `main` 包**：框架以 Go 模块形式被业务项目引用，业务项目在自己的 `main` 包中调用 `gfcraft.Run(...)`。完整步骤见 [getting-started.md](getting-started.md)。

## 约定阅读顺序

1. 先读 [overview.md](overview.md) 了解框架边界（哪些归框架、哪些归业务项目）。
2. 按 [getting-started.md](getting-started.md) 跑起一个空后台。
3. 用 [modules.md](modules.md) + [adminx.md](adminx.md) 接入第一个业务模块与配置型页面。
4. 需要定时任务时读 [schedule.md](schedule.md)。
5. 前端接入见 [frontend.md](frontend.md)。
