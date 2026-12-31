# 配置型页面（AdminX）

AdminX 让后台的表格页和表单页完全由 Go 代码声明：后端输出页面 Schema，前端 `AdminResource` / `AdminFormResource` 组件按 Schema 渲染，业务项目不写前端页面。

## 字段命名规范

AdminX 的业务字段名统一使用 `snake_case`，从 DAO 列常量、Builder、Schema、Grid/Filter/Form/Detail、Action、Hook、Resolver 到前端 model 和请求参数均使用声明原名；不再自动转换或兼容 camelCase。配置中的非法字段名（含条件、位置、布局及复合字段映射）会报错；请求中的非法业务字段名在进入 Hook 或 Action 处理器前被拒绝。Go 结构体属性与框架固定协议属性（如 `pageSize`、`visibleWhen`）保持原有规范。显式 SQL 列映射（如 `grid.Column("member_name").From("users.nickname")`）只在数据库边界生效，不会产生额外的请求字段名。`Submitted` / `Saving` 使用 `FormData`（业务字段名）；`Saved` / `Committed` 使用 `ModelData`（实际写入的数据库列名）。嵌套对象使用同样规则，如 `member_profile.mobile_number`；自定义 KeyValue 数据内部的用户键不转换。旧页面请同步修改业务字段名、模板、条件、Hook 和前端配置。

## 两类页面

| 类型 | 接口 | 前端组件 | 默认行为 |
| --- | --- | --- | --- |
| 列表页 | `adminx.Page` | `AdminResource.vue` | 内置增删改查、列表、筛选、排序、导出、详情、上传 |
| 独立表单页 | `adminx.AdminFormPage` | `AdminFormResource.vue` | 只负责加载与提交，无表结构依赖 |

列表页按 `Key` 或显式路由挂载到 `rest.Group("/adminx")` 或业务模块的 `/admin/<module>` 下。独立表单页挂载到业务模块路由，前端使用 `/adminx-form/<module>/<resource>`。

## 最小示例

```go
package page

import (
	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao" // 你自己的 DAO
)

type ExamplePage struct{ adminx.BasePage }

func NewExamplePage() *ExamplePage {
	return &ExamplePage{
		BasePage: adminx.NewBasePage("example:demo").
			WithTitle("示例数据").
			WithDao(dao.Example),
	}
}

func (p *ExamplePage) Grid() *adminx.Grid {
	cols := dao.Example.Columns()
	grid := adminx.NewGrid()
	grid.Column(cols.Id, "ID").Sortable().Width(80)
	grid.Column(cols.Name, "名称").MinWidth(160)
	grid.Column(cols.Status, "状态").Tag(adminx.OptionItems(1, "启用", 0, "停用")).Width(90)
	grid.Column(cols.CreatedAt, "创建时间").Width(180).Sortable().Hide()
	grid.DefaultSort(cols.Id, "desc").Paginate(20)
	return grid
}

func (p *ExamplePage) Filter() *adminx.Filter {
	cols := dao.Example.Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.Name, "名称").Like()
	filter.Select(cols.Status, "状态").Options(adminx.OptionItems(1, "启用", 0, "停用"))
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *ExamplePage) Form() *adminx.Form {
	cols := dao.Example.Columns()
	form := adminx.NewForm()
	form.Text(cols.Name, "名称").Required().Regex("^.{1,50}$", "名称最多 50 个字符")
	form.Switch(cols.Status, "状态").Default(1)
	return form
}

func (p *ExamplePage) Detail() *adminx.Detail {
	return adminx.NewDetailFromGridAndForm(p.Grid(), p.Form())
}
```

挂载（业务模块的 `Admin` 注册函数里）：

```go
adminx.MountRoutes(group, adminx.Route("/demo", page.NewExamplePage()))
// 等价于 MountPages(group, page.NewExamplePage()) —— 按 Key 的资源名（demo）挂载
```

菜单里配置 `type: adminx` + `path: /adminx/demo`（业务模块则为 `/admin/<module>/demo` 对应的前端路径）。

## Page 接口

