package engine

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	schemaadmin "github.com/happyqu/gfcraft/adminx/internal/schema"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

type testPage struct {
	pageconfig.BasePage
}

type autoDetailPage struct {
	pageconfig.BasePage
}

type explicitSortPage struct {
	testPage
}

type gridSortPage struct {
	testPage
}

type createdAtSortPage struct {
	testPage
}

type joinedAliasSortPage struct {
	testPage
}

type joinedAliasDefaultSortPage struct {
	testPage
}

type noExportActionPage struct {
	testPage
}

type selectedRowsExportDisabledPage struct {
	testPage
}

type testDao struct {
	table string
}

func (d testDao) Table() string {
	return d.table
}

func newTestPage() *testPage {
	return &testPage{
		BasePage: pageconfig.NewBasePage("test:item").
			WithTitle("测试页面").
			WithTable("test_item"),
	}
}

func TestBasePageTableUsesDaoTable(t *testing.T) {
	page := pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})

	if page.Table() != "test_item" {
		t.Fatalf("page.Table() = %q, want test_item", page.Table())
	}
}

func TestBasePageTablePrefersExplicitTable(t *testing.T) {
	page := pageconfig.NewBasePage("test:item").
		WithDao(testDao{table: "dao_table"}).
		WithTable("explicit_table")

	if page.Table() != "explicit_table" {
		t.Fatalf("page.Table() = %q, want explicit_table", page.Table())
	}
}

func (p *testPage) Grid() *pageconfig.Grid {
	grid := pageconfig.NewGrid()
	grid.Column("id", "ID").Sortable()
	return grid
}

func (p *testPage) Filter() *pageconfig.Filter {
	filter := pageconfig.NewFilter()
	filter.Text("id", "ID").Equal()
	return filter
}

func (p *testPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称").Required()
	return form
}

func (p *autoDetailPage) Grid() *pageconfig.Grid {
	grid := pageconfig.NewGrid()
	grid.Column("id", "ID").Sortable()
	grid.Column("status", "状态").Tag(pageconfig.OptionItems(1, "启用"))
	return grid
}

func (p *autoDetailPage) Filter() *pageconfig.Filter {
	return pageconfig.NewFilter()
}

func (p *autoDetailPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称").Required()
	form.Select("status", "状态").Options(pageconfig.OptionItems(1, "启用"))
	return form
}

func (p *testPage) Detail() *pageconfig.Detail {
	detail := pageconfig.NewDetail()
	detail.Field("name", "名称")
	return detail
}

func (p *noExportActionPage) Actions() *pageconfig.Actions {
	return pageconfig.NewActions().Export(false)
}

func (p *selectedRowsExportDisabledPage) Export() *pageconfig.Export {
	return pageconfig.NewExport().SelectedRows(false)
}

func (p *explicitSortPage) Query() *pageconfig.Query {
	return pageconfig.NewQuery(p.Dao()).DefaultSort("created_at", "desc")
}

func (p *explicitSortPage) Grid() *pageconfig.Grid {
	return p.testPage.Grid().DefaultSort("id", "asc")
}

func (p *gridSortPage) Grid() *pageconfig.Grid {
	return p.testPage.Grid().DefaultSort("name", "asc")
}

func (p *createdAtSortPage) Grid() *pageconfig.Grid {
	grid := pageconfig.NewGrid()
	grid.Column("id", "ID").Sortable()
	grid.Column("created_at", "创建时间").Hide()
	grid.DefaultSort("created_at", "desc")
	return grid
}

func (p *joinedAliasSortPage) Query() *pageconfig.Query {
	return pageconfig.NewQuery(p.Dao()).
		Alias("item").
		Select("item.*", "category.name AS category_name").
		LeftJoin("test_category category", "category.id = item.category_id")
}

func (p *joinedAliasDefaultSortPage) Query() *pageconfig.Query {
	return pageconfig.NewQuery(p.Dao()).
		Alias("item").
		Select("item.*", "category.name AS category_name").
		LeftJoin("test_category category", "category.id = item.category_id").
		DefaultSort("created_at", "desc")
}

func TestGetSchema(t *testing.T) {
	schema := schemaadmin.BuildRequestSchema(context.Background(), newTestPage())
	if schema.Key != "test:item" {
		t.Fatalf("schema.Key = %q", schema.Key)
	}
	if len(schema.Grid.Columns) != 1 {
		t.Fatalf("grid columns length = %d", len(schema.Grid.Columns))
	}
}

func TestBuildSchemaUsesBasePageCrudActionsByDefault(t *testing.T) {
	schema := schemaadmin.BuildSchema(newTestPage())

	if !schema.Actions.Create || !schema.Actions.Edit || !schema.Actions.Delete || !schema.Actions.BatchDelete || !schema.Actions.Export || !schema.Actions.Search || !schema.Actions.Detail {
		t.Fatalf("actions = %#v, want default CRUD actions with batch delete", schema.Actions)
	}
	if !schema.Export.Enabled {
		t.Fatalf("schema.Export.Enabled = false, want true when default export action is enabled")
	}
	if !schema.Export.SelectedRows {
		t.Fatal("schema.Export.SelectedRows = false, want true when export action is enabled")
	}
}

