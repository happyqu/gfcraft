# 业务模块接入

## 主动模块注册

每个业务模块在自己的包内显式注册，入口只负责组装应用。

```go
// internal/module/shop/register.go
func Register() {
	module := gfcraft.RegisterModule("shop")
	module.API(RegisterAPI)
	module.Admin(RegisterAdmin)
	module.Task("shop.cleanup", "清理订单", cleanup).
		DailyAt("02:30")
}
```

```go
// cmd/server/main.go
func main() {
	shop.Register()
	member.Register()
	actions.Register()
	gfcraft.Run()
}
```

| 模块方法 | 用途 |
| --- | --- |
| `gfcraft.RegisterModule(key)` | 创建并注册一个业务模块 |
| `module.API(register)` | API 路由注册函数 |
| `module.Admin(register)` | 后台路由注册函数 |
| `module.Task(code, name, handler)` | 直接注册任务，返回现有任务 Builder |
| `module.Disable()` | 停用模块路由和任务 |

- 未使用的能力无需注册；API、Admin 各允许一个非空路由注册函数，内部仍使用 GoFrame 原生路由。
- 模块 key 只允许 `[A-Za-z0-9_-]`，1–80 字符，不能重复，不能使用保留 key：`system`、`user`、`role`、`menu`、`adminx`、`global-action`。
- 在 `Run` 前串行注册，启动时统一校验并生成运行期定义，不支持热注册。
- 注册时不读取运行配置、不连接数据库；路由注册函数延迟到 HTTP 初始化执行，任务和 Action Handler 延迟到实际触发时执行。
- Global Action 属于应用级注册，不属于 Module。

## 路由挂载

`module.API(...)` 挂到 `/api/<key>`，`module.Admin(...)` 挂到 `/admin/<key>`（`/admin` 组内已注册系统模块的路由，业务前缀不会冲突）：

```go
func RegisterAPI(g *ghttp.RouterGroup) {
	// 最终路径：/api/example/list
	g.GET("/list", handler.Wrap(ExampleList))
}

func RegisterAdmin(g *ghttp.RouterGroup) {
	// 最终路径：/admin/example/list，需登录 + RBAC
	g.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(auth.Permission("example:list"))
		group.GET("/list", handler.Wrap(ExampleList))
	})
}
```

所有 `module.Admin(...)` 路由默认先校验后台登录态，不需要重复添加 `auth.LoginRequired`。业务模块仍须按操作添加权限校验（例如 `auth.Permission`），AdminX 已内置资源权限校验。无需后台登录的业务接口应注册在 `module.API(...)` 下，并按业务需要自行鉴权。系统公开登录、退出、配置接口保持原有行为。

停用的模块不会挂载路由，但 Key 会进入 `disabledModules`，后台菜单接口返回后前端会隐藏这些菜单并拒绝跳转。

## 后台鉴权

`auth` 包提供与系统后台一致的认证/鉴权中间件：

| 函数 | 说明 |
| --- | --- |
| `auth.LoginRequired` | 仅校验登录态（会话 token + 账号状态 + 密码版本）；`module.Admin(...)` 已默认挂载 |
| `auth.Permission(code)` | 登录 + 指定权限码 |
| `auth.PermissionAny(codes...)` | 登录 + 任一权限码即可 |
| `auth.OperationLog(module, action)` | 记录操作日志 |
| `auth.AdminUserID(ctx)` / `auth.AdminSubject(ctx)` | 取当前后台用户 ID / Casbin 主体 |

同一次 HTTP 请求中的登录与权限中间件复用已验证的账号身份；新的请求仍重新校验账号状态和密码版本，不引入跨请求缓存。

前端权限只负责显示与导航，**业务 API 必须服务端校验**。

### 自定义登录

`auth.SetLoginHandler` 在 `gfcraft.Run` 之前调用，完整替换 `/admin/login` 的处理函数。
自定义处理函数可自由解析请求体、决定认证因子及返回结构。
默认登录也使用以下公开能力，不需要直接操作 Session 或引用 `internal`：