```go
type Page interface {
	Key() string
	Title() string
	Permission() string
	Table() string
	Grid() *Grid
	Filter() *Filter
	Form() *Form
	Detail() *Detail
}
```

`BasePage` 已实现 `Key/Title/Permission/Table/Dao/DatabaseGroup/Detail/Actions`：

| 方法 | 说明 |
| --- | --- |
| `adminx.NewBasePage(key)` | 创建页面；`Permission` 默认等于 `key`（如 `sys:role`），路由按这个权限码做 RBAC |
| `.WithTitle(...)` | 页面标题 |
| `.WithPermission(...)` | 覆盖路由权限码 |
| `.WithTable(...)` | 显式指定表名；默认取 DAO 的 `Table()` |
| `.WithDao(dao)` | 默认 CRUD 使用的 DAO（GoFrame `gdb` DAO 生成物） |
| `.WithDatabaseGroup(group)` | 表在非默认数据库组时使用 |

可选接口——按需再实现，未实现即用默认行为：

| 接口 | 作用 |
| --- | --- |
| `DaoPage` | `Dao() any`：显式提供默认 CRUD 的 DAO |
| `DatabasePage` | `DatabaseGroup() string`：表所在数据库组 |
| `ActionsPage` | `Actions() *Actions`：按钮开关与自定义操作 |
| `QueryPage` | `Query() *Query`：覆盖默认查询（关联表、外部数据源） |
| `ScopePage` | `Scope(ctx, ModelScope, *gdb.Model)`：表级数据权限，对默认 CRUD、查询、关联模型、选项生效 |
| `RelationsPage` | `Relations() *Relations`：批量加载 belongs-to 展示字段 |
| `HooksPage` | `Hooks() *Hooks`：CRUD 生命周期钩子 |
| `ExportPage` | `Export() *Export`：导出列、文件名或完全自定义 |

## Grid（列表）

```go
grid := adminx.NewGrid()                       // 默认 pageSize=20，可选 [10,20,50,100]
grid.Column("name", "名称")                     // 列
	.Sortable().Width(160)                     // 排序 / 宽度
	.Copyable()                                // 一键复制
grid.Column("status", "状态")
	.Tag(adminx.OptionItems(1, "启用", 0, "停用"))  // 标签渲染
grid.Column("cover", "封面").Image(80, 80)
grid.Column("remark", "备注").EditableText()    // 行内编辑
grid.DefaultSort("id", "desc")
grid.Search("name", "code")                    // 快捷搜索字段
grid.Paginate(50).PerPages(20, 50, 100)
grid.OperationFixed(false)                     // 操作栏默认冻结在右侧
```

列装饰器：

| 类别 | 方法 |
| --- | --- |
| 布局 | `Width`、`MinWidth`、`AutoWidth`、`Fixed("left"/"right")`、`Hide` |
| 交互 | `Sortable`、`Copyable`、`Link(href?)`、`QRCode(size?)`、`Downloadable` |
| 渲染 | `Tag(options)`、`Label(type?)`、`Bool(values?)`、`Using(options, defaultText?)`、`Dot(types?)`、`Image(baseURL?, w, h)`、`Images(...)` |
| 行内编辑 | `Editable(type?)`、`EditableText/Number/Money/Select/Date/Switch/...`，需 `Grid().Resolver` 或页面实现 `Scope` 之外无额外要求 |
| 数据 | `From(column)`（取其他字段值）、`Resolve(fn)`、`Display(fn)`（HTML）、`DisplayValue(fn)`、`ExportableColumn(bool)`、`Limit(n)` |
| 权限 | `ViewAccess(adminx.Permission("..."))`、`EditAccess(...)`（行内编辑额外权限） |

快捷搜索、分页、排序参数由前端以 `page`、`pageSize`、`sortBy`、`sortDir`、`columns` 传递；筛选字段按自身 `name` 同名给参数，范围字段使用 `<name>_start` / `<name>_end`。

`DeferredPagination()` 为大表启用两阶段分页（先按 ID 排序再取详情），复杂查询会自动回退。

表头/表尾自定义：

