# 命令行

## 调用形式

```bash
app [--env=<name>] [--config=<path>] [--mode=http|schedule|all] [command] [args...]
```

`--env` 与 `--config` 是全局选项，可以放在子命令**之前或之后**；`--` 之后的内容原样透传，不再解析全局选项。

| 全局选项 | 等价环境变量 | 说明 |
| --- | --- | --- |
| `--env=name` | `APP_ENV` | 选择 `manifest/config/config.<name>.yaml`，并校验文件内 `app.env` |
| `--config=path` | `APP_CONFIG` | 直接指定配置文件路径（优先于 `--env`） |
| `--mode=...` | `APP_MODE` | 选择启动组件：`http` / `schedule` / `all` |

## 启动类命令

无子命令即为启动，通过 `--mode` 选择组件：

| 命令 | 说明 |
| --- | --- |
| `app install` | **初始化项目**：生成 Makefile、配置、权限模型和 GoFrame CLI 文件（离线） |
| `app`（无子命令） | 按 `--mode` > `APP_MODE` > `app.mode`（默认 `all`）启动 |
| `app --mode=http` | 只启动 HTTP 服务 |
| `app --mode=schedule` | 只启动调度执行器（前台运行） |

### 初始化项目

新项目执行 `go mod init` 并引入 GFCraft 后，在 `go.mod` 所在目录运行：

```bash
go run github.com/happyqu/gfcraft/cmd/gfcraft install
```

安装会创建以下文件：

```
main.go                             业务入口，与 go.mod 同级
Makefile                            加载 GoFrame 的 hack/hack.mk
hack/config.yaml                    GoFrame CLI 的 DAO 配置
hack/hack-cli.mk                     GoFrame CLI 安装目标
hack/hack.mk                         GoFrame 开发命令
hack/.gitignore                    排除本地 DAO 数据库连接
manifest/config/.gitignore          排除运行配置，保留示例模板
manifest/config/config.local.yaml   本地配置（0600 权限，不入库）
manifest/casbin/model.conf          权限模型（启动必需）
```

已有业务入口可通过 `go run main.go install`、`go run . install` 或 `app install` 生成 `Makefile`、应用配置、权限模型和 `hack/` 文件。安装会创建 DAO 输出目录 `internal/`。
编辑 `hack/config.yaml` 的 `link` 后，可在项目根目录执行 `gf gen dao`。该文件已由 `hack/.gitignore` 排除。`make dao` 会在未安装 `gf` 时按项目版本临时运行 CLI，可在 Windows 和 Linux 使用。

生成的配置已完成本地化处理：

- `app.app_name` 取当前目录名，`env` 取 `--env` 指定的环境；
- 新建 prod 配置保留 `${APP_PASSWORD_KEY}`，其他环境自动生成随机密钥。生产部署前生成一次高强度随机值，安全备份并长期注入所有共享同一数据库的实例。已有项目继续使用原值，更换会导致已有密码失效。
- 安装生成 `manifest/config/.gitignore`，排除环境配置。已有忽略文件会保留，请检查其规则。已被 Git 跟踪的文件仍需另行处理。
- 默认只生成本地磁盘配置，不需要任何云存储凭据；
- 数据库连接保留 `${DB_DSN}`，因为只有使用者知道自己要连哪个库。

选项：

| 选项 | 说明 |
| --- | --- |
| `--env=dev` | 生成 `config.dev.yaml`，同时写入 `app.env` |
| `--app-name=demo` | 指定应用标识，默认取目录名 |
| `--force` | 覆盖当前环境的应用配置和权限模型 |
| `--reset-hack` | 覆盖已有的 GoFrame CLI 配置和 Makefile 片段 |
| `--yes` | 配合覆盖选项跳过确认，用于脚本 |

#### 重复执行

`install` 可以安全地重复运行：

- **默认**：已存在的文件全部跳过，用户修改（连接串、站点标题等）不受影响，
  只会补上缺失的文件。项目已初始化时直接返回"无需重复安装"。
- **`--force`**：会重置当前环境的应用配置，因此执行前会要求输入 `y` 确认：

  ```
  将覆盖以下文件，其中已有的修改会被重置。
    manifest/config/config.local.yaml
    manifest/casbin/model.conf
  请确认要继续？[y/N]:
  ```

  非交互环境（无 stdin）视为拒绝，不会做任何修改。自动化场景可加 `--yes`。

- **`--reset-hack`**：单独重置 `hack/config.yaml`、`hack/hack-cli.mk` 和 `hack/hack.mk`。普通 `--force`、`--env` 重装不会清除已经填写的 DAO 连接。`hack/.gitignore`、`main.go` 和 `Makefile` 始终保留。

> **密码密钥始终保留。** 覆盖配置时会沿用原有的 `app.password.key`，
> 因为密钥变化会让库中所有已保存的密码哈希失去校验能力，等同于全员无法登录。
> 需要重置密钥只能手工修改该行。