| API | 用途 |
| --- | --- |
| `CheckLoginRate(r, username)` | Redis 登录尝试频率限制 |
| `CheckLoginIP(r)` | 系统登录 IP 规则 |
| `FindLoginAccount(ctx, username)` | 查询启用的系统账号 |
| `FindLoginAccountByID(ctx, userID)` | 按服务端绑定的账号 ID 查询 |
| `account.VerifyPassword(ctx, password)` | 复用默认密码验证 |
| `account.ID()` / `Username()` / `Email()` / `Phone()` | 读取账号安全元数据 |
| `account.PasswordVersion()` | 服务端多步认证挑战绑定 |
| `CompleteLogin(r, account)` | 最终签发会话及 Token，返回默认用户信息和权限 |
| `RecordLoginAttempt(r, username, account, startedAt, err)` | 记录最终登录结果 |

下面是业务自定义密码登录的完整处理函数。可在最终签发之前增加业务校验：

```go
import (
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft/auth"
	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/utils/exception"
)

func myLogin(r *ghttp.Request) {
	ctx := r.Context()
	username := r.Get("username").String()
	password := r.Get("password").String()
	startedAt := time.Now()

	if err := auth.CheckLoginRate(r, username); err != nil {
		handler.WriteError(r, err)
		return
	}

	var account *auth.LoginAccount
	var err error
	defer func() {
		auth.RecordLoginAttempt(r, username, account, startedAt, err)
	}()

	if err = auth.CheckLoginIP(r); err != nil {
		handler.WriteError(r, err)
		return
	}
	account, err = auth.FindLoginAccount(ctx, username)
	if err != nil {
		handler.WriteError(r, err)
		return
	}
	var ok bool
	ok, err = account.VerifyPassword(ctx, password)
	if err == nil && !ok {
		err = exception.Error("用户名或密码错误")
	}
	if err != nil {
		handler.WriteError(r, err)
		return
	}

	// 在此完成业务所需的全部其他认证因子及安全策略。
	var result *auth.LoginResult
	result, err = auth.CompleteLogin(r, account)
	if err != nil {
		handler.WriteError(r, err)
		return
	}
	handler.Success("OK", result, r)
}
```

多请求 2FA、邮箱验证码或 SSO 必须遵循以下边界：

- 查询到账号不代表已经完成认证；`CompleteLogin` 也不会代替业务验证密码、验证码、IP 或限流规则。
- 挑战状态由业务服务端保存，绑定账号 ID、`PasswordVersion()`、过期时间及一次性消费状态；不得相信客户端传入的账号 ID 或密码版本。
- 二次验证时重新查询绑定的账号、比对挑战中的密码版本，并重新执行适用的安全策略；全部验证通过、挑战原子消费后才签发 Session。签发本身还会重新检查账号启用状态及密码版本。
- 中间挑战不是登录成功，不应写入已登录 Session 或记录为成功登录。失败次数、账号冻结、验证码发送与验证、挑战清理由业务自定义；框架不会预设这些流程。
- 不要把密码、验证码或其他敏感凭据写入登录日志、挑战响应或错误信息。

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

全局操作在应用级注册，不依附任何业务模块。通过 `gfcraft.GlobalActions().Action(name, label)` 使用与 Page Action 相同的 Builder，应用入口显式调用全局操作注册函数。框架默认不提供业务全局操作，模块停用不会自动移除应用级操作。详见 [AdminX 全局操作](adminx.md#全局操作)。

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
func RegisterTasks(module *gfcraft.Module) {
	module.Task("example.cleanup", "示例清理任务", cleanup).
		DailyAt("02:30")
}
```

也可以直接在模块的 `Register()` 中声明任务。无需返回任务数组或提供构造回调，启动时读取 Builder 的最终定义。

任务编码全局唯一（重复会导致启动失败）；模块停用后其任务仍可列出但会被标记为 `module-disabled`。详见 [schedule.md](schedule.md)。

## 与系统模块的边界

- 修改用户、角色、权限、菜单应调用系统服务（例如业务代码需要同步角色时），不要直接写系统表。
- 业务表不要复用 `sys_` 前缀。
- 系统表结构升级由框架迁移负责，业务表由业务项目自行管理。