```go
grid.HeaderUsing(func(ctx context.Context, query *gdb.Model) (string, error) { ... })
grid.FooterHtml("<b>合计</b>")
```

## Filter（筛选）

```go
filter := adminx.NewFilter()
filter.Expand()                 // 默认展开
filter.Columns(3)               // 每行 1–4 列
filter.Text("name", "名称").Like()
filter.Number("amount", "金额").Gte()
filter.Select("status", "状态").Options(opts).Clearable()
filter.DateRange("created_at", "创建时间")
filter.Custom("keyword", "关键词").Apply(func(ctx context.Context, m *gdb.Model, v any) (*gdb.Model, error) {
	return m.WhereLike("name", "%"+gconv.String(v)+"%"), nil
})
filter.Scope("mine", "只看我的", func(ctx context.Context, m *gdb.Model) (*gdb.Model, error) { ... })
```

运算符常量：`eq`、`ne`、`like`、`starts_with`、`ends_with`、`gt`、`gte`、`lt`、`lte`、`between`、`in`、`not_in`、`custom`。

可用控件：`Text`、`Number`、`Select`、`Switch`、`Radio`、`Checkbox`、`Cascader`、`Date`、`DateRange`、`Datetime`、`DatetimeRange`、`Time`、`TimeRange`、`Custom`。

`Apply(fn)` 必须返回修改后的 model（兼容 GoFrame 的不可变 `Safe` model）。选项可用 `Options(...)` 或 `Source(table, valueField, labelField)` 从表读取；`SetDependency` 做级联、`SetRemote` 做远程搜索。

## Form（表单）

```go
form := adminx.NewForm()
form.Text("name", "名称").Required().Regex("^.{2,50}$", "名称限 2 到 50 个字符")
form.Email("email", "邮箱").Required()
form.Textarea("remark", "备注").Rows(3)
form.Number("sort", "排序").Default(0)
form.Select("status", "状态").Options(opts).Default(1)
form.Date("expire_at", "到期日").Format("Y-m-d")
form.Image("logo", "Logo").Removable().Cropper(true, 16.0/9.0)
form.Switch("enabled", "启用").ActiveValue(1).InactiveValue(0)
form.KeyValue("attrs", "扩展属性")
form.Confirm("确认保存？")
form.Tip("请核对号码归属后再提交").Title("提醒：").Type(adminx.TipType.Warning)
```

控件一览：`Text`、`Password`、`Email`、`Textarea`、`Number`、`Select`、`Cascader`、`Transfer`、`Area`（省市区三字段）、`Tag`、`Radio`、`Checkbox`、`Switch`、`Date`、`Datetime`、`DateRange`、`DateTimeRange`、`Time`、`TimeRange`、`Month`、`Image`、`Images`、`File`、`Files`、`Divider`、`Hidden`、`Display`、`KeyValue`、`Embeds`、`List`、`Table`、`HasMany`、`HasOne`。

通用链式方法：

| 分类 | 方法 |
| --- | --- |
| 校验 | `Required()`、`Regex(pattern, msg)`、`AddRule(name, value, msg)`、`Min`/`Max`、`UniqueName()`、`UniqueValue(msg?)`、`OptimisticLock(msg?)` |
| 展示 | `Default(v)`、`Placeholder(text)`、`Help(text)`、`With(fn)`（`Display` 字段） |
| 状态 | `Readonly()`、`Disabled()`、`VisibleWhen(field, op, value)`、`DisabledWhen(...)` |
| 选项 | `Options(...)`、`OptionItems(...)`、`DependsOptions`、`Source(table, k, v)`、`SetDependency(parent, fk?)`、`SetRemote()`、`SetSearchable()`、`SetLimit(n)` |
| 上传 | `Removable()`、`Cropper(enabled?, aspectRatio?)` |

布局：

```go
form.Columns(2)                                  // 每行列数
form.Tabs()                                       // 或 form.Tabs().Group("basic", "基础", "name", "code")
form.Tab("basic", "基础", "name", "code")
form.Tab("extra", "扩展", "remark")
form.Steps()
form.Step("step1", "第一步", "name")
form.Column(12, func(f *adminx.Form) { ... })     // 24 栅格；也支持 1/2、50%、int
```