func TestBuildSchemaCanDisableDefaultExport(t *testing.T) {
	page := &noExportActionPage{testPage: *newTestPage()}
	schema := schemaadmin.BuildSchema(page)

	if schema.Actions.Export {
		t.Fatalf("schema.Actions.Export = true, want false")
	}
	if schema.Export.Enabled {
		t.Fatalf("schema.Export.Enabled = true, want false when export action is disabled")
	}
	if schema.Export.SelectedRows {
		t.Fatalf("schema.Export.SelectedRows = true, want false when export action is disabled")
	}
}

func TestBuildSchemaCanDisableSelectedRowsExport(t *testing.T) {
	page := &selectedRowsExportDisabledPage{testPage: *newTestPage()}
	schema := schemaadmin.BuildSchema(page)

	if !schema.Export.Enabled {
		t.Fatalf("schema.Export.Enabled = false, want true")
	}
	if schema.Export.SelectedRows {
		t.Fatalf("schema.Export.SelectedRows = true, want false")
	}
}

func TestNewActionsDefaultsEnabledAndCanDisable(t *testing.T) {
	actions := pageconfig.NewActions().
		Create(false).
		BatchDelete(false).
		Export(false)
	schema := schemaadmin.BuildActionsSchema(actions)

	if schema.Create || !schema.Edit || !schema.Delete || schema.BatchDelete || schema.Export || !schema.Search || !schema.Detail {
		t.Fatalf("actions = %#v, want disabled create/batchDelete/export only", schema)
	}
}

func TestDefaultSortFallsBackToDaoID(t *testing.T) {
	page := &testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})}

	field, direction := pageconfig.DefaultSort(page)
	if field != "id" || direction != "desc" {
		t.Fatalf("pageconfig.DefaultSort() = %q/%q, want id/desc", field, direction)
	}

	schema := schemaadmin.BuildGridSchema(nil, page, page.Grid())
	if schema.DefaultSortBy != "id" || schema.DefaultSortDir != "desc" {
		t.Fatalf("schema default sort = %q/%q, want id/desc", schema.DefaultSortBy, schema.DefaultSortDir)
	}
}

func TestDefaultSortPrefersGridBeforeDaoFallback(t *testing.T) {
	page := &gridSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})},
	}

	field, direction := pageconfig.DefaultSort(page)
	if field != "name" || direction != "asc" {
		t.Fatalf("pageconfig.DefaultSort() = %q/%q, want name/asc", field, direction)
	}

	schema := schemaadmin.BuildGridSchema(nil, page, page.Grid())
	if schema.DefaultSortBy != "name" || schema.DefaultSortDir != "asc" {
		t.Fatalf("schema default sort = %q/%q, want name/asc", schema.DefaultSortBy, schema.DefaultSortDir)
	}
}

func TestDefaultSortUsesGridWithoutDao(t *testing.T) {
	page := &gridSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item")},
	}

	field, direction := pageconfig.DefaultSort(page)
	if field != "name" || direction != "asc" {
		t.Fatalf("pageconfig.DefaultSort() = %q/%q, want name/asc", field, direction)
	}
}

func TestDefaultSortPrefersExplicitQuery(t *testing.T) {
	page := &explicitSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})},
	}

	field, direction := pageconfig.DefaultSort(page)
	if field != "created_at" || direction != "desc" {
		t.Fatalf("pageconfig.DefaultSort() = %q/%q, want created_at/desc", field, direction)
	}
	schema := schemaadmin.BuildGridSchema(nil, page, page.Grid())
	if schema.DefaultSortBy != "created_at" || schema.DefaultSortDir != direction {
		t.Fatalf("schema disagrees with effective query sort: %#v", schema)
	}
}

func TestSortableColumnAllowsClientDefaultSortField(t *testing.T) {
	page := &createdAtSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})},
	}

	column, ok := pageconfig.SortableColumn(page, "created_at")
	if !ok || column != "created_at" {
		t.Fatalf("pageconfig.SortableColumn() = %q/%v, want created_at/true", column, ok)
	}
}

func TestSortableColumnUsesQueryAliasForJoinedPages(t *testing.T) {
	page := &joinedAliasSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})},
	}

	column, ok := pageconfig.SortableColumn(page, "id")
	if !ok || column != "item.id" {
		t.Fatalf("pageconfig.SortableColumn() = %q/%v, want item.id/true", column, ok)
	}
}

func TestQueryAliasQualifiesMainTableReadColumns(t *testing.T) {
	page := &joinedAliasSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})},
	}

	if column := pageconfig.QueryMainColumnName(page, "status"); column != "item.status" {
		t.Fatalf("pageconfig.QueryMainColumnName(status) = %q, want item.status", column)
	}
	if column := pageconfig.QueryMainColumnName(page, "category.name"); column != "category.name" {
		t.Fatalf("pageconfig.QueryMainColumnName(category.name) = %q, want category.name", column)
	}
	field := pageconfig.NewField("category_name", "分类")
	field.Column = "category.name"
	if column := pageconfig.QueryMainColumn(page, field); column != "category.name" {
		t.Fatalf("pageconfig.QueryMainColumn(join field) = %q, want category.name", column)
	}
}

func TestQueryDefaultSortUsesAliasForClientSortField(t *testing.T) {
	page := &joinedAliasDefaultSortPage{
		testPage: testPage{BasePage: pageconfig.NewBasePage("test:item").WithDao(testDao{table: "test_item"})},
	}

	column, ok := pageconfig.SortableColumn(page, "created_at")
	if !ok || column != "item.created_at" {
		t.Fatalf("pageconfig.SortableColumn(default sort) = %q/%v, want item.created_at/true", column, ok)
	}
}

