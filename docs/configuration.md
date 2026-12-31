# 配置

## 文件位置与选择

框架在一次启动中**只加载一个配置文件**，不会回退到其他环境或内置默认值。

| 来源 | 优先级 | 说明 |
| --- | --- | --- |
| `--config <path>`（或 `APP_CONFIG`） | 最高 | 直接指定完整路径，可放在任意子命令之前或之后 |
| `--env <name>`（或 `APP_ENV`） | 次之 | 读取 `manifest/config/config.<name>.yaml` |
| 都未指定 | 默认 | 读取 `manifest/config/config.local.yaml` |

要点：

- 代码仓库里只有 `config.<env>.yaml.example`，**真实配置文件不入库**。启动前先复制一个。
- 选了 `--env` 时，配置文件里的 `app.env` 必须与之相等，否则启动报错。
- `--env` 会校验：不能为空、不能有首尾空格、不能含控制字符；拼接文件名时不能含 `..` 和 `<>:"/\|?*`。需要特殊路径请用 `--config`。
- 配置只在进程启动时读取一次，**修改后需重启**。
- `--help`/`-h` 时不加载配置，直接打印命令帮助。

```bash
app --env=test version
app --config=/etc/gfcraft/prod.yaml version
app version --env=test
```

## 环境变量展开

配置值中可以写 `${NAME}` 占位符，启动时从进程环境读取：

```yaml
database:
  default:
    link: "mysql:${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST}:${DB_PORT})/${DB_NAME}"
```

规则：

- 只展开 YAML/JSON 的**值节点**，不改映射键，也不拼接原始文本（不会因变量内容改变配置结构）。
- 变量未设置时，占位符替换为空字符串。展开后的值为空时，`!!int` 使用 `0`，`!!bool` 使用 `false`。
- 展开只做一次：变量值里再出现的 `${...}` 不会被二次展开。
- 保持原有 YAML 类型：普通字符串保持字符串，带类型标签的节点按原类型解码。

## 常用配置项

以下键名按代码实际读取的路径整理。未列出的键由 GoFrame 自身消费（如 `server`、`database`、`redis`、`logger`）。

### app

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `app.app_name` | 空 | 启动日志打印的 `app_name` |
| `app.env` | 必填 | 环境标识，非空字符串，参与 Redis key 前缀 |
| `app.envName` | `app.env` | 管理后台右上角显示的环境名称，支持中文，留空时显示环境标识 |
| `app.mode` | `all` | `http` / `schedule` / `all` |
| `app.timezone` | `Asia/Shanghai` | 应用时区，影响 `gtime` 与入库时间格式化 |
| `app.shutdownTimeout` | `30`（秒） | 退出时组件排空的等待秒数；同时作为 HTTP 优雅退出时限 |

`app.mode` 优先级：命令行 `--mode` > 环境变量 `APP_MODE` > 配置文件 `app.mode`。

### server

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `server.healthEnabled` | `true` | 注册存活和就绪探针。就绪检查覆盖系统迁移、默认 Redis、登录限流 Redis 和实际会话连接 |
| `server.trustedProxies` | `[]` | 可转发客户端 IP 的代理 IPv4 或 IPv6 CIDR 列表 |

登录 IP 限制、限流和后台日志默认使用直接连接的地址。配置可信代理时，将实际转发流量的代理地址加入 `server.trustedProxies`，并让代理写入 `X-Forwarded-For`。后端从离自己最近的地址向客户端检查。可信代理未提供有效地址时，登录会失败。

### 跨域访问

默认不开放跨域。前端与 API 位于不同 origin 时配置：

```yaml
server:
  cors:
    allowedOrigins:
      - "https://admin.example.com"
```

仅接受完整 HTTP(S) origin（协议、主机及非默认端口），不支持通配符、路径或 `null`。框架处理预检并暴露 Content-Disposition，不开放跨域 Cookie。跨域并非权限校验的替代。

### 后台登录

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `adminx.login.tokenLifetime` | `7200`（秒） | 后台 Token 闲置有效期，允许 1～7200 的整数秒；独立于业务 Session |

后台使用 X-Token 和 Redis，不依赖 Cookie。鉴权请求原子读取并限频刷新 TTL，续期间隔为有效期的 1/24（最多 5 分钟），因此默认实际闲置有效期约为 115～120 分钟。续期在 Redis 凭据读取时完成，随后仍检查账号状态和密码版本；数据库校验失败的请求不会放行，但可能已更新 TTL。持续请求可持续登录，无绝对过期或 Remember Me；浏览器关闭后 localStorage 仍可保留 Token。升级时旧凭据不再有效，请统一升级所有实例并重新登录。生产环境使用 HTTPS。