表单级行为：

| 方法 | 说明 |
| --- | --- |
| `form.Ignore("field")` | 提交时不写库 |
| `form.Confirm("...")` | 提交前二次确认 |
| `form.Validator(fn)` | 自定义校验：`func(ctx, FormData) error` |
| `form.Tools().DisableList()` / `DisableView()` / `DisabledeleteRecord()` | 隐藏表单内的列表/详情/删除入口 |
| `form.Footer().DisableReset()` / `DisableSubmit()` | 隐藏按钮 |
| `form.External(path)` / `form.Iframe(path)` | 用外部页面替换表单 |

表单顶部提示支持按字段条件切换，并可使用 `{{field}}` 读取当前表单值：

```go
form.Tip("会员 {{member_pin}} 的号码将替换为新号码。").
	Title("操作后：").
	Type(adminx.TipType.Info).
	VisibleWhen("operation", "=", "replace")

form.Tip("转出后当前会员可能自动注销。").
	Title("注意：").
	Type(adminx.TipType.Warning).
	VisibleWhen("operation", "=", "transfer_out")
```

默认提示位于表单顶部；`.Before("field")`、`.After("field")` 可将提示插入指定字段前后，跟随字段所在列、标签页或步骤；目标字段不可见时提示也不显示。占位符仅使用声明的 snake_case 字段名及嵌套路径（如 `{{profile.mobile}}`、`{{rows.0.name}}`），数组以顿号连接。多个 `VisibleWhen` 条件为 AND；`in` / `notIn` 用于单值集合匹配，`has` 用于多选包含判断。缺失字段或未知运算符不匹配。手动关闭仅对当前表单会话有效。

`.Type(...)` 可使用 `adminx.TipType.Info`、`Success`、`Warning`、`Error`；`.Closable()` 和 `.ShowIcon()` 可按需开启。

### 复合字段

```go
form.Embeds("settings", "页面设置").Fields(func(f *adminx.EmbeddedFields) {
	f.Text("title", "标题")
	f.Switch("enabled", "启用").Default(1)
})

form.Table("items", "导航条目").
	Columns(func(c *adminx.TableColumns) {
		c.Text("name", "名称")
		c.Number("sort", "排序").Default(0)
	}).Max(20)

form.List("tags", "标签").Min(1).Max(10)
form.HasMany("children", "子项").Fields(...)
```

## 编辑表单差量更新

普通 CRUD 编辑表单默认以加载完成后的归一化提交值作为快照，只提交变化字段；无变化时不发送请求。新增表单仍提交完整数据，独立 FormPage 和自定义 Action 保持自身提交语义。编辑请求中省略的字段表示保留当前值，显式提交空值表示清空；乐观锁字段在存在变更时携带原始令牌。

后端在同一写事务中锁定主记录，补齐未提交的字段供校验和 Submitted/Saving Hook 使用，仅将请求变更及 Hook 修改写入数据库。Saved/Committed 接收实际写入的主表字段及 ID。未提交的 HasOne/HasMany 不执行保存；提交关联集合时保留既有增删语义，未变化的子记录不执行 UPDATE。无主表及关联表变更时不会强制更新主表，仍检查声明的乐观锁。声明 `updated_at` 乐观锁时，主表或关联表实际发生变更会推进该时间令牌（同一秒内也会递增）；业务状态等其他锁字段仅作条件校验，不自动改写。保存后保留弹窗时重新读取详情和锁值。

## 行内编辑

列上声明可编辑后，前端支持直接改单元格，后端走 `PUT /<resource>/<id>/inline`：

```go
grid.Column("status", "状态").EditableSwitch()
grid.Column("price", "价格").EditableMoney()
grid.Column("name", "名称").EditableText().EditAccess(adminx.Permission("example:demo:update"))
```

行内更新按 `rbac.ActionUpdate` 权限、页面 `Scope` 与字段 `WriteAccess` 共同校验。

## Actions（操作）

`Actions` 默认开启新增、编辑、删除、批量删除、搜索、详情、导出；要关闭某项时显式传 `false`。

