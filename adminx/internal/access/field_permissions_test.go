package access_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/dto"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
)

func TestExplicitEmptyFieldAccessDenies(t *testing.T) {
	ctx := access.WithTestAuthorizer(context.Background(), func(code string) bool {
		return code == "test:item:update"
	}, func(roles []string) bool {
		return slices.Contains(roles, "operator")
	})
	for _, tc := range []struct {
		name   string
		access fields.FieldAccess
	}{
		{"无角色参数", pageconfig.Roles()},
		{"空角色列表", pageconfig.Roles("", " ")},
		{"空权限码", pageconfig.Permission("")},
		{"空白权限码", pageconfig.Permission(" 	 ")},
		{"显式零值", fields.FieldAccess{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grid := pageconfig.NewGrid()
			column := grid.Column("stock").ViewAccess(tc.access).EditAccess(pageconfig.Permission("test:item:update"))
			detail := pageconfig.NewDetailFromGridAndForm(grid, nil)
			if !access.HasPermissions(column.Field) || access.CanView(ctx, column.Field) || access.CanView(ctx, detail.Fields[0].Field) {
				t.Fatal("显式空规则放开了列表或自动生成的详情字段")
			}

			filter := pageconfig.NewFilter()
			filter.Number("stock").FilterAccess(tc.access)
			filter.DateRange("created_at").FilterAccess(tc.access)
			filter.Number("price").Between().RangeParams("min_price", "max_price").FilterAccess(tc.access)
			for _, values := range []map[string]any{
				{"stock": 1},
				{"created_at_start": "2026-01-01"},
				{"created_at_end": "2026-01-31"},
				{"min_price": 0},
				{"max_price": 100},
			} {
				input := &dto.ListInput{Filters: values}
				if err := query.CheckFilterPermissions(ctx, filter, input); err == nil {
					t.Fatalf("显式空规则允许了筛选 %v", values)
				}
			}

			form := pageconfig.NewForm()
			form.Number("stock").WriteAccess(tc.access)
			formSchema := schema.AuthorizeFormSchema(ctx, form, schema.BuildFormSchema(form))
			if len(formSchema.Fields) != 1 || !formSchema.Fields[0].WriteDenied {
				t.Fatalf("表单字段应仅可查看：%+v", formSchema)
			}
			if err := access.CheckFormFieldInput(ctx, form, map[string]any{"stock": 1}); err == nil {
				t.Fatal("显式空规则允许了表单写入")
			}

			form = pageconfig.NewForm()
			form.Number("stock")
			column = pageconfig.NewGrid().Column("stock").EditableNumber()
			if !access.CanEditGridField(ctx, form, column) {
				t.Fatal("未声明字段规则的行内编辑应沿用原有配置")
			}
			if access.CanEditGridField(ctx, form, column.EditAccess(tc.access)) {
				t.Fatal("显式空规则允许了行内编辑")
			}
		})
	}
}