完整流程：

```bash
app install                          # 1. 生成配置
# 编辑 manifest/config/config.local.yaml 中的数据库连接，或设置 DB_DSN
export DB_DSN="mysql:user:pass@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=true"

mysql -e "CREATE DATABASE mydb DEFAULT CHARSET utf8mb4"   # 2. 建库
app migrate:up                       # 3. 建系统表
app seed:system                      # 4. 初始化内置角色
app admin:create --username=admin    # 5. 创建超级管理员
app menu:sync                         # 6. 初始化后台菜单
app                                  # 7. 启动
```

生产环境可通过 `app install --env=prod` 生成 `manifest/config/config.prod.yaml`。后续命令用 `--env=prod` 或 `APP_ENV=prod` 选择该配置。

`install` 属于**离线命令**：不加载配置、不连接数据库，
因此在环境变量尚未配置的全新项目上也能直接使用。

`all` 模式下：

- `schedule.enabled=true`：同时启动 HTTP 与调度器。
- `schedule.enabled=false`：只启动 HTTP，并记录告警日志。需要调度执行器时用 `--mode=schedule`。

退出（SIGINT/SIGTERM）时，HTTP 与调度器并行排空，总时限为 `app.shutdownTimeout`（默认 30 秒）。

## 数据库迁移

| 命令 | 说明 |
| --- | --- |
| `migrate:status` | 只读，列出迁移状态：`名称 状态 statement=N` |
| `migrate:up` | 执行待应用的迁移 |
| `migrate:baseline` | 核对已有库结构并登记为基线（用于接管存量库） |

迁移文件放在框架的 `manifest/migrations/`，随版本发布。业务项目不维护自己的迁移。

行为要点（完整说明见 [architecture.md](architecture.md#数据库迁移)）：

- 迁移文件命名 `^\d{6}_[a-z0-9_]+\.sql$`，按版本号排序执行；版本号重复或命名非法会整体报错。
- 每条迁移记录版本、文件名、SHA-256 校验值与状态；执行前校验历史，已修改过的文件会被拒绝。
- 迁移以 `dirty` → 执行语句 → `applied` 推进，中途失败保留 `statement_index`，重试前必须人工检查（MySQL DDL 不可回滚）。
- 记录表为 `sys_schema_migration`。
- 迁移都在数据库级部署锁内执行，避免多实例并发迁移。

## 菜单

| 命令 | 说明 |
| --- | --- |
| `menu:check [-m <module>]` | 只读校验菜单配置（内置 system + 业务菜单索引） |
| `menu:sync [-m <module>] [--dry-run]` | 同步菜单到数据库；`--dry-run` 只打印差异 |

`-m/--module` 可只处理一个模块（`system` 表示内置系统菜单）。`--dry-run` 是无值开关，按参数是否出现判断。

输出每行：`动作 配置键 menu_id=ID`；结束打印 `新增=N 已存在=N`。

## 计划任务

| 命令 | 说明 |
| --- | --- |
| `schedule:list` | 只读列出任务：`编码 \| 名称 \| cron \| 模式 \| 状态 \| synced` |
| `schedule:run --task=<code>` | 立即执行一次指定任务（前台，不启动定时器） |
| `schedule:sync` | 把代码中已知的任务定义同步到任务表 |

`schedule:run` 必须显式传 `--task`，缺少参数会直接报错（不会退化成打印清单）。

任务状态 `pending-sync` 表示代码里有该任务但任务表还没有记录，需要先 `schedule:sync`。

## 账号

| 命令 | 说明 |
| --- | --- |
| `seed:system` | 补充内置角色与超级管理员基础权限，不给其他角色追加授权 |
| `admin:create --username=<name>` | 创建超级管理员，不覆盖已有账号（含软删除同名账号） |
| `admin:reset-password --username=<name>` | 重置已有后台用户密码 |

密码输入方式：

1. 环境变量 `GFCRAFT_ADMIN_PASSWORD`（非交互场景；兼容旧变量 `GOADMIN_ADMIN_PASSWORD`，新变量优先）；
2. 交互终端下两次隐藏输入。

非终端且未设置环境变量时报错，避免把密码写进命令行历史。

## 其他

| 命令 | 说明 |
| --- | --- |
| `version` | 分别打印应用、GFCraft、GoFrame 和 Go 版本。应用版本优先使用配置，其次使用构建信息 |
| `--help` / `-h` | 打印帮助；此时不加载配置 |

## 典型流水线

```bash
# 发布机（可重复执行，命令本身幂等）
app migrate:status
app migrate:up
app seed:system
app menu:sync
app schedule:sync
app --mode=all        # 也可 --mode=http 与 --mode=schedule 分进程部署
```