```go
func (p *ExamplePage) Actions() *adminx.Actions {
	actions := adminx.NewActions().BatchDelete(false).Export(false)

	actions.Page("import", "批量导入").
		Type(adminx.ActionType.Primary).
		Icon("Upload").
		Access(adminx.Permission("example:demo:import")).
		Form(importForm()).
		Handler(importAction)

	actions.Row("edit", "编辑").
		Access(adminx.Permission("example:demo:update")).
		Form(editForm()).
		Handler(editAction)

	actions.Row("audit", "审核").
		Access(adminx.Permission("example:demo:audit")).
		Confirm("确认通过该记录？").
		VisibleWhen("status", "eq", 0).
		Handler(auditAction)

	return actions
}
```

作用域：`Page(name, label)` 页面级、`Row(name, label)` 行级、`Batch(name, label)` 批量。

常用链式：`Type(adminx.ActionType.Danger)`、`Icon(...)`、`Confirm(text)`、`Form(form)`（点击后弹表单单）、`Handler(fn)`、`Access(rule)`、`VisibleWhen(field, op, value)`。

行操作的 `VisibleWhen` 依赖字段会自动加入列表行绑定和响应，即使该字段没有作为普通 Grid 列展示。使用自定义 `Query.Select` 时仍需显式选择这些字段，缺失时会返回配置错误，避免前端静默隐藏操作。

跳转类操作：

```go
actions.Row("permission", "权限").
	Iframe("/embed/user/role-permission").   // 也可 Link/Blank/Dialog
	Query("roleId", "id").                   // 用行字段 id 填充 query
	LinkSize("80vw", "min(720px, 76vh)").
	LinkSandbox("allow-forms").
	LinkReferrerPolicy("no-referrer")
```

处理函数签名与返回值：

```go
func auditAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	// req.ID / req.IDs / req.Payload / req.Filters / req.Request
	return &adminx.ActionResult{
		Message:     "审核通过",
		RefreshGrid: true,
		CloseModal:  true,
	}, nil
}
```

`ActionResult` 字段：`Message`、`RefreshGrid`、`RefreshRow`、`CloseModal`、`Redirect`、`Dialog`（`Title`、`Type`、`Summary []ActionDialogItem`、`Table *ActionDialogTable`、`RefreshOnClose`），可在操作后弹出结果摘要或明细表。

### 操作分组与常用工具栏

页面和全局操作共用搜索、分组和收藏弹窗。下面的示例分别在页面配置和应用启动时注册。

```go
stock := actions.PageGroup("库存管理")
stock.Action("uploadStock", "上传库存").Favorite().Handle(uploadStock)
stock.Action("syncStock", "同步库存").Handle(syncStock)
actions.Page("updatePrice", "更新价格").Group("商品管理").Handle(updatePrice)
actions.Page("create", "添加商品").Pinned().Handle(createProduct)

// 在应用启动时注册
tools := gfcraft.GlobalActions().Group("系统工具")
tools.Action("refreshIndex", "刷新索引").Icon("Refresh").Favorite().Handle(refreshIndex)
```

- 分组不改变路由、权限和操作名。同名组合并，按首次出现的顺序展示，未分组的操作排在末尾的「其他操作」。搜索支持操作名和组名。
- 页面最多收藏 5 项，全局最多 3 项。桌面端操作较少时直接展示。配置分组、有个人收藏设置或超出展示容量时出现弹窗入口。窄屏会减少直接展示的常用项，手机端通过弹窗访问常用项。
- `Pinned()` 固定展示，不占收藏名额。手机端将所有全局操作收进「全局操作」菜单，保留固定标识。`Favorite()` 提供可取消的默认收藏。没有默认收藏时按注册顺序选取。用户取消所有星标后保留空列表。
- 收藏按用户、页面 Key 或全局作用域保存在当前浏览器的 localStorage 中，仅展示当前可见的操作。修改分组或标题不影响收藏，修改操作唯一名称会使原收藏失效。

### 行操作

```go
actions.Row("adjustStock", "调整库存").Handle(adjustStock)
actions.Row("stockLog", "库存流水").Handle(stockLog)
```

