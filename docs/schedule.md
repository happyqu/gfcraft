# 计划任务

## 任务定义

业务直接在模块中注册任务，使用 `schedule/task` 的 Builder，不再返回任务集合或传入任务定义回调：

```go
func Register() {
	module := gfcraft.RegisterModule("example")
	module.Task("example.report", "日报生成", generateDailyReport).
		DailyAt("03:00").
		Timeout(10 * time.Minute).
		Remark("生成前一日数据")
}
```

`module.Task` 返回同一个可链式配置的任务 Builder，`Run` 时才生成最终定义；无需调用 `Build()`。保留 `task.New` 和 `task.BuildAll` 供独立任务定义使用。Builder 为可变指针对象，需要分别配置的任务应分别创建。

`task.New(code, name, handler)` 的默认值：

| 字段 | 默认 |
| --- | --- |
| `Group` | 编码中 `.` 之前的部分（如 `example`），无点则为 `default` |
| `Cron` | `0 * * * * *`（每分钟） |
| `Enabled` | `true` |
| `Mode` | `normal` |
| `NoOverlap` | `true`（重叠时跳过） |
| `SingleNode` | `true`（集群内单节点执行） |
| `Critical` | `false`（普通任务） |
| `MaxRuntime` | 5 分钟 |

常用构建方法：

| 方法 | 说明 |
| --- | --- |
| `Cron("0 */5 * * * *")` | 六段式（秒 分 时 日 月 周） |
| `EveryMinute()` / `EveryFiveMinutes()` / `Hourly()` / `DailyAt("HH:MM")` | 常用周期 |
| `Enabled(bool)` / `Disabled()` | 默认启用状态 |
| `Mode(schedule.ModeNormal/ModeOnce/ModeTimes)` | 执行模式 |
| `Times(n)` | 指定次数模式（等价 `Mode(times).Times(n)`） |
| `AllowOverlap()` | 允许并发（取消重叠跳过） |
| `EveryNode()` | 每个节点都执行（取消单节点限制） |
| `Critical()` | 标记关键任务，可使用预留的并发名额 |
| `Timeout(d)` | 单次最长运行时间 |
| `Between("01:00", "05:00")` | 允许执行的时间窗口 |
| `Environments("prod", "staging")` | 仅在指定环境注册 |
| `Remark(text)` | 备注 |

约束（应用启动时校验，`PrepareTasks` 在调度装配时再次检查）：

- `Code` 非空、无首尾空白、全局不重复，否则启动失败；
- 必须提供 `Handler`。CLI 通过 `schedule:run --task=<code>` 调用同一个处理器。

调用 `module.Disable()` 后其任务仍会被收集，但标记为 `ModuleDisabled`，执行时被拒绝、列表显示 `module-disabled`。

## 运行模式

| 模式 | 启动命令 | 说明 |
| --- | --- | --- |
| `http` | `app --mode=http` | 只提供 HTTP，不做定时执行 |
| `schedule` | `app --mode=schedule` | 只运行调度执行器（前台阻塞） |
| `all` | `app` / `app --mode=all` | HTTP + 调度器；`schedule.enabled=false` 时只起 HTTP 并告警 |

调度执行器负责：按 cron 触发、单节点互斥（Redis）、重叠跳过/等待、运行窗口、最大运行时长（超时记为 `timeout`）、写执行日志与心跳。

轮询（`schedule.pollInterval`）、请求抢占、心跳及完成状态更新使用独立的 ORM 查询对象与降噪 Logger（过滤 Debug，保留其他级别）。GoFrame 复用原数据库连接池，不修改共享数据库的 Logger，不需要额外数据库配置或连接池。任务处理器、任务执行日志及普通接口继续使用原业务数据库配置。

每轮轮询读取一次配置用于刷新定时任务。查到待领取的手动请求后，执行器按候选任务编码从主库读取运行配置。

轮询取消后不再领取新请求；已经领取的请求使用独立执行上下文排空，仍受任务自身的超时及应用优雅退出等待时限约束。心跳和最终状态更新不继承本轮轮询的取消信号。

## 关键任务与并发名额

业务自行声明哪些任务是关键任务，框架不识别任何特定任务编码或分组：

```go
module.Task("ops.monitor", "关键监控", monitor).
	EveryMinute().
	Critical()
```

```yaml
schedule:
  maxConcurrent: 5
  criticalReserved: 1
```

- 有关键任务时：普通任务最多同时占用 4 个名额，关键任务可使用所有剩余名额，总并发仍不超过 5。
- 没有启用模块注册关键任务时：不预留名额，普通任务可使用全部 5 个名额。
- `criticalReserved` 默认是 0，所有任务共用同一并发上限。需要预留时可显式设置，最大值为 `maxConcurrent - 1`。
- 关键分类属于代码定义，修改后台任务分组、名称、默认启用状态不能改变分类。任务可在运行时被后台启用，故已注册且所属模块未停用的关键任务会保留预留名额。
- 定时触发和手动执行共用同一并发限制；预留不抢占已运行任务，也不增加总并发。

## 分布式触发去重