### session

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `session.driver` | `redis` | 只允许 `redis`，其他值启动失败 |
| `session.connection` | `session` | 使用的 Redis 配置组（`redis.<name>`） |
| `session.lifetime` | `86400`（秒） | 业务 Session 与持久化 Cookie 有效期（不控制后台 Token） |
| `session.expireOnClose` | `false` | 为 `true` 时浏览器会话 cookie（关闭即失效） |
| `session.path` | `/` | cookie path |
| `session.domain` | 空 | cookie domain |
| `session.secure` | `false` | 是否仅 HTTPS 发送 |
| `session.httpOnly` | `true` | 是否禁止脚本读取 |
| `session.sameSite` | `lax` | `lax` / `strict` / `none` / 空 |
| `session.cookie` | `gfsessionid` | 会话 cookie 名 |

Redis key 前缀由 `redis.prefix` + `app.env` + 用途（`session`、`cache` 等）拼接，空项省略。

### redis

| 键 | 说明 |
| --- | --- |
| `redis.prefix` | Redis key 命名前缀（会去掉首尾 `:`） |
| `redis.default` / `redis.session` 等 | GoFrame Redis 配置组；MN 组名可被代码引用 |

### schedule

| 键 | 默认 | 说明 |
| --- | --- | --- |
| `schedule.maxConcurrent` | `5` | 单个执行器的最大任务并发数 |
| `schedule.criticalReserved` | `0` | 显式配置后，为代码标记的关键任务预留名额 |
| `schedule.requestPendingTimeout` | `1800` | 手动请求等待领取的最长秒数；非正值使用默认值 |
| `schedule.requestRetentionDays` | `30` | 已结束请求保留天数；0 禁用自动清理，中断待核实记录不自动删除 |
| `schedule.enabled` | `true` | `false` 时 `all` 模式只启动 HTTP 并告警，`schedule` 模式返回错误 |

### storage

```yaml
storage:
  diskRef:
    enabled: false
  disks:
    local:
      driver: local
      root: resource/public      # 本地磁盘根目录
      prefix: upload             # 逻辑路径前缀
      publicBaseURL: https://cdn.example.com
```

| 键 | 说明 |
| --- | --- |
| `storage.diskRef.enabled` | 是否在数据库中写入 `disk://` 引用，默认 `false`；关闭时写入相对路径，并继续兼容读取历史 `disk://` 值 |
| `storage.default` | 默认磁盘名，缺省为 `local` |
| `adminx.upload.disk` | 后台上传文件和解析未带磁盘名的相对路径时使用的磁盘。省略时使用 `storage.default` |
| `storage.disks.<name>.driver` | 已注册的驱动名称；框架仅内置 `local`，仅名为 `local` 的磁盘可省略 driver |
| `root` | 仅 local 使用，实际存储根目录 |
| `prefix` | 逻辑路径前缀，做安全校验 |
| `publicBaseURL` | 公开访问域名（由对应驱动用于生成 URL） |
| `signedURLTTL` | 私有磁盘签名 URL 有效期，默认 `15m`，必须大于 0 且不超过 `24h` |

`storage.diskRef.enabled` 关闭时，上传和引用字段写入数据库的普通路径，同时继续读取并兼容 `disk://<disk>/<path>` 历史值；开启后写入和读取 `disk://<disk>/<path>`。切换开关不会使已有数据失效，旧引用会在再次保存时转换为相对路径。

其他驱动的专属配置放在 `storage.disks.<name>` 中，由业务注册的 Factory 读取 `DiskConfig.Options`。框架不会解释云存储厂商字段或隐式读取环境变量。使用阿里云 OSS 时，业务导入并注册 [OSS 驱动](../drivers/oss/README.md)，再添加对应磁盘配置。默认模板不含 OSS 配置。

### version

`version` 键可直接固化版本号（`version` 子命令优先读它），未配置时回退构建信息。

### 后台运行日志

在「运维管理 → 运行日志」可以选择文件、查看最新内容并翻阅较早的日志。GoFrame 写入和后台读取共用 `logger.path`。启用时去掉示例配置里 `path` 前的 `#`，相对路径以服务进程的工作目录为准。

```yaml
logger:
  level: "info"
  path: "./logs"
  file: "app-{Y-m-d}.log"
  requestBody: false
  requestBodyMaxSize: 16384
  stdout: true
  rotateExpire: "168h"
  rotateBackupLimit: 0
  rotateCheckInterval: "1h"
```

配置模板使用 GoFrame 原生滚动清理。日志器首次输出时检查，随后每小时检查一次。匹配的日志文件在最后修改超过 168 小时（7 天）后直接删除，不保留备份。将 `rotateExpire` 设为 `0` 可关闭按时间滚动。旧配置中的 `retentionDays` 需替换为上面的三个滚动配置项。

