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
| `--mode=...` | `APP_MODE` | 仅对无子命令的主入口生效；`serve`/`schedule:work` 忽略它 |

## 启动类命令

| 命令 | 说明 |
| --- | --- |
| `app install` | **初始化项目**：生成配置、权限模型与迁移目录（不连数据库） |
| `app`（无子命令） | 按 `--mode` > `APP_MODE` > `app.mode`（默认 `all`）启动 |
| `app serve` | 只启动 HTTP 服务 |
| `app schedule:work` | 只启动调度执行器（前台运行） |

### 初始化项目

新项目只需 `cmd/server/main.go` 和 `go.mod`，随后执行：

```bash
app install
```

它会创建：

```
manifest/config/config.local.yaml   本地配置（0600 权限，不入库）
manifest/casbin/model.conf          权限模型（启动必需）
cmd/server/migrations/.gitkeep      业务迁移目录（供 go:embed）
```

生成的配置已完成本地化处理：

- `app.app_name` 取当前目录名，`env` 取 `--env` 指定的环境；
- `app.password.key` 写入**随机密钥**，无需再设置 `APP_PASSWORD_KEY`；
- 未启用的 OSS 凭据被清空，本地运行不需要 `ALIYUN_OSS_*` 变量；
- 数据库连接保留 `${DB_DSN}`，因为只有使用者知道自己要连哪个库。

选项：

| 选项 | 说明 |
| --- | --- |
| `--env=dev` | 生成 `config.dev.yaml`，同时写入 `app.env` |
| `--app-name=demo` | 指定应用标识，默认取目录名 |
| `--force` | 覆盖已存在的文件（默认跳过并提示） |
| `--yes` | 配合 `--force` 跳过覆盖确认，用于脚本 |

#### 重复执行

`install` 可以安全地重复运行：

- **默认**：已存在的文件全部跳过，用户修改（连接串、站点标题等）不受影响，
  只会补上缺失的文件。项目已初始化时直接返回"无需重复安装"。
- **`--force`**：会重置配置内容，因此执行前会要求输入 `y` 确认：

  ```
  将覆盖 manifest/config/config.local.yaml，其中已有的连接串与站点设置会被重置。
  密码密钥会被保留，但请确认要继续？[y/N]:
  ```

  非交互环境（无 stdin）视为拒绝，不会做任何修改。自动化场景可加 `--yes`。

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
app                                  # 6. 启动
```

`install` 与 `migrate:create` 都属于**离线命令**：不加载配置、不连接数据库，
因此在环境变量尚未配置的全新项目上也能直接使用。

`all` 模式下：

- `schedule.enabled=true`：同时启动 HTTP 与调度器。
- `schedule.enabled=false`：只启动 HTTP，并记录告警日志。`schedule:work` 不受该开关影响。

退出（SIGINT/SIGTERM）时，HTTP 与调度器并行排空，总时限为 `app.shutdownTimeout`（默认 30 秒）。

## 数据库迁移

| 命令 | 说明 |
| --- | --- |
| `migrate:create <name>` | **创建**下一个版本号的业务迁移文件（不连数据库、不读配置） |
| `migrate:status` | 只读，列出框架迁移：`名称 状态 statement=N` |
| `migrate:up` | 执行待应用的框架迁移 |
| `migrate:baseline` | 核对已有库结构并登记为基线（用于接管存量库） |
| `app:migrate:status` | 只读，列出业务迁移状态 |
| `app:migrate:up` | 执行 `Options.Migrations` 提供的业务迁移 |

### 创建迁移文件

```bash
# 在默认的 migrations/ 目录创建
app migrate:create create_order_table
# → migrations/000001_create_order_table.sql

app migrate:create add_index_to_order
# → migrations/000002_add_index_to_order.sql

# 指定目录
app migrate:create seed_data --dir=cmd/server/migrations
```

名称只允许小写字母、数字与下划线（可分段）。版本号取目录内**已有最大值加一**，
与加载时的排序语义一致，因此手工补齐中间版本号也不会造成乱序。

创建时会写入一份可直接加载的模板：

```sql
-- create_order_table
-- 迁移按分号拆分执行，不支持存储过程与 DELIMITER。
-- 该文件在启动前由 migrate:up 应用，执行后不可修改（校验值会变化）。

SELECT 1;
```

注意事项：

- `migrate:create` 属于**离线命令**，不加载配置文件、不连接数据库，因此在全新项目、
  环境变量尚未配置时也能使用。
- 目录内存在无法识别的 `.sql` 文件时直接报错，避免跳号。
- 并发调用通过目录锁串行化，不会产生重复版本号。
- 业务迁移通过 `//go:embed` 编入二进制，创建后记得同步 `main.go` 中的 embed 声明。

行为要点（完整说明见 [architecture.md](architecture.md#数据库迁移)）：

- 迁移文件命名 `^\d{6}_[a-z0-9_]+\.sql$`，按版本号排序执行；版本号重复或命名非法会整体报错。
- 每条迁移记录版本、文件名、SHA-256 校验值与状态；执行前校验历史，已修改过的文件会被拒绝。
- 迁移以 `dirty` → 执行语句 → `applied` 推进，中途失败保留 `statement_index`，重试前必须人工检查（MySQL DDL 不可回滚）。
- 框架迁移记录表 `sys_schema_migration`，业务迁移记录表 `app_schema_migration`，互不影响。
- 所有迁移都在数据库级部署锁内执行，避免多实例并发迁移；且要求框架迁移已就绪后，业务迁移才能执行。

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
| `schedule:work` | 前台运行调度执行器（等价 `--mode=schedule`） |

`schedule:run` 必须显式传 `--task`，缺少参数会直接报错（不会退化成打印清单）。

任务状态 `pending-sync` 表示代码里有该任务但任务表还没有记录，需要先 `schedule:sync`。

## 账号

| 命令 | 说明 |
| --- | --- |
| `seed:system` | 补充内置角色与超级管理员基础权限，不给其他角色追加授权 |
| `admin:create --username=<name>` | 创建超级管理员，不覆盖已有账号（含软删除同名账号） |
| `admin:reset-password --username=<name>` | 重置已有后台用户密码 |

密码输入方式：

1. 环境变量 `APP_ADMIN_PASSWORD`（非交互场景）；
2. 交互终端下两次隐藏输入。

非终端且未设置环境变量时报错，避免把密码写进命令行历史。

## 其他

| 命令 | 说明 |
| --- | --- |
| `version` | 打印版本：优先配置 `version` 键，其次构建注入，再次 `gbuild.Info()`，最后 `version=dev` |
| `--help` / `-h` | 打印帮助；此时不加载配置 |

## 典型流水线

```bash
# 发布机（可重复执行，命令本身幂等）
app migrate:status
app migrate:up
app app:migrate:up
app seed:system
app menu:sync
app schedule:sync
app --mode=all        # 或 app serve + app schedule:work 分进程部署
```