func TestBuildSchemaIncludesHiddenGridColumn(t *testing.T) {
	page := newTestPage()
	grid := page.Grid()
	grid.Column("secret", "隐藏字段").Hide()

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if len(schema.Columns) != 2 {
		t.Fatalf("grid columns length = %d", len(schema.Columns))
	}
	if !schema.Columns[1].Hidden {
		t.Fatal("hidden column should be marked hidden")
	}
}

func TestBuildSchemaIncludesGridColumnLimit(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("title", "标题").Limit(30)

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Props["limit"] != 30 {
		t.Fatalf("limit prop = %#v, want 30", schema.Columns[0].Props["limit"])
	}
}

func TestBuildSchemaIncludesDownloadableGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("file_path", "文件").Downloadable()

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Type != pageconfig.GridColumnFile {
		t.Fatalf("column type = %q, want %q", schema.Columns[0].Type, pageconfig.GridColumnFile)
	}
	if schema.Columns[0].Props["downloadable"] != true {
		t.Fatalf("downloadable prop = %#v, want true", schema.Columns[0].Props["downloadable"])
	}
}

func TestBuildSchemaIncludesCopyableGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("title", "标题").Copyable()

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Props["copyable"] != true {
		t.Fatalf("copyable prop = %#v, want true", schema.Columns[0].Props["copyable"])
	}
}

func TestBuildSchemaIncludesImageGridColumnProps(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("picture", "图片").Image("http://xxx.com", 100, 100)
	grid.Column("pictures", "多图").Images("http://img.example.com", uint(80), int64(60))

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Type != pageconfig.GridColumnImage {
		t.Fatalf("picture type = %q, want %q", schema.Columns[0].Type, pageconfig.GridColumnImage)
	}
	if schema.Columns[0].Props["baseURL"] != "http://xxx.com" || schema.Columns[0].Props["width"] != 100 || schema.Columns[0].Props["height"] != 100 {
		t.Fatalf("picture props = %#v, want baseURL/width/height", schema.Columns[0].Props)
	}
	if schema.Columns[1].Type != pageconfig.GridColumnImages {
		t.Fatalf("pictures type = %q, want %q", schema.Columns[1].Type, pageconfig.GridColumnImages)
	}
	if schema.Columns[1].Props["baseURL"] != "http://img.example.com" || schema.Columns[1].Props["width"] != 80 || schema.Columns[1].Props["height"] != 60 {
		t.Fatalf("pictures props = %#v, want baseURL/width/height", schema.Columns[1].Props)
	}
}

func TestBuildSchemaIncludesLinkGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("homepage", "主页").Link()
	grid.Column("title", "标题").Link("https://example.com")

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Type != pageconfig.GridColumnLink {
		t.Fatalf("homepage type = %q, want %q", schema.Columns[0].Type, pageconfig.GridColumnLink)
	}
	if _, ok := schema.Columns[0].Props["href"]; ok {
		t.Fatalf("homepage href prop = %#v, want omitted", schema.Columns[0].Props["href"])
	}
	if schema.Columns[1].Type != pageconfig.GridColumnLink || schema.Columns[1].Props["href"] != "https://example.com" {
		t.Fatalf("title column = %#v, want link with href", schema.Columns[1])
	}
}

func TestBuildSchemaIncludesQRCodeGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("link", "二维码").QRCode(56, 220)

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	column := schema.Columns[0]
	if column.Type != pageconfig.GridColumnQRCode {
		t.Fatalf("column type = %q, want %q", column.Type, pageconfig.GridColumnQRCode)
	}
	if column.Props["size"] != 56 || column.Props["previewSize"] != 220 {
		t.Fatalf("qrcode props = %#v, want size/previewSize", column.Props)
	}
}

func TestBuildSchemaIncludesLabelGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("name", "名称").Label()
	grid.Column("keywords", "关键词").Label(pageconfig.TypeDanger)
	grid.Column("status", "状态").Label(map[int]string{
		1: pageconfig.TypeDefault,
		2: pageconfig.TypeWarning,
		3: pageconfig.TypeSuccess,
		4: pageconfig.TypeInfo,
	})

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Type != pageconfig.GridColumnLabel || schema.Columns[0].Props["type"] != pageconfig.TypeSuccess {
		t.Fatalf("name column = %#v, want success label", schema.Columns[0])
	}
	if schema.Columns[1].Type != pageconfig.GridColumnLabel || schema.Columns[1].Props["type"] != pageconfig.TypeDanger {
		t.Fatalf("keywords column = %#v, want danger label", schema.Columns[1])
	}
	types, ok := schema.Columns[2].Props["types"].(map[string]string)
	if !ok {
		t.Fatalf("status types = %#v, want map[string]string", schema.Columns[2].Props["types"])
	}
	if types["1"] != "default" || types["2"] != "warning" || types["3"] != "success" || types["4"] != "info" {
		t.Fatalf("status label types = %#v", types)
	}
}

func TestBuildSchemaIncludesBoolGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("approved", "审核").Bool()
	grid.Column("published", "发布").Bool(map[string]bool{"Y": true, "N": false})

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Columns[0].Type != pageconfig.GridColumnBool {
		t.Fatalf("approved type = %q, want %q", schema.Columns[0].Type, pageconfig.GridColumnBool)
	}
	if schema.Columns[1].Type != pageconfig.GridColumnBool {
		t.Fatalf("published type = %q, want %q", schema.Columns[1].Type, pageconfig.GridColumnBool)
	}
	values, ok := schema.Columns[1].Props["boolValues"].(map[string]bool)
	if !ok {
		t.Fatalf("boolValues = %#v, want map[string]bool", schema.Columns[1].Props["boolValues"])
	}
	if values["Y"] != true || values["N"] != false {
		t.Fatalf("boolValues = %#v", values)
	}
}