- 按当前行的 `VisibleWhen` 条件过滤后，首行依次展示已启用的编辑、详情、删除。自定义操作按声明顺序接排，当前行放不下时换行，危险操作保留红色标识。
- 桌面端操作列最大宽度为 180px，每行最多 3 项，最多 2 行。空间不足时其余操作收入「更多」，手机端超过 1 项时仅显示「更多」。
- 菜单仅列出当前行未展示的操作，不分组、不提供搜索或收藏。行操作的 `Group()` 和 `Favorite()` 配置不影响布局。

### 全局操作

框架默认不提供任何业务全局操作。业务通过应用级 `gfcraft.GlobalActions()` 取得统一的 Action 注册器，使用与 Page Action 相同的 Builder。

```go
// internal/actions/register.go
func Register() {
	actions := gfcraft.GlobalActions()
	actions.Action("clearCache", "清空缓存").
		Icon("Delete").
		Type(adminx.ActionType.Warning).
		Access(adminx.Permission("ops:cache:clear")).
		Confirm("确认清空缓存？").
		Handler(clearCache) // 业务自行实现
}
```

在应用入口调用：

```go
func main() {
	shop.Register()
	actions.Register()
	gfcraft.Run()
}
```

- 全局操作不属于 Module，按注册顺序显示；名称必须全局唯一，启动时校验名称、作用域及重复注册。
- `GET /admin/global-action/schema` 返回当前已登录用户有权限看到的操作；未注册任何操作时返回空列表。
- `POST /admin/global-action/action/{name}` 执行操作，保留原有登录、RBAC、表单验证和操作日志。
- 推荐通过 `Access(adminx.Permission("模块:资源:操作"))` 指定业务权限，或使用已有角色规则；未显式声明时仍使用默认权限 `sys:globalAction:{name}`。业务自行配置和授权权限码。
- 所有 Action 定义在 Run 前完成，不支持运行时动态注册或修改配置对象。
- 模块停用只影响模块路由及任务，不影响应用级操作；操作依赖的业务模块可用性由业务 Handler 自行校验。
- 清空缓存、同步索引等具体行为由业务实现，框架只提供 Action 能力。前端沿用既有动态渲染、确认框、表单和结果反馈机制。

## 详情

```go
detail := adminx.NewDetail()
detail.Field("name", "名称")
detail.Field("icon", "图标").Image()
detail.Field("site", "站点").Link()
detail.Field("status", "状态").Using(opts)
detail.Divider("扩展")
detail.Iframe("https://example.com/preview")
```

`adminx.NewDetailFromGridAndForm(grid, form)` 可按列表和表单快速生成；同名字段合并，权限规则取交集（查看需满足所有来源规则）。

## 导出

导出默认复用列表筛选与排序，输出 CSV。可配置列、文件名或完全自定义：

```go
func (p *ExamplePage) Export() *adminx.Export {
	export := adminx.NewExport().Filename("示例数据")
	export.Column("name", "名称")
	export.Column("status", "状态").Using(opts)
	export.SelectedRows()           // 允许"导出选中行"
	return export
}
```

- `Stream(batchSize)`：分批读库→写临时 CSV→流式下发，适合大表；文件在响应头发出前生成完毕。
- `Using(handler)`：完全接管导出，返回 `ExportResult{Filename, ContentType, Reader, Path, Cleanup}`；`Cleanup` 在响应结束后（含失败/取消）执行。

## 钩子

```go
func (p *ExamplePage) Hooks() *adminx.Hooks {
	return adminx.NewHooks().
		Submitted(func(ctx context.Context, tx gdb.TX, data adminx.FormData) error {
			data.Set("updated_by", auth.AdminUserID(ctx))
			return nil
		}).
		Saving(func(ctx context.Context, tx gdb.TX, data adminx.FormData) (*adminx.FormResult, error) {
			return nil, nil
		}).
		Saved(func(ctx context.Context, tx gdb.TX, data adminx.ModelData) (*adminx.FormResult, error) { return nil, nil }).
		Committed(...).        // 事务提交后
		Deleting(func(ctx context.Context, tx gdb.TX, id int) error { return nil }).
		Deleted(...)
}
```

