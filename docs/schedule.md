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
| `Command` | 编码中的 `.` 换成 `:`（如 `example:report`） |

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
| `AsCommand("example:report")` | 手动执行时使用的命令名 |
| `Remark(text)` | 备注 |

约束（应用启动时校验，`PrepareTasks` 在调度装配时再次检查）：

- `Code` 非空、无首尾空白、全局不重复，否则启动失败；
- `Handler` 与 `Command` 至少要有一个。

调用 `module.Disable()` 后其任务仍会被收集，但标记为 `ModuleDisabled`，执行时被拒绝、列表显示 `module-disabled`。

## 运行模式

| 模式 | 启动命令 | 说明 |
| --- | --- | --- |
| `http` | `app --mode=http` | 只提供 HTTP，不做定时执行 |
| `schedule` | `app --mode=schedule` | 只运行调度执行器（前台阻塞） |
| `all` | `app` / `app --mode=all` | HTTP + 调度器；`schedule.enabled=false` 时只起 HTTP 并告警 |

调度执行器负责：按 cron 触发、单节点互斥（Redis）、重叠跳过/等待、运行窗口、最大运行时长（超时记为 `timeout`）、写执行日志与心跳。

轮询（`schedule.pollInterval`）与请求心跳都是固定的后台查询，开启 `database.debug` 时会反复刷屏，
因此它们使用降噪数据库日志器：只忽略 Debug 级别，`logger.level` 设为 `info` 以上即安静；任务处理器的 SQL 不受影响。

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
- `criticalReserved` 为 0 时取消预留；最大值限制为 `maxConcurrent - 1`，至少保留一个普通任务可用名额。
- 关键分类属于代码定义，修改后台任务分组、名称、默认启用状态不能改变分类。任务可在运行时被后台启用，故已注册且所属模块未停用的关键任务会保留预留名额。
- 定时触发和手动执行共用同一并发限制；预留不抢占已运行任务，也不增加总并发。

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
id, err := schedule.RequestRun(ctx, "example.report")   // 排队，返回请求 ID
status, err := schedule.GetRequest(ctx, id)
```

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

后台内置页面：计划任务（`/adminx/schedule-task`）、执行请求（`/adminx/schedule-request`）、计划任务日志（`/adminx/schedule-log`），权限码 `sys:scheduleTask`、`sys:scheduleRequest`、`sys:scheduleLog`。

内置任务：

| 编码 | 名称 | 默认 |
| --- | --- | --- |
| `system.menu-sync` | 同步系统菜单 | 每天 03:00，默认停用 |
| `system.test` | 测试任务 | 默认停用 |

## 校验工具

```go
schedule.Validate(cron, mode, times, maxRuntime)   // 校验 cron 与模式配置
schedule.ValidateRunWindow("01:00", "05:00")       // 校验运行窗口
```

新增任务的流程：写 `Tasks()` → `schedule:sync` → 后台"计划任务"页面确认/启用 → 部署时确保有进程以 `schedule` 或 `all` 模式运行。
