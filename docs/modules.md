# 业务模块接入

## 函数式模块注册

每个业务模块在自己的包内声明模块，应用入口只需组合模块，不必维护大型结构体配置。

```go
// 业务模块 ops/module.go
func Module() gfcraft.Module {
	return gfcraft.NewModule("ops",
		gfcraft.WithAdmin(RegisterAdmin),
		gfcraft.WithTasks(Tasks),
		gfcraft.WithGlobalActions(GlobalActions),
	)
}
```

```go
// cmd/server/main.go
gfcraft.Run(
	gfcraft.WithModules(shop.Module(), ops.Module()),
)
```

单个简单模块也可直接使用 `gfcraft.WithModule("ops", gfcraft.WithGlobalActions(ops.GlobalActions))`。
支持 `WithAPI`、`WithAdmin`、`WithTasks`、`WithGlobalActions` 和 `WithDisabled`；不使用的能力无需声明。
模块按声明顺序追加，重复或非法 Key 仍由原有启动校验拒绝。
函数式选项只保存注册函数，不提前运行这些函数。

旧的 `gfcraft.Run(gfcraft.Options{Modules: ...})` 形式仍兼容。

## Module 定义

```go
type Module struct {
	Key           string                 // 稳定标识：路由前缀 + 菜单归属
	Disabled      bool                   // 停用后不注册 API/Admin 路由及全局操作
	API           func(*ghttp.RouterGroup)
	Admin         func(*ghttp.RouterGroup)
	Tasks         func() []task.Task
	GlobalActions func() []*adminx.Action // 可选：后台顶部栏全局操作
}
```

约束（启动前校验，失败直接退出）：

- `Key` 只允许 `[A-Za-z0-9_-]`，1–80 字符；
- 不能使用保留 Key：`system`、`user`、`role`、`menu`、`adminx`、`global-action`；
- 不能重复。

## 路由挂载

`Module.API` 挂到 `/api/<Key>`，`Module.Admin` 挂到 `/admin/<Key>`（`/admin` 组内已注册系统模块的路由，业务前缀不会冲突）：

```go
func RegisterAPI(g *ghttp.RouterGroup) {
	// 最终路径：/api/example/list
	g.GET("/list", handler.Wrap(ExampleList))
}

func RegisterAdmin(g *ghttp.RouterGroup) {
	// 最终路径：/admin/example/list，需登录 + RBAC
	g.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(auth.LoginRequired)
		group.Middleware(auth.Permission("example:list"))
		group.GET("/list", handler.Wrap(ExampleList))
	})
}
```

停用的模块不会挂载路由，但 Key 会进入 `disabledModules`，后台菜单接口返回后前端会隐藏这些菜单并拒绝跳转。

## 后台鉴权

`auth` 包提供与系统后台一致的认证/鉴权中间件：

| 函数 | 说明 |
| --- | --- |
| `auth.LoginRequired` | 仅校验登录态（会话 token + 账号状态 + 密码版本） |
| `auth.Permission(code)` | 登录 + 指定权限码 |
| `auth.PermissionAny(codes...)` | 登录 + 任一权限码即可 |
| `auth.OperationLog(module, action)` | 记录操作日志 |
| `auth.AdminUserID(ctx)` / `auth.AdminSubject(ctx)` | 取当前后台用户 ID / Casbin 主体 |

前端权限只负责显示与导航，**业务 API 必须服务端校验**。

### 权限码命名

系统内置约定（可作为业务参考）：

| 权限码 | 含义 |
| --- | --- |
| `sys:user:query` / `create` / `update` / `delete` / `export` | 用户管理各操作 |
| `sys:role:*`、`sys:menu:*`、`sys:permission:*` | 角色、菜单、权限 |
| `sys:globalAction:{name}` | 全局操作默认权限；建议业务使用显式业务权限码 |