所有钩子在同一事务内执行（`Committed` 例外，在提交后）；返回错误会回滚并反馈给前端。

## 逻辑删除查询与恢复

按页面在 `Grid()` 中开启，默认关闭。主表优先使用 GoFrame 数据库配置的 `deletedAt` 字段，未配置时依次查找 `deleted_at`、`delete_at`。时间列以 `NULL` 表示未删除，整数时间戳以 `0` 表示未删除。

```go
grid := adminx.NewGrid().WithTrashed().WithRestore()
```

只需查看时省略 `WithRestore()`。查看始终要求页面查询权限，`WithTrashed(...)` 可进一步限制可查看的权限或角色。恢复始终要求能查看已删除数据，和编辑按钮是否启用无关。`WithRestore()` 默认检查修改权限，显式传入的权限码或角色会替代默认修改权限检查。同一方法的多个规则满足任一即可。

```go
grid.WithTrashed(adminx.Permission("sys:user:delete")).
    WithRestore(adminx.Roles("admin:administrator"))
```

- 有权用户在筛选区选择「未删除」「已删除」「全部」，对应保留参数 `trashMode` 的 `normal`、`deleted`、`all`。默认和重置均为未删除。`Search(false)` 会隐藏筛选区域。列表通过 `_deleted` 和 `_deletedAt` 展示状态及时间。
- 已删除记录禁用勾选、行内编辑和常规行操作。恢复需确认，`PUT /{id}/restore` 检查读取与写入范围，仅重置主表删除标记。恢复先在写库事务中锁定主表记录，再核对读取范围和删除值并执行条件更新。跨库读取无法共享写库事务。恢复不会重建关联记录，也不会执行普通编辑表单钩子。读写来源须对应同一业务记录。
- 列表、统计及内置导出共用查询范围。自定义导出由处理器按 `ExportRequest.TrashMode` 构建查询。查询沿用 DAO 的模型和查询 Hook。声明式 Join、`Using` 或 `Scope` 中的关联表保留 GoFrame 生成的软删除条件，无法识别主表条件时拒绝查询。自定义查询应基于传入的模型追加条件，原始 SQL 或子查询内的软删除条件由业务自行保证。

- 软删除查询和恢复需要明确数据库来源。自定义 DAO 除 `Ctx` 外应提供 `DB()` 或 `Group()`，也可在页面或查询上显式配置数据库组。无法确认时返回错误，普通查询不受影响。

### 彻底删除

`grid.WithTrashed().WithRestore().WithForceDelete()` 同时开启查看、恢复和彻底删除。恢复可独立省略。彻底删除默认关闭，要求有权查看已删除记录并具备页面删除权限。`WithForceDelete(adminx.Roles("admin:administrator"))` 可在此基础上进一步限制角色。

只有已逻辑删除的记录才显示「彻底删除」。确认后调用 `DELETE /{id}/force-delete`，在事务中锁定写库记录并核对读写范围及删除标记。仅物理删除单条主记录，不重复执行逻辑删除时的页面钩子。数据库外键和级联规则仍然生效。操作不可恢复。

## 数据源与权限

- **默认 CRUD**：使用页面的 DAO/表；写入字段来自 `Form()`，忽略字段见 `Ignore`。
- **自定义查询**：实现 `Query()` 返回 `adminx.NewQuery(dao).Alias("t").Select(...).LeftJoin(...).Group(...)`；可用 `Using(fn)` 自定义 GoFrame 查询模型，写入仍走页面 DAO。
- **数据范围**：实现 `Scope(ctx, modelScope, model)`，`modelScope.Operation` 为 `adminx.ModelRead`/`adminx.ModelWrite`。实现 `Scope` 或开启 `WithTrashed` 的页面，自定义行操作及批量操作执行前按写 DAO 的 `ModelWrite` 范围一次性检查目标主键并排除已删除记录。自定义 Handler 仍须在实际写入时保证数据权限与业务状态，预检查不替代事务内校验。页面操作、全局操作不受此预检查影响。
- **字段权限**：`ViewAccess(rule)` 隐藏无权字段，`EditAccess`/`SetWriteAccess(rule)` 限制写入；同一 Grid 中通过 `From` 指向同一来源字段的列须满足该来源的查看及行内编辑权限；自动生成的详情继承同源 Grid 查看规则。规则用 `adminx.Permission("code")` 或 `adminx.Roles("admin:administrator")`。
- **页面路由权限**：由 `Page.Permission()`（默认 `Key()`）决定，路由注册即带 RBAC；操作按钮还需各自的 `Access` 规则，未显式设置时默认 `权限前缀:按钮名`。