func TestBuildSchemaIncludesUsingDefaultAndDotGridColumn(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("status", "状态").
		Using(map[int]string{
			1: "审核通过",
			2: "草稿",
			3: "发布",
			4: "其它",
		}, "未知").
		Dot(map[int]string{
			1: pageconfig.TypeDanger,
			2: pageconfig.TypeInfo,
			3: pageconfig.TypePrimary,
			4: pageconfig.TypeSuccess,
		}, pageconfig.TypeWarning)

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	column := schema.Columns[0]
	if len(column.Options) != 4 {
		t.Fatalf("options length = %d, want 4", len(column.Options))
	}
	if column.Props["optionDefault"] != "未知" {
		t.Fatalf("optionDefault = %#v, want 未知", column.Props["optionDefault"])
	}
	if column.Props["dot"] != true || column.Props["dotDefault"] != pageconfig.TypeWarning {
		t.Fatalf("dot props = %#v, want dot true default warning", column.Props)
	}
	types, ok := column.Props["dotTypes"].(map[string]string)
	if !ok {
		t.Fatalf("dotTypes = %#v, want map[string]string", column.Props["dotTypes"])
	}
	if types["1"] != pageconfig.TypeDanger || types["2"] != pageconfig.TypeInfo || types["3"] != pageconfig.TypePrimary || types["4"] != pageconfig.TypeSuccess {
		t.Fatalf("dotTypes = %#v", types)
	}
}

func TestBuildGridSchemaUsesDefaultIDAutoWidthAndKeepsExplicitWidth(t *testing.T) {
	grid := pageconfig.NewGrid()
	grid.Column("id", "ID")
	grid.Column("ID", "大写ID")
	grid.Column("name", "名称")
	grid.Column("code", "编码").Width(90)

	schema := schemaadmin.BuildGridSchema(nil, newTestPage(), grid)
	if !schema.Columns[0].AutoWidth {
		t.Fatal("default id autoWidth = false, want true")
	}
	if !schema.Columns[1].AutoWidth {
		t.Fatal("uppercase id autoWidth = false, want true")
	}
	if schema.Columns[2].Width != 0 {
		t.Fatalf("default name width = %d, want 0", schema.Columns[2].Width)
	}
	if schema.Columns[3].Width != 90 {
		t.Fatalf("explicit width = %d, want 90", schema.Columns[3].Width)
	}
}

func TestBuildSchemaIncludesEditableGridColumnType(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Column("name", "名称").EditableText()
	grid.Column("title", "标题").Editable(pageconfig.GridColumnTextarea)
	grid.Column("status", "状态").EditableSelect(pageconfig.OptionItems(1, "启用"))
	grid.Column("enabled", "启用").EditableRadio(pageconfig.OptionItems(1, "是", 0, "否"))

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if !schema.Columns[0].Editable || schema.Columns[0].Type != pageconfig.GridColumnText {
		t.Fatalf("name column editable/type = %v/%q, want true/%q", schema.Columns[0].Editable, schema.Columns[0].Type, pageconfig.GridColumnText)
	}
	if !schema.Columns[1].Editable || schema.Columns[1].Type != pageconfig.GridColumnTextarea {
		t.Fatalf("title column editable/type = %v/%q, want true/%q", schema.Columns[1].Editable, schema.Columns[1].Type, pageconfig.GridColumnTextarea)
	}
	if !schema.Columns[2].Editable || schema.Columns[2].Type != pageconfig.GridColumnSelect || len(schema.Columns[2].Options) != 1 {
		t.Fatalf("status column = %#v, want editable select with options", schema.Columns[2])
	}
	if !schema.Columns[3].Editable || schema.Columns[3].Type != pageconfig.GridColumnRadio || len(schema.Columns[3].Options) != 2 {
		t.Fatalf("enabled column = %#v, want editable radio with options", schema.Columns[3])
	}
}

func TestBuildSchemaIncludesStaticGridHeaderFooter(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.Header("当前筛选汇总")
	grid.FooterHtml("<strong>合计</strong>")

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Header == nil || schema.Header.Content != "当前筛选汇总" || schema.Header.Html {
		t.Fatalf("header = %#v, want plain static section", schema.Header)
	}
	if schema.Footer == nil || schema.Footer.Content != "<strong>合计</strong>" || !schema.Footer.Html {
		t.Fatalf("footer = %#v, want html static section", schema.Footer)
	}
}

func TestBuildSchemaOmitsDynamicGridHeaderFooter(t *testing.T) {
	page := newTestPage()
	grid := pageconfig.NewGrid()
	grid.HeaderUsing(func(ctx context.Context, query *gdb.Model) (string, error) {
		return "动态头部", nil
	})
	grid.FooterUsing(func(ctx context.Context, query *gdb.Model) (string, error) {
		return "动态底部", nil
	})

	schema := schemaadmin.BuildGridSchema(nil, page, grid)
	if schema.Header != nil || schema.Footer != nil {
		t.Fatalf("dynamic sections should be omitted from schema, got header=%#v footer=%#v", schema.Header, schema.Footer)
	}
}