`rbac.ResourceRouter`（系统模块内部使用）会把 `prefix + ":" + action` 作为资源操作的权限码；AdminX 页面也沿用同一规则，见 [adminx.md](adminx.md#权限)。

超管角色 `admin:administrator` 拥有 `admin:*`，前端 `hasPerm` 对 `*` 结尾的策略会做前缀匹配。

## 全局操作

模块可通过 `GlobalActions` 注册后台顶部栏 Action，使用 `adminx.GlobalAction(name, label)` 声明确认框、表单、业务权限和处理函数。框架自动合并已启用模块的操作并提供统一 schema 与执行接口；没有注册时顶部栏不显示业务操作。全局操作名称必须唯一。详见 [AdminX 全局操作](adminx.md#全局操作)。

## 菜单配置

系统菜单编译在框架里（`manifest/menu/modules/system.yaml`），业务菜单由业务项目提供。

### 索引文件

在业务项目工作目录下放置 `manifest/menu/menu.yaml`：

```yaml
modules:
  - key: example
    file: modules/example.yaml
    order: 20
```

搜索顺序（第一个命中即用）：

1. `manifest/menu/menu.yaml`
2. `server/manifest/menu/menu.yaml`
3. `../server/manifest/menu/menu.yaml`

找不到索引即视为"只有系统菜单"，不报错。

### 模块文件

```yaml
key: example
title: 示例模块
icon: Document
order: 20
enabled: true
pages:
  - key: demo
    title: 示例
    type: adminx          # adminx / adminx-form / custom / external-blank / external-iframe
    table: example_demo   # type=adminx 时必填
    path: /example/demo
    perms: example:demo
    order: 1
    enabled: true
    children:
      - key: detail
        title: 明细
        type: custom
        path: /example/detail
        component: modules/example/views/Detail
```

字段说明：

| 字段 | 说明 |
| --- | --- |
| `key` | 模块/页面稳定标识，`[A-Za-z0-9_-]+`；模块 key ≤ 80，模块+页面组合 ≤ 191 |
| `title` | 必填 |
| `type` | 省略时有子节点为 `custom`，否则 `adminx` |
| `table` | `adminx` 类型必填 |
| `path` | 省略时自动生成 `/<moduleKey>/<kebab-key>`；外链类型必须 `http://`/`https://` 开头 |
| `component` | `custom` 类型使用，对应前端 `src/<component>.vue`，如 `modules/example/views/Detail` |
| `perms` | 省略时自动生成 `<moduleKey>:<pageKey>` |
| `order` | 同级排序 |
| `enabled` | 省略视为启用 |

校验规则（`menu:check` 会全部检查）：

- 不能注册 `system` 模块或模块内 `key: system`；
- 模块 key 不重复；同模块内页面 key 不重复；
- 全局 `path` 不能重复；
- `adminx` 页面必须有 `table`；
- 外链类型的 `path` 必须是合法 URL。

### 同步行为

```bash
app menu:check              # 只校验
app menu:check -m example   # 只校验业务模块；-m system 只校验内置菜单
app menu:sync --dry-run     # 预览差异
app menu:sync               # 写入
```

- 同步只新增缺失菜单、更新配置管理的展示字段（名称、路径、组件、权限、图标、类型、排序、状态）；
- 数据库中的菜单 ID、父级关系、角色授权保持不变；
- 内置系统菜单由框架提供，业务配置不能覆盖；业务想隐藏系统页面请在后台菜单管理中停用或调整授权。

## 数据库表

业务表由业务项目自行管理（用迁移工具或人工建表均可），框架不介入。
框架只需要系统表就绪，执行 `app migrate:up` 即可。

系统表结构变更随框架版本发布，通过同一个 `migrate:up` 应用，业务侧无需额外操作。

更细的执行机制见 [architecture.md](architecture.md#数据库迁移)。

## 任务

```go
func Tasks() []task.Task {
	return task.BuildAll(
		task.New("example.cleanup", "示例清理任务", func(ctx context.Context) error {
			return nil
		}).DailyAt("02:30"),
	)
}
```

任务编码全局唯一（重复会导致启动失败）；模块停用后其任务仍可列出但会被标记为 `module-disabled`。详见 [schedule.md](schedule.md)。

## 与系统模块的边界

- 修改用户、角色、权限、菜单应调用系统服务（例如业务代码需要同步角色时），不要直接写系统表。
- 业务表不要复用 `sys_` 前缀。
- 系统表结构升级由框架迁移负责，业务表由业务项目自行管理。
