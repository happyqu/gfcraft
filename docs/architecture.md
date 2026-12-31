# 架构与内部约定

本文面向需要排查问题或扩展框架的开发者。

## 启动顺序

业务先显式注册模块与应用级 Action，再调用 `gfcraft.Run()` → `run()`：

1. `app.FreezeRegistrations`：校验模块 key、任务编码与全局 Action 名称及作用域，生成运行期定义；拒绝后续注册。
2. `config.Parse`：剔除全局 `--env`/`--config`，生成本次加载的配置路径。
3. 若非 `--help`：`config.Initialize`：读取并展开配置、设置全局适配器，打印 `app_name/environment/config`。
   （`install` 等离线命令跳过此步。）
4. `cmd.Main` 按子命令分发：
   - 无子命令 → 按 `--mode` / `APP_MODE` / `app.mode` 执行 `app.Run`;
   - `--mode` → 按组件启动（http / schedule / all）；
   - 其他命令直接执行。

`app.Run(ctx, mode)`：

1. `PrepareTasks`：设置应用时区、收集并校验模块任务（不建表、不写库）。
2. 依模式启动：`schedule` → 调度器；`all` 且 `schedule.enabled` → 调度器；`http`/`all` → HTTP。
3. 等待退出信号，并排空组件。

## 路由布局

| 前缀 | 说明 |
| --- | --- |
| `/healthz` | 存活探针（`server.healthEnabled=false` 时不注册） |
| `/readyz` | 在 2 秒内检查 MySQL 系统迁移状态和 Redis 连接。依赖未就绪时返回 503。`server.healthEnabled=false` 时不注册 |
| `/admin/login`、`/admin/logout`、`/admin/config` | 公开接口（无需登录） |
| `/admin/user/*`、`/admin/role/*`、`/admin/menu/*` | 系统管理控制器路由 |
| `/admin/adminx/*` | 系统配置型页面（权限、操作日志、计划任务、用户、角色等） |
| `/admin/global-action/schema`、`/admin/global-action/action/{name}` | 应用级注册的顶部栏全局操作（默认空列表，需登录及相应权限） |
| `/admin/<module>` | 业务模块后台路由，默认校验后台登录态，业务模块继续声明操作权限 |
| `/api/<module>` | 业务模块 API 路由 |

网关约定：前端请求 `/api/admin/...` 时由 nginx（或 Vite 代理）剥离首个 `/api` 转发到 `/admin/...`。

## 认证与鉴权

- **登录态**：登录接口生成随机 Token，Redis 以 Token 摘要为键存储账号身份；前端把 Token 存 localStorage 并随请求发 `X-Token` 头，不依赖 Cookie。
- 登录成功响应在会话写入 Redis 成功后发送。登录 IP 规则、限流和后台日志共用 `server.trustedProxies` 配置解析出的地址。
- **校验**：每次鉴权原子读取 Token 凭据并按需刷新 TTL，再校验账号状态、冻结状态及密码版本。禁用、冻结、删除、改密或要求强制改密均阻断旧凭据（401）。同一请求复用已验证身份。
- **权限**：Casbin RBAC，主体命名为 `admin:user:<id>`，角色为 `role:admin:<code>`，超级管理员策略 `role:admin:administrator → admin:*`。策略存 `casbin_rule` 表，通过 Redis 中的策略版本号在实例间广播变更。
- **敏感授权写入**：用户/角色的增删改、状态及密码管理、角色授权、菜单角色分配在同一权限事务内，先锁定内置超级角色行，再读取完整保存策略和独立的有效策略快照；重新检查操作者账号状态、密码版本、操作权限及授权范围。禁用角色和同事务新授予的权限不能扩大本次操作者权限。普通请求仍使用原有共享执行器和 Redis 版本检查，不对每次读请求加数据库锁。
- **失败语义**：未登录/过期返回 401；无权限返回 403；业务错误默认 500 + 业务码。

## 统一响应与错误

所有 handler 通过 `handler.Wrap`/`WriteError` 输出统一结构：

```json
{ "success": true, "code": 0, "msg": "OK", "data": {}, "timestamp": 1700000000 }
```

- 业务错误用 `utils/exception.Error(msg, code...)`（默认码 `50000`）或 `exception.Errorf` 构造，`handler.WriteError` 会把自定义码与消息透出。
- GoFrame 校验错误（`gvalid.Error`）也会把消息透给前端；其他错误（含未加标注的内部错误）统一显示"系统错误"，避免泄露细节。
- 需要给内部错误补充上下文时用 `exception.Wrap/Wrapf`：只做标注、保留原始错误链，不会把该错误变成业务错误，因此仍会退化为默认文案。
- 前端 `request` 拦截器把 `code !== 0` 视为失败并弹提示；401 触发全局 `auth:expired` 事件。