func TestBuildSchemaUsesDefaultDetailWhenPageDoesNotConfigureOne(t *testing.T) {
	page := &autoDetailPage{BasePage: pageconfig.NewBasePage("test:auto")}

	schema := schemaadmin.BuildSchema(page)
	if len(schema.Detail.Fields) != 3 {
		t.Fatalf("detail fields length = %d, want 3", len(schema.Detail.Fields))
	}
	if schema.Detail.Fields[0].Field != "id" || schema.Detail.Fields[1].Field != "status" || schema.Detail.Fields[2].Field != "name" {
		t.Fatalf("detail fields = %#v", schema.Detail.Fields)
	}
	if schema.Detail.Fields[1].Type != "tag" {
		t.Fatalf("status detail type = %q, want tag", schema.Detail.Fields[1].Type)
	}
}

func TestDividerFieldsSerializeForFormAndDetail(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name", "名称")
	form.Divider("扩展信息").Help("仅用于前端展示分组")
	form.Text("remark", "备注")

	formSchema := schemaadmin.BuildFormSchema(form)
	if len(formSchema.Fields) != 3 {
		t.Fatalf("form fields length = %d, want 3", len(formSchema.Fields))
	}
	divider := formSchema.Fields[1]
	if divider.Type != pageconfig.FormFieldDivider || divider.Field != "Divider2" || divider.Label != "扩展信息" || divider.Help != "仅用于前端展示分组" {
		t.Fatalf("form divider = %#v", divider)
	}

	detail := pageconfig.NewDetail()
	detail.Field("name", "名称")
	detail.Divider("更多信息")
	detail.Field("remark", "备注")
	detailSchema := schemaadmin.BuildDetailSchema(detail)
	if len(detailSchema.Fields) != 3 {
		t.Fatalf("detail fields length = %d, want 3", len(detailSchema.Fields))
	}
	if detailSchema.Fields[1].Type != pageconfig.FormFieldDivider || detailSchema.Fields[1].Field != "Divider2" || detailSchema.Fields[1].Label != "更多信息" {
		t.Fatalf("detail divider = %#v", detailSchema.Fields[1])
	}
}

func TestDisplayFieldSerializesContentProps(t *testing.T) {
	form := pageconfig.NewForm()
	form.Display("notice", "提示").Html("<strong>只展示</strong>").Help("不会提交")

	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields) != 1 {
		t.Fatalf("form fields length = %d, want 1", len(schema.Fields))
	}
	field := schema.Fields[0]
	if field.Type != pageconfig.FormFieldDisplay || field.Field != "notice" || field.Label != "提示" {
		t.Fatalf("display field = %#v", field)
	}
	if field.Props["content"] != "<strong>只展示</strong>" || field.Props["html"] != true {
		t.Fatalf("display props = %#v", field.Props)
	}
}

func TestDateRangeFilterDefaultsToColumnRangeParams(t *testing.T) {
	filter := pageconfig.NewFilter()
	filter.DateRange("created_at", "创建时间")

	schema := schemaadmin.BuildFilterSchema(filter)
	rangeParams, ok := schema.Fields[0].Props["rangeParams"].(map[string]any)
	if !ok {
		t.Fatal("rangeParams should be set by default")
	}
	if rangeParams["start"] != "created_at_start" || rangeParams["end"] != "created_at_end" {
		t.Fatalf("rangeParams = %#v, want created_at_start/created_at_end", rangeParams)
	}
}

func TestDateRangeFilterKeepsCustomRangeParams(t *testing.T) {
	filter := pageconfig.NewFilter()
	filter.DateRange("started_at", "开始时间").RangeParams("from", "to")

	schema := schemaadmin.BuildFilterSchema(filter)
	rangeParams, ok := schema.Fields[0].Props["rangeParams"].(map[string]any)
	if !ok {
		t.Fatal("rangeParams should be set")
	}
	if rangeParams["start"] != "from" || rangeParams["end"] != "to" {
		t.Fatalf("rangeParams = %#v, want from/to", rangeParams)
	}
}

func TestSelectTableBuildsSource(t *testing.T) {
	form := pageconfig.NewForm()
	form.Select("activity_id", "活动名称").
		From("luckydraw_activity", "id", "name").
		DependsOn("tenant_id", "tenant_id").
		Searchable().
		Remote().
		Limit(20)

	schema := schemaadmin.BuildFormSchema(form)
	field := schema.Fields[0]
	source, ok := field.Props["source"].(map[string]any)
	if !ok {
		t.Fatal("source should be set")
	}
	if source["type"] != "table" || source["table"] != "luckydraw_activity" || source["valueField"] != "id" || source["labelField"] != "name" {
		t.Fatalf("source = %#v", source)
	}
	dependsOn, ok := field.Props["dependsOn"].(map[string]any)
	if !ok {
		t.Fatal("dependsOn should be set")
	}
	if dependsOn["field"] != "tenant_id" || dependsOn["foreignKey"] != "tenant_id" {
		t.Fatalf("dependsOn = %#v", dependsOn)
	}
	if field.Props["searchable"] != true || field.Props["remote"] != true || field.Props["limit"] != 20 {
		t.Fatalf("props = %#v", field.Props)
	}
}