默认 `SingleNode=true` 的定时任务使用两层 Redis 保护：

- 执行锁 `schedule:task:<code>`：防止同一任务在不同节点同时执行，处理器结束后释放。
- 周期标记 `schedule:trigger:<code>:<unix-second>`：使用计划周期的标准时间戳，通过 SET NX PX 原子领取；任务结束后仍保留，避免其他节点稍晚处理同一周期时重复执行。

每个执行器共用一个时钟，每秒采样一次，只派发到期任务。采样得到的触发时间用于 Redis 去重。日历表达式按应用时区匹配。单节点任务的 `#` 在第 0 秒匹配，`@daily` 等别名按日历边界触发，`@every 5s` 等间隔任务按 Unix 时间对齐。间隔必须为正整数秒。

标记有 TTL；超过允许延迟的回调直接跳过，不补跑错过的周期。各实例应使用同一 Redis、应用前缀、时区、任务配置及同步的系统时钟。框架不保证任意故障下的恰好一次执行：Redis 数据丢失、实例宕机及业务操作结果不明确时，关键业务仍需使用业务幂等保护。

`EveryNode()` 的间隔任务按各节点登记时间计算周期。`#` 和日历别名可在匹配分钟内的任一秒触发，两次触发至少间隔一分钟。分布式周期标记仅用于单节点定时触发。后台手动执行和 CLI 共享执行并发限制，并按任务配置获取执行锁。

## 状态与常量

```go
schedule.ModeNormal / ModeOnce / ModeTimes
schedule.StatusIdle / Running / Success / Failed / Timeout / Skipped
schedule.TriggerSchedule / TriggerManual
schedule.WhenBusySkip / WhenBusyWait
```

## 手动执行

HTTP 进程**不直接执行**任务。后台点击"执行"会写入执行请求表（`sys_schedule_request`），由调度执行器领取后执行，可通过 `schedule.GetRequest` / `schedule.LatestRequests` 轮询状态。

```go
id, err := schedule.RequestRun(ctx, "example.report")   // 排队；已有 pending/running 时返回原 ID
status, err := schedule.GetRequest(ctx, id)
```

同一任务最多保留一个新提交的待领取/执行中请求。提交时短事务锁定对应任务行，多实例并发提交也会复用相同请求编号；任务结束后可以再次手动提交。手动执行次数不计入定时任务的 once/times 配额，也不影响 CLI 同步执行语义。

```yaml
schedule:
  requestPendingTimeout: 1800 # 等待领取的最长秒数
  requestRetentionDays: 30   # 已结束请求保留天数，0 表示不自动删除
```

- 等待时间从数据库创建时间计算，过期请求标记 `expired`，不会执行处理器；即使还未被后台批量标记，领取时也会拒绝。重新提交会创建新请求。
- 已领取的请求不受等待期限限制，继续遵循现有任务执行超时、心跳和优雅退出逻辑。心跳中断结果未知，不自动重试。
- 执行器每分钟各处理最多 500 条过期请求、500 条心跳中断请求和 500 条超过保留期限的已结束请求。已结束状态包括成功、失败、超时、跳过和等待超时。需要长期留存时可关闭自动删除。
- 不自动删除计划任务执行日志，原有日志管理功能保持不变。
- 自 v0.1.5 起，请求队列索引已包含在系统基线中。旧库升级前先[核对迁移历史](getting-started.md#4-建库并执行业务框架迁移)。

命令行立即执行（同步、前台）：

```bash
app schedule:run --task=example.report
```

## 命令与后台页面

| 命令 | 说明 |
| --- | --- |
| `schedule:list` | 列出任务与同步状态（`pending-sync` 表示尚未写入任务表） |
| `schedule:sync` | 把代码中已知任务定义同步到任务表；已有任务的运行配置仍由后台维护 |
| `schedule:run --task=<code>` | 立即执行一次 |
| `schedule:reset --task=<code>` | 清空已领取次数并推进代次，使 once / times 模式重新可用 |
| `--mode=schedule` | 前台运行执行器 |

`schedule:sync` 会报告软删除记录占用的任务编码。

后台修改执行配置时，在同一事务中推进执行代次并清零已领取次数。编辑备注保留执行次数。

后台内置页面：计划任务（`/adminx/schedule-task`）、执行请求（`/adminx/schedule-request`）、计划任务日志（`/adminx/schedule-log`），权限码 `sys:scheduleTask`、`sys:scheduleRequest`、`sys:scheduleLog`。

内置任务：

| 编码 | 名称 | 默认 |
| --- | --- | --- |
| `system.menu-sync` | 同步系统菜单 | 每天 03:00，默认停用 |

## 校验工具

```go
schedule.Validate(cron, mode, times, maxRuntime)   // 校验 cron 与模式配置
schedule.ValidateRunWindow("01:00", "05:00")       // 校验运行窗口
```

新增任务的流程：通过 `module.Task(...)` 注册 → `schedule:sync` → 后台"计划任务"页面确认/启用 → 部署时确保有进程以 `schedule` 或 `all` 模式运行。
