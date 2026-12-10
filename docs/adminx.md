# 配置型页面（AdminX）

AdminX 让后台的表格页和表单页完全由 Go 代码声明：后端输出页面 Schema，前端 `AdminResource` / `AdminFormResource` 组件按 Schema 渲染，业务项目不写前端页面。

## 两类页面

| 类型 | 接口 | 前端组件 | 默认行为 |
| --- | --- | --- | --- |
| 列表页 | `adminx.Page` | `AdminResource.vue` | 内置增删改查、列表、筛选、排序、导出、详情、上传 |
| 独立表单页 | `adminx.AdminFormPage` | `AdminFormResource.vue` | 只负责加载与提交，无表结构依赖 |

列表页按 `Key` 或显式路由挂载到 `rest.Group("/adminx")` 或业务模块的 `/admin/<module>` 下；表单页对应 `/adminx-form/` 或 `/admin/system` 前缀（由前端路由决定 Schema 请求地址）。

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
	form.Text(cols.Name, "名称").Required().MaxLength(50)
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
form.Text("name", "名称").Required().MinLength(2).MaxLength(50)
form.Email("email", "邮箱").Required()
form.Textarea("remark", "备注").Rows(3)
form.Number("sort", "排序").Default(0)
form.Select("status", "状态").Options(opts).Default(1)
form.Date("expire_at", "到期日").Format("Y-m-d")
form.Image("logo", "Logo").Removable().Cropper(true, 16.0/9.0)
form.Switch("enabled", "启用").ActiveValue(1).InactiveValue(0)
form.KeyValue("attrs", "扩展属性")
form.Confirm("确认保存？")
```

控件一览：`Text`、`Password`、`Email`、`Textarea`、`Number`、`Select`、`Cascader`、`Transfer`、`Area`（省市区三字段）、`Tag`、`Radio`、`Checkbox`、`Switch`、`Date`、`Datetime`、`DateRange`、`DateTimeRange`、`Time`、`TimeRange`、`Month`、`Image`、`Images`、`File`、`Files`、`Divider`、`Hidden`、`Display`、`KeyValue`、`Embeds`、`List`、`Table`、`HasMany`、`HasOne`。

通用链式方法：

| 分类 | 方法 |
| --- | --- |
| 校验 | `Required()`、`Regex(pattern, msg)`、`AddRule(name, value, msg)`、`Min`/`Max`、`MinLength`/`MaxLength`、`UniqueName()`、`UniqueValue(msg?)`、`OptimisticLock(msg?)` |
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

### 全局操作

框架默认不提供任何业务全局操作。业务模块通过 `Module.GlobalActions` 声明后台顶部栏操作，框架统一挂载 schema 和执行接口，不需要额外注册前端组件或 HTTP 路由。

```go
func GlobalActions() []*adminx.Action {
	return []*adminx.Action{
		adminx.GlobalAction("ops-refreshIndex", "刷新索引").
			Icon("Refresh").
			Type(adminx.ActionType.Warning).
			Access(adminx.Permission("ops:index:refresh")).
			Confirm("确认刷新业务索引？").
			Handler(refreshIndex), // 业务自行实现
	}
}

// 在业务模块中注册全局操作。
func Module() gfcraft.Module {
	return gfcraft.NewModule("ops",
		gfcraft.WithGlobalActions(GlobalActions),
	)
}

// main 中通过 gfcraft.WithModules(ops.Module()) 接入。
```

也可以用 `adminx.NewGlobalActions()` 收集多个操作，返回 `actions.Items()`。

- 所有启用模块的全局 Action 按模块声明顺序合并；名称须全局唯一，重复名称会在路由注册时被拒绝。建议用模块名前缀区分。
- `/admin/global-action/schema` 返回当前已登录用户有权限看到的操作；没有注册任何操作时返回空列表。
- `POST /admin/global-action/action/{name}` 执行操作，保留原有登录、RBAC、表单验证和操作日志。
- 推荐通过 `Access(adminx.Permission("模块:资源:操作"))` 指定业务权限，或使用已有的角色规则；未显式声明时仍使用默认权限 `sys:globalAction:{name}`。业务自行配置和授权权限码。
- 模块停用后，其全局操作不会注册。清空缓存、同步索引等业务行为由业务自己的 Handler 实现，框架不内置这些行为。
- 保留已有顶部栏显示、确认框、表单、链接和结果反馈能力。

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

## 数据源与权限

- **默认 CRUD**：使用页面的 DAO/表；写入字段来自 `Form()`，忽略字段见 `Ignore`。
- **自定义查询**：实现 `Query()` 返回 `adminx.NewQuery(dao).Alias("t").Select(...).LeftJoin(...).Group(...)`；写入仍走页面 DAO。
- **数据范围**：实现 `Scope(ctx, modelScope, model)`，`modelScope.Operation` 为 `adminx.ModelRead`/`adminx.ModelWrite`。
- **字段权限**：`ViewAccess(rule)` 隐藏无权字段，`EditAccess`/`SetWriteAccess(rule)` 限制写入；规则用 `adminx.Permission("code")` 或 `adminx.Roles("admin:administrator")`。
- **页面路由权限**：由 `Page.Permission()`（默认 `Key()`）决定，路由注册即带 RBAC；操作按钮还需各自的 `Access` 规则，未显式设置时默认 `权限前缀:按钮名`。

安全提醒：路由层与字段层权限必须服务端生效；前端 `hasPerm` 仅用于显示控制。

## 独立表单页

```go
type SiteConfigPage struct{ adminx.BasePage }

func (p *SiteConfigPage) Form() *adminx.Form { ... }                 // 必选
func (p *SiteConfigPage) LoadForm(ctx context.Context) (adminx.FormData, error)   // 可选，初始化值
func (p *SiteConfigPage) SubmitForm(ctx context.Context, data adminx.FormData) (*adminx.FormResult, error) // 可选
```

挂载：

```go
adminx.MountFormRoutes(root, adminx.FormRoute("/site-config", page.NewSiteConfigPage()))
```

前端路径用 `/adminx-form/...` 前缀（系统模块是 `/adminx-form/system/site-config`）。

## 上传

页面的上传路由由框架自动挂载：`POST <resource>/upload`、`POST <resource>/upload/delete`，操作级上传为 `POST <resource>/action/<name>/upload`。

- 上传目录按服务端声明的资源 Key 隔离（`upload/resources/<key>`），客户端不能指定资源。
- 危险扩展名（`.html`、`.svg`、`.js`、`.php` 等）被拒绝。
- 需要固定权限时，用 `adminx.UploadForResource(request, resource)` / `adminx.WithUploadResource(ctx, resource)`。
- 文件公开访问由 nginx 或对象存储提供（本地驱动默认根目录 `resource/public`）。

## 前端交互摘要

以下路由是渲染契约（`/admin/adminx`、`/admin/system`、`/admin/<module>` 前缀下）：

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