## 数据库迁移

- 命名：`^\d{6}_[a-z0-9_]+\.sql$`，内容统一换行后计算 SHA-256 校验值。
- 拆分：按分号拆分语句，能识别引号与注释内的分号；**不支持存储过程与 `DELIMITER`**。
- 执行：先建历史表 → 校验历史（校验值变化、版本顺序）→ 写入 `dirty` 记录 → 逐条执行并更新 `statement_index` → 置为 `applied`。
- 失败：保留 `dirty` 与该语句序号；重试前必须人工核对（MySQL DDL 不可回滚）。
- 锁：所有迁移、种子、管理员创建都在 MySQL 部署锁（`deploylock`）内执行，避免多实例并发。
- 就绪检查：`seed:system`/`admin:create` 都要求迁移已就绪（`RequireReady`）。
- 基线：`migrate:baseline` 只用于接管已有库；用临时表逐列/逐索引比对（含 InnoDB 引擎、排序规则、索引列数），不匹配即失败且不做任何修改。

## 会话与缓存

- 后台凭据：Redis `admin-token-v2` 命名空间，默认 7200 秒闲置有效期，读取时限频续期（最多 5 分钟误差），注销原子删除。升级须重新登录，不支持新旧版本混合部署。
- 业务会话存储：Redis，key 前缀 `redis.prefix + app.env + ":session"`，有效期 `session.lifetime`。
- Cookie：默认 HttpOnly、SameSite=Lax；生产建议 `session.secure: true` 与合适的 `session.domain`。
- 缓存：`cache` 包提供带前缀的缓存操作；`cache.Flush` 只清理当前应用环境的默认 `cache:` 命名空间；框架不内置清空缓存的后台业务操作。自定义缓存用途可通过 `cache.Prefix(...)` 显式选择清理范围；禁止空用途批量清理。使用 SCAN + 分批 UNLINK（Redis 4.0+），不会执行 FLUSHDB；清理并非原子快照，并发写入的缓存可能保留。
- 登录限流使用独立的 `login-rate:` 命名空间，不受普通缓存清理影响。升级时旧限流计数最多保留一分钟，应统一升级所有实例，避免新旧版本分别计数。
- 分布式锁：`redislock`（租约 ID + Lua 脚本原子释放/续期），默认组 `redis.default`。

## 文件存储

`storage` 抽象为"逻辑磁盘"：

```go
storage.Put(ctx, "upload/a.png", reader)
view, _ := storage.View(ctx, "upload/a.png")   // → {Ref, URL}
```

- `storage.diskRef.enabled` 默认关闭，数据库只保存相对路径，同时兼容读取历史 `disk://path`；开启后保存并解析 `disk://path`。`ResolveURL` 始终支持相对路径和单个前导 `/` 的站点相对路径，对公开磁盘直出 URL，对私有磁盘生成限时签名 URL。
- 本地驱动默认根目录 `resource/public`，由 nginx 提供访问。核心只内置 local，业务通过 `storage.Register` 接入可选驱动；OSS 驱动位于 `drivers/oss`，由业务显式导入并注册，服务端上传与签名 URL 不暴露直传凭据。
- 上传目录按服务端资源前缀隔离，并拒绝可执行/主动文档类扩展名。

## 退出与信号

- `processContext` 监听 SIGINT/SIGTERM，取消运行上下文。
- `shutdownComponents` 并行排空 HTTP 与调度器，总时限 `app.shutdownTimeout + 1s`；HTTP 的 `GracefulTimeout` 与该配置对齐。
- 调度器在时限内等待已接收任务结束；`schedule:run` 的单次执行同样响应信号。

## Casbin 与菜单文件位置

- `manifest/casbin/model.conf` 以相对路径加载：进程必须在包含 `manifest/` 的工作目录运行。
- 系统菜单 `manifest/menu/modules/system.yaml` 编译进二进制；业务菜单从工作目录的 `manifest/menu/menu.yaml` 索引读取。
- 框架迁移与内置菜单随版本发布，业务不要修改框架目录下的这些文件。

## 测试与验证

```bash
go build ./...        # 编译
go test ./...         # 单元测试；MySQL 集成测试需要相应测试 DSN
```

前端验证：

```bash
cd web
npm run test          # Node 原生测试
npm run build         # 库包构建
npm pack --dry-run    # 检查发布内容
```