func TestCheckboxCheckAllProp(t *testing.T) {
	form := pageconfig.NewForm()
	form.Checkbox("permissions", "权限").
		Options(pageconfig.OptionItems(1, "查看", 2, "编辑")).
		CheckAll()

	schema := schemaadmin.BuildFormSchema(form)
	field := schema.Fields[0]
	if field.Type != pageconfig.FormFieldCheckbox {
		t.Fatalf("field type = %s, want %s", field.Type, pageconfig.FormFieldCheckbox)
	}
	if field.Props["checkAll"] != true {
		t.Fatalf("checkAll prop = %#v, want true", field.Props["checkAll"])
	}
}

func TestSelectDependsOptionsAreSerializedByParentValue(t *testing.T) {
	form := pageconfig.NewForm()
	form.Select("gift_id", "礼品名称").
		Options(pageconfig.DependsOptions{
			1: pageconfig.Options{{Label: "礼品A", Value: 101}},
			2: pageconfig.Options{{Label: "礼品B", Value: 201}},
		}).
		DependsOn("activity_id")

	schema := schemaadmin.BuildFormSchema(form)
	field := schema.Fields[0]
	options, ok := field.Props["dependsOptions"].(map[string]pageconfig.Options)
	if !ok {
		t.Fatal("dependsOptions should be set")
	}
	if options["1"][0].Label != "礼品A" || options["2"][0].Value != 201 {
		t.Fatalf("dependsOptions = %#v", options)
	}
	dependsOn, ok := field.Props["dependsOn"].(map[string]any)
	if !ok || dependsOn["field"] != "activity_id" {
		t.Fatalf("dependsOn = %#v", dependsOn)
	}
}

func TestAreaFieldSerializesTargetFields(t *testing.T) {
	form := pageconfig.NewForm()
	form.Area("province", "city", "district", "省市区").Clearable()

	schema := schemaadmin.BuildFormSchema(form)
	field := schema.Fields[0]
	if field.Type != pageconfig.FormFieldCascader || field.Field != "province" {
		t.Fatalf("area field = %#v, want cascader province", field)
	}
	if field.Props["area"] != true || field.Props["clearable"] != true {
		t.Fatalf("area props = %#v, want area/clearable", field.Props)
	}
	targetFields, ok := field.Props["targetFields"].([]string)
	if !ok {
		t.Fatalf("targetFields = %#v, want []string", field.Props["targetFields"])
	}
	if len(targetFields) != 3 || targetFields[0] != "province" || targetFields[1] != "city" || targetFields[2] != "district" {
		t.Fatalf("targetFields = %#v", targetFields)
	}
}

func TestFormTipsSerializeConditionsAndOptions(t *testing.T) {
	form := pageconfig.NewForm()
	form.Tip("会员 {{member_pin}} 的号码将替换为 {{new_mobile}}").
		Title("操作后：").
		Type(pageconfig.TipTypeWarning).
		Closable().
		ShowIcon().
		VisibleWhen("operation_type", "=", "replace")
	form.Text("new_mobile", "新号码")
	form.Tip("仅展示默认说明")
	form.Tip("字段前提示").Before("new_mobile")
	form.Tip("字段后提示").After("new_mobile")

	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Tips) != 4 {
		t.Fatalf("tips length = %d, want 4", len(schema.Tips))
	}
	tip := schema.Tips[0]
	if tip.Type != pageconfig.TipTypeWarning || tip.Title != "操作后：" ||
		tip.Content != "会员 {{member_pin}} 的号码将替换为 {{new_mobile}}" ||
		!tip.Closable || !tip.ShowIcon {
		t.Fatalf("tip = %#v", tip)
	}
	if len(tip.VisibleWhen) != 1 || tip.VisibleWhen[0].Field != "operation_type" ||
		tip.VisibleWhen[0].Operator != "=" || tip.VisibleWhen[0].Value != "replace" {
		t.Fatalf("tip condition = %#v", tip.VisibleWhen)
	}
	if schema.Tips[1].Type != pageconfig.TipTypeInfo || schema.Tips[1].Closable || schema.Tips[1].ShowIcon {
		t.Fatalf("default tip = %#v", schema.Tips[1])
	}
	if tip.ID != "tip-0" || tip.Position != "" || tip.Field != "" {
		t.Fatalf("top tip = %#v", tip)
	}
	for index, position := range []string{"before", "after"} {
		item := schema.Tips[index+2]
		if item.Position != position || item.Field != "new_mobile" || item.ID == tip.ID {
			t.Fatalf("positioned tip = %#v", item)
		}
	}
	if len(schema.Fields) != 1 || len(pageconfig.FormDataFields(form)) != 1 {
		t.Fatal("tips must not be form data fields")
	}
}

func TestFormLayoutTabsSerializesClientFields(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name", "名称")
	form.Text("start_at", "开始时间")
	form.Text("end_at", "结束时间")
	form.Tabs().
		Columns(2).
		Tab("base", "基础信息", "name").
		Tab("time", "时间设置", "start_at", "end_at").
		Description("time", "配置表单生效时间")

	schema := schemaadmin.BuildFormSchema(form)
	if schema.Layout == nil || schema.Layout.Type != pageconfig.FormLayoutTabs || schema.Layout.Columns != 2 {
		t.Fatalf("layout = %#v, want tabs columns=2", schema.Layout)
	}
	if len(schema.Layout.Groups) != 2 {
		t.Fatalf("groups length = %d, want 2", len(schema.Layout.Groups))
	}
	if schema.Layout.Groups[1].Fields[0] != "start_at" || schema.Layout.Groups[1].Fields[1] != "end_at" {
		t.Fatalf("group fields = %#v, want client field names", schema.Layout.Groups[1].Fields)
	}
	if schema.Layout.Groups[1].Description != "配置表单生效时间" {
		t.Fatalf("description = %q", schema.Layout.Groups[1].Description)
	}
}