请使用独立的日志目录。GoFrame 会递归检查子目录，后台查看器只显示目录第一层的日志。默认日志使用 `app-{Y-m-d}.log`，旧版无前缀的日期日志不会被这个模板清理。业务日志按名称独立触发滚动检查，例如本次启动后首次写入 `payment` 日志时才开始检查该业务的历史文件。

查看器读取目录第一层中的普通 `.log` 文件，每次最多读取 128 KiB，打开时从文件末尾读取。已有项目升级后执行 `app menu:sync -m system` 同步入口，并为需要查看的角色分配菜单和 `sys:runtimeLog:query` 权限。

需要删除日志的角色还需分配 `sys:runtimeLog:delete` 权限。删除所有日志文件会处理目录第一层的全部普通 `.log` 文件，不受页面搜索条件限制。删除后无法恢复。

### 业务日志

请求处理中的未分类错误、后台操作审计写入失败和 AdminX 提交后回调失败使用 `logservice.Default()`，沿用全局日志文件名、等级和滚动配置。有 HTTP 请求时自动附加请求方法、路径等信息。请求参数是否记录由 `logger.requestBody` 控制。

导入 `github.com/happyqu/gfcraft/logservice`。配置上面的 `logger.path` 后，以下调用按天写入 `./logs/payment-YYYY-MM-DD.log`。未配置目录时沿用 GoFrame 的控制台或自定义输出。

```go
// 单条日志传入业务名、等级和内容。
logservice.Write(ctx, "payment", "info", "支付成功", orderID)

// 同一业务多次记录时，复用日志器和 GoFrame 的格式化方法。
log := logservice.GetLogger("payment")
log.Infof(ctx, "开始支付 order=%s", orderID)
log.Error(ctx, "支付失败", err)

// 第二个参数是最低输出等级，下面的日志器只输出 warn 及以上等级。
alerts := logservice.GetLogger("payment", "warn")
alerts.Warning(ctx, "支付回调超时", orderID)
```

业务名使用固定名称，支持字母、数字、中文、下划线、短横线和非首位的点，最多 64 个字符。空名称或非法名称回退为 `app`。同名日志写入同一文件。

将请求的 `ctx` 传给日志器即可自动附带 HTTP 方法、路径、主机和客户端 IP（遵循 `server.trustedProxies`），有值时还会附带路由模板、`X-Request-ID`、来源页面和 User-Agent。所有路由使用相同规则，无需绑定用户或接入认证逻辑。非 HTTP 场景直接记录传入的内容。

`logger.requestBody` 默认关闭。业务可以用 `logservice.WithRequestBody(ctx, enabled)` 覆盖全局默认值。只有使用返回上下文的日志受影响，原始上下文和共享日志器保持不变。

```go
log := logservice.Default()
log.Info(ctx, "沿用全局配置")
log.Error(logservice.WithRequestBody(ctx, true), "导入格式错误")
log.Warning(logservice.WithRequestBody(ctx, false), "登录失败")
```

开启后按原文记录 Query、JSON 和 URL 编码表单，不自动脱敏。密码和令牌可能明文写入控制台或文件。敏感接口应保持全局关闭，按需对个别日志开启。各模式在首次输出时生成快照并复用。后台操作审计仍使用独立的脱敏规则。

`requestBodyMaxSize` 分别限制查询参数和正文的输入及输出大小，默认 16384 字节，上限 1 MiB。已知长度超限时直接省略，分块传输最多探测限制值加 1 字节。不支持的正文类型记为 `[omitted]`。日志器不主动解析上传文件，首次输出前业务已解析表单时可记录表单字段、文件名和大小，否则仅标记 `[multipart]`。

不采集 Cookie、授权头和文件正文。业务代码主动传入的日志内容仍应自行脱敏。

`Write` 支持 `debug`、`info`、`notice`、`warn`、`error`、`critical`，未知等级返回错误。`GetLogger` 默认最低等级为 `info`，两种方式都受全局 `logger.level` 限制。业务日志继承 GoFrame 的滚动配置。

### database

使用 GoFrame 标准结构。`database.default` 为默认组；配置型页面可通过 `WithDatabaseGroup` 指定其他组。

`debug: true` 会把每条 SQL 以 Debug 级别打到日志。调度轮询与执行请求心跳每几秒执行一次，
固定语句会淹没终端，因此这两类后台查询使用独立的数据库日志器，只忽略 Debug 级别：
默认 `logger.level: all` 下仍能看到，设为 `info` 及以上时安静；接口与任务处理器自己的 SQL 不受影响。

## 部署建议

- 开发、预发、生产各一份 `manifest/config/config.<env>.yaml`，不提交仓库（或用密钥管理生成）。
- 密码、OSS AK/SK 等一律用 `${ENV}` 占位符，避免明文入库。
- 生产环境把 `session.secure` 设为 `true`，并配好 `session.domain`。
- `manifest/casbin/model.conf` 必须在进程工作目录下存在。