安全提醒：路由层与字段层权限必须服务端生效；前端 `hasPerm` 仅用于显示控制。

### 自定义读取模型

```go
func (p *OrderPage) Query() *adminx.Query {
    return adminx.NewQuery(dao.Order).
        Using(func(ctx context.Context, m *gdb.Model) (*gdb.Model, error) {
            return m.Where("pay_status", 1).
                Where("refund_status", 0), nil
        })
}
```

`Using` 在数据源、别名和声明式 Join 构建后、`Scope` 之前执行，默认列表、详情/编辑回显、默认导出和流式导出复用该读取模型。默认写入、关联模型和远程选项不执行此回调。没有配置回调的页面保持原行为。

回调只负责构建模型，不调用 All/One/Count，不自行设置分页或 Limit；排序和列投影优先通过 Query/Grid 的声明配置。自定义 Join 应声明主表 Alias 和 Select，保证主键及字段映射正确；OR 条件应显式分组，不得放宽数据权限。聚合、去重或 Union 等改变行粒度的复杂查询需自行验证主键、总数及分页语义，建议使用独立只读数据源或视图。

## 独立表单页

```go
type SettingsPage struct{ adminx.BasePage }

func (p *SettingsPage) Form() *adminx.Form { ... }                 // 必选
func (p *SettingsPage) LoadForm(ctx context.Context) (adminx.FormData, error)   // 可选，初始化值
func (p *SettingsPage) SubmitForm(ctx context.Context, data adminx.FormData) (*adminx.FormResult, error) // 可选
```

挂载：

```go
adminx.MountFormRoutes(root, adminx.FormRoute("/settings", page.NewSettingsPage()))
```

例如，业务模块 `example` 在 `/admin/example/settings` 挂载此表单时，前端菜单路径为 `/adminx-form/example/settings`。

## 上传

框架自动挂载 `POST <resource>/upload` 和操作级上传路由 `POST <resource>/action/<name>/upload`。

- 上传目录按服务端声明的资源 Key 隔离（`upload/resources/<key>`），客户端不能指定资源。
- 危险扩展名（`.html`、`.svg`、`.js`、`.php` 等）被拒绝。
- 需要固定权限时，用 `adminx.UploadForResource(request, resource)` / `adminx.WithUploadResource(ctx, resource)`。
- 表单提交时按对应记录和字段权限更新附件引用。`Removable()` 为移除引用增加确认提示。
- 物理清理由业务在确认记录操作权限和文件已无引用后调用 `adminx.DeleteUpload`。
- 文件公开访问由 nginx 或对象存储提供（本地驱动默认根目录 `resource/public`）。

## 前端交互摘要

以下路由是渲染契约（`/admin/adminx`、`/admin/<module>` 前缀下）：

| 路由 | 用途 |
| --- | --- |
| `GET /schema` | 页面 Schema |
| `GET /list` | 列表（分页、排序、筛选、`ids`、`columns`） |
| `GET /{id}`、`GET /{id}/edit` | 详情、编辑回显 |
| `POST /`、`PUT /{id}`、`DELETE /{id}` | 增、改、删 |
| `PUT /{id}/inline` | 行内编辑 |
| `POST /batch-delete` | 批量删除 |
| `GET /options/{field}` | 远程选项 |
| `GET /export` | 导出 |
| `POST /action/{name}` | 自定义操作 |
| `GET /value`、`POST /submit` | 仅独立表单页 |