func TestFormLayoutColumnGroupsSerializeClientFields(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name", "名称")
	form.Text("start_at", "开始时间")
	form.Text("end_at", "结束时间")
	form.Column("1/2", "name")
	form.Column("1/2", "start_at", "end_at")

	schema := schemaadmin.BuildFormSchema(form)
	if schema.Layout == nil || len(schema.Layout.ColumnGroups) != 2 {
		t.Fatalf("column groups = %#v, want 2 groups", schema.Layout)
	}
	if schema.Layout.ColumnGroups[0].Span != 12 || schema.Layout.ColumnGroups[0].Fields[0] != "name" {
		t.Fatalf("first column = %#v, want span 12 name", schema.Layout.ColumnGroups[0])
	}
	if schema.Layout.ColumnGroups[1].Span != 12 || schema.Layout.ColumnGroups[1].Fields[0] != "start_at" || schema.Layout.ColumnGroups[1].Fields[1] != "end_at" {
		t.Fatalf("second column = %#v, want span 12 start_at/end_at", schema.Layout.ColumnGroups[1])
	}
}

func TestFormColumnCallbackCollectsNewFields(t *testing.T) {
	form := pageconfig.NewForm()
	form.Column("1/3", func(column *pageconfig.Form) {
		column.Text("name", "名称")
		column.Text("code", "编码")
	})

	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields) != 2 {
		t.Fatalf("fields length = %d, want 2", len(schema.Fields))
	}
	if len(schema.Layout.ColumnGroups) != 1 {
		t.Fatalf("column groups length = %d, want 1", len(schema.Layout.ColumnGroups))
	}
	group := schema.Layout.ColumnGroups[0]
	if group.Span != 8 || group.Fields[0] != "name" || group.Fields[1] != "code" {
		t.Fatalf("column group = %#v, want span 8 name/code", group)
	}
}

func TestActionFormLayoutAndPageScope(t *testing.T) {
	page := newTestPage()
	actions := pageconfig.NewActions()
	form := pageconfig.NewForm()
	form.Text("reason", "原因").Required()
	form.Steps().Step("reason", "填写原因", "reason")
	actions.Page("audit", "审核").Form(form)

	schemas := schemaadmin.BuildActionSchemas(nil, page.Permission(), actions.PageActions)
	if len(schemas) != 1 {
		t.Fatalf("schemas length = %d, want 1", len(schemas))
	}
	if schemas[0].Scope != pageconfig.ActionScopePage {
		t.Fatalf("scope = %q, want %q", schemas[0].Scope, pageconfig.ActionScopePage)
	}
	if schemas[0].Form == nil || schemas[0].Form.Layout == nil || schemas[0].Form.Layout.Type != pageconfig.FormLayoutSteps {
		t.Fatalf("action form layout = %#v", schemas[0].Form)
	}
}

func TestActionLinkSchemaSupportsIframeTarget(t *testing.T) {
	page := newTestPage()
	actions := pageconfig.NewActions()
	actions.Row("preview", "预览").
		Iframe("https://example.com/preview").
		Query("id", "id").
		LinkSize("80vw", "70vh").
		LinkSandbox("allow-scripts allow-same-origin").
		LinkReferrerPolicy("no-referrer")

	schemas := schemaadmin.BuildActionSchemas(nil, page.Permission(), actions.RowActions)
	if len(schemas) != 1 || schemas[0].Link == nil {
		t.Fatalf("schemas = %#v, want action link", schemas)
	}
	link := schemas[0].Link
	if link.Target != pageconfig.LinkTargetIframe || link.Query["id"] != "id" || link.Width != "80vw" || link.Height != "70vh" {
		t.Fatalf("link = %#v, want iframe link with query and size", link)
	}
	if link.Sandbox != "allow-scripts allow-same-origin" || link.ReferrerPolicy != "no-referrer" {
		t.Fatalf("link security = %#v, want sandbox/referrer policy", link)
	}
}

func TestFormAndDetailExternalViewsSerializeClientQueryFields(t *testing.T) {
	form := pageconfig.NewForm()
	form.Iframe("https://example.com/edit").
		AddQuery("itemId", "item_id").
		WithSize("90vw", "720px")

	formSchema := schemaadmin.BuildFormSchema(form)
	if formSchema.View == nil || formSchema.View.Target != pageconfig.LinkTargetIframe {
		t.Fatalf("form view = %#v, want iframe view", formSchema.View)
	}
	if formSchema.View.Query["itemId"] != "item_id" {
		t.Fatalf("form view query = %#v, want client field itemId", formSchema.View.Query)
	}

	detail := pageconfig.NewDetail()
	detail.Iframe("https://example.com/detail").AddQuery("id", "id")
	detailSchema := schemaadmin.BuildDetailSchema(detail)
	if detailSchema.View == nil || detailSchema.View.Query["id"] != "id" {
		t.Fatalf("detail view = %#v, want detail iframe view", detailSchema.View)
	}
}