func TestFieldWriteRulesGrantViewWithoutGrantingEdit(t *testing.T) {
	const gridEdit = "test:item:inline"
	const formWrite = "test:item:update"
	for _, tc := range []struct {
		name        string
		view        bool
		permissions []string
		gridVisible bool
		formVisible bool
		detail      bool
		inline      bool
		writable    bool
	}{
		{name: "查看规则和修改规则均未通过", view: true},
		{name: "仅有查看权限", view: true, permissions: []string{"test:item:view"}, gridVisible: true, formVisible: true, detail: true},
		{name: "仅有行内规则权限", view: true, permissions: []string{gridEdit}, gridVisible: true},
		{name: "仅有表单写入权限", view: true, permissions: []string{formWrite}, formVisible: true, writable: true},
		{name: "修改权限可查看并编辑", view: true, permissions: []string{gridEdit, formWrite}, gridVisible: true, formVisible: true, detail: true, inline: true, writable: true},
		{name: "没有查看限制时，只读用户仍能查看", gridVisible: true, formVisible: true, detail: true},
		{name: "没有查看限制时，表单写入不授予行内编辑", permissions: []string{formWrite}, gridVisible: true, formVisible: true, detail: true, writable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := access.WithTestAuthorizer(context.Background(), func(permission string) bool {
				return slices.Contains(tc.permissions, permission)
			}, func(roles []string) bool {
				return slices.ContainsFunc(roles, func(role string) bool { return strings.TrimSpace(role) != "" })
			})
			grid, form := pageconfig.NewGrid(), pageconfig.NewForm()
			column := grid.Column("stock").EditableNumber().EditAccess(pageconfig.Permission(gridEdit))
			field := form.Number("stock").WriteAccess(pageconfig.Permission(formWrite))
			if tc.view {
				column.ViewAccess(pageconfig.Permission("test:item:view"))
				field.ViewAccess(pageconfig.Permission("test:item:view"))
			}

			if got := access.CanView(ctx, column.Field); got != tc.gridVisible {
				t.Errorf("列表可见 = %t，期望 %t", got, tc.gridVisible)
			}
			if got := access.CanEditGridField(ctx, form, column); got != tc.inline {
				t.Errorf("行内编辑 = %t，期望 %t", got, tc.inline)
			}
			formSchema := schema.AuthorizeFormSchema(ctx, form, schema.BuildFormSchema(form))
			if (len(formSchema.Fields) == 1) != tc.formVisible {
				t.Errorf("表单可见 = %t，期望 %t", len(formSchema.Fields) == 1, tc.formVisible)
			} else if tc.formVisible && (formSchema.Fields[0].WriteDenied != !tc.writable || formSchema.Fields[0].Readonly != !tc.writable) {
				t.Errorf("表单只读状态错误：%+v", formSchema.Fields[0])
			}
			if err := access.CheckFormFieldInput(ctx, form, map[string]any{"stock": 1}); (err == nil) != tc.writable {
				t.Errorf("表单写入结果 = %v，期望可写 %t", err, tc.writable)
			}
			detail := pageconfig.NewDetailFromGridAndForm(grid, form)
			if got := access.CanView(ctx, detail.Fields[0].Field); got != tc.detail {
				t.Errorf("自动详情可见 = %t，期望 %t", got, tc.detail)
			}
		})
	}
}

func TestFormTipsFollowAnchorViewPermission(t *testing.T) {
	ctx := access.WithTestAuthorizer(context.Background(), func(code string) bool {
		return code == "test:item:view"
	}, func(_ []string) bool { return false })
	form := pageconfig.NewForm()
	form.Text("public_name").ViewAccess(pageconfig.Permission("test:item:view"))
	form.Text("private_name").ViewAccess(pageconfig.Permission("test:item:private"))
	form.Tip("top")
	form.Tip("private").After("private_name")
	form.Tip("public").Before("public_name")

	result := schema.AuthorizeFormSchema(ctx, form, schema.BuildFormSchema(form))
	if len(result.Fields) != 1 || len(result.Tips) != 2 {
		t.Fatalf("unexpected authorized form: %+v", result)
	}
	if result.Tips[0].ID != "tip-0" || result.Tips[1].ID != "tip-2" || result.Tips[1].Field != "public_name" {
		t.Fatalf("tip anchors or IDs changed during authorization: %+v", result.Tips)
	}
}

func TestMappedFormFieldRejectsProtectedSourceNames(t *testing.T) {
	ctx := access.WithTestAuthorizer(context.Background(), func(string) bool { return false }, func([]string) bool { return false })
	form := pageconfig.NewForm()
	form.Text("display_name").WriteAccess(pageconfig.Permission("test:write"))
	form.Fields[0].Column = "private_name"
	form.Fields[0].Alias = "private_alias"
	for _, name := range []string{"display_name", "private_name", "private_alias", "displayName"} {
		if err := access.CheckFormFieldInput(ctx, form, map[string]any{name: "value"}); err == nil {
			t.Errorf("protected or invalid key accepted: %s", name)
		}
	}
	if err := access.CheckFormFieldInput(ctx, form, map[string]any{"custom_note": "valid"}); err != nil {
		t.Fatal(err)
	}
}