func TestSwitchDefaultsToIntegerValues(t *testing.T) {
	form := pageconfig.NewForm()
	form.Switch("is_enabled", "启用")
	form.Switch("is_visible", "显示").ActiveValue("Y").InactiveValue("N")

	schema := schemaadmin.BuildFormSchema(form)
	if schema.Fields[0].Props["activeValue"] != 1 || schema.Fields[0].Props["inactiveValue"] != 0 {
		t.Fatalf("switch props = %#v, want activeValue=1 inactiveValue=0", schema.Fields[0].Props)
	}
	if schema.Fields[1].Props["activeValue"] != "Y" || schema.Fields[1].Props["inactiveValue"] != "N" {
		t.Fatalf("custom switch props = %#v", schema.Fields[1].Props)
	}
}

func TestFileFieldsSerializeUploadProps(t *testing.T) {
	form := pageconfig.NewForm()
	form.File("contract_url", "合同").Required().Accept(".pdf,.doc,.docx").MaxSize(20).ButtonText("上传合同").Tip("仅支持文档").Removable()
	form.Files("attachments", "附件").Limit(5).Accept(".pdf,.zip").MaxSize(50).Removable()

	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields) != 2 {
		t.Fatalf("fields length = %d, want 2", len(schema.Fields))
	}
	file := schema.Fields[0]
	if file.Type != pageconfig.FormFieldFile || file.Field != "contract_url" || !file.Required || !file.Removable {
		t.Fatalf("file schema = %#v", file)
	}
	if file.Props["accept"] != ".pdf,.doc,.docx" || file.Props["maxSize"] != 20 || file.Props["buttonText"] != "上传合同" || file.Props["tip"] != "仅支持文档" {
		t.Fatalf("file props = %#v", file.Props)
	}
	files := schema.Fields[1]
	if files.Type != pageconfig.FormFieldFiles || files.Field != "attachments" || !files.Removable {
		t.Fatalf("files schema = %#v", files)
	}
	if files.Props["multiple"] != true || files.Props["limit"] != 5 || files.Props["accept"] != ".pdf,.zip" || files.Props["maxSize"] != 50 {
		t.Fatalf("files props = %#v", files.Props)
	}
}

func TestTransferFieldSerializesOptionsAndProps(t *testing.T) {
	form := pageconfig.NewForm()
	form.Transfer("role_ids", "角色").
		Options(pageconfig.OptionItems(1, "管理员", 2, "运营")).
		Default([]int{1}).
		Titles("可选角色", "已选角色").
		ButtonTexts("移除", "添加").
		Filterable().
		FilterPlaceholder("搜索角色").
		TargetOrder("push").
		Required()

	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields) != 1 {
		t.Fatalf("fields length = %d, want 1", len(schema.Fields))
	}
	field := schema.Fields[0]
	if field.Type != pageconfig.FormFieldTransfer || field.Field != "role_ids" || !field.Required {
		t.Fatalf("transfer schema = %#v", field)
	}
	if len(field.Options) != 2 || field.Options[0].Label != "管理员" || field.Options[0].Value != 1 {
		t.Fatalf("transfer options = %#v", field.Options)
	}
	if field.Props["filterable"] != true || field.Props["filterPlaceholder"] != "搜索角色" || field.Props["targetOrder"] != "push" {
		t.Fatalf("transfer props = %#v", field.Props)
	}
	titles, ok := field.Props["titles"].([]string)
	if !ok || len(titles) != 2 || titles[0] != "可选角色" || titles[1] != "已选角色" {
		t.Fatalf("transfer titles = %#v", field.Props["titles"])
	}
	buttons, ok := field.Props["buttonTexts"].([]string)
	if !ok || len(buttons) != 2 || buttons[0] != "移除" || buttons[1] != "添加" {
		t.Fatalf("transfer buttonTexts = %#v", field.Props["buttonTexts"])
	}
}

func TestSearchableTableOptionsUseGlobalDefaultLimit(t *testing.T) {
	field := pageconfig.NewField("activity_id", "活动名称")
	field.SetSource("luckydraw_activity", "id", "name")
	field.SetSearchable()

	limit := optionLimit(context.Background(), field, map[string]any{})
	if limit != defaultSearchableOptionLimit {
		t.Fatalf("limit = %d, want %d", limit, defaultSearchableOptionLimit)
	}
}

func TestExplicitOptionLimitOverridesGlobalDefault(t *testing.T) {
	field := pageconfig.NewField("activity_id", "活动名称")
	field.SetSource("luckydraw_activity", "id", "name")
	field.SetSearchable()
	field.SetLimit(50)

	limit := optionLimit(context.Background(), field, map[string]any{})
	if limit != 50 {
		t.Fatalf("limit = %d, want 50", limit)
	}

	limit = optionLimit(context.Background(), field, map[string]any{"limit": 10})
	if limit != 10 {
		t.Fatalf("request limit = %d, want 10", limit)
	}
}

func TestInvalidBusinessFieldReferencesFailAtDeclaration(t *testing.T) {
	for name, configure := range map[string]func(){
		"tip anchor": func() { pageconfig.NewForm().Tip("tip").After("memberId") },
		"tip template": func() { pageconfig.NewForm().Tip("{{memberId}}") },
		"condition": func() { pageconfig.NewForm().Text("name").VisibleWhen("memberId", "=", 1) },
		"dependency": func() { pageconfig.NewForm().Select("city_id").DependsOn("provinceId") },
		"range": func() { pageconfig.NewForm().DateRange("period").DateRangeFields("startAt", "end_at") },
		"layout": func() { pageconfig.NewForm().Tab("base", "Base", "memberId") },
		"filter": func() { pageconfig.NewFilter().Number("price").Between().RangeParams("minPrice", "max_price") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid reference accepted")
				}
			}()
			configure()
		})
	}
}
