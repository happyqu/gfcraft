package engine

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	schemaadmin "github.com/happyqu/gfcraft/adminx/internal/schema"
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type areaRuntimePage struct {
	testPage
	form *pageconfig.Form
}

func (p *areaRuntimePage) Form() *pageconfig.Form { return p.form }

func TestCascaderSchemasPreserveTreesAndModes(t *testing.T) {
	options := pageconfig.Options{{Value: 1, Label: "商品", Children: pageconfig.Options{{Value: 0, Label: "默认分类"}, {Value: 2, Label: "数码", Disabled: true}}}}
	form := pageconfig.NewForm()
	form.Cascader("category_id", "分类").Options(options).Required().Default(0).CheckStrictly().Filterable().ShowAllLevels(false).Clearable().Help("选择分类").Placeholder("请选择分类")
	form.Cascader("category_ids", "多个分类").Multiple().Options(options).Default([]int{0, 2})
	form.Area("province", "city", "district", "地区")
	schema := schemaadmin.BuildFormSchema(form)
	field := schema.Fields[0]
	if field.Type != pageconfig.FormFieldCascader || field.Field != "category_id" || !field.Required || field.Default != 0 || field.Placeholder != "请选择分类" || field.Props["checkStrictly"] != true || field.Props["filterable"] != true || field.Props["showAllLevels"] != false {
		t.Fatalf("cascader field=%#v", field)
	}
	if !reflect.DeepEqual(field.Options, options) || schema.Fields[1].Props["multiple"] != true || schema.Fields[2].Props["area"] != true {
		t.Fatalf("lost tree/modes: %#v", schema.Fields)
	}
	filter := pageconfig.NewFilter()
	filter.Cascader("category_id", "分类").Multiple().Options(options).Column("category_id").CheckStrictly().Filterable().Default([]int{0}).Help("选择分类").Placeholder("请选择分类")
	filtered := schemaadmin.BuildFilterSchema(filter).Fields[0]
	if filtered.Type != pageconfig.FilterFieldCascader || filtered.Operator != pageconfig.FilterIn || filtered.Props["multiple"] != true || !reflect.DeepEqual(filtered.Options, options) {
		t.Fatalf("filter cascader=%#v", filtered)
	}
}

func TestAreaReadsAndWritesThreeDeclaredColumns(t *testing.T) {
	ctx := context.Background()
	form := pageconfig.NewForm()
	form.Area("province_code", "city_code", "district_code", "省市区").Required()
	page := &areaRuntimePage{form: form}
	data := map[string]any{"province_code": "11", "city_code": "1101", "district_code": "110101", "forged": "ignored"}
	if err := validateFormFields(ctx, page, form, data, 0); err != nil {
		t.Fatal(err)
	}
	clean, err := allowedFormData(ctx, page, data)
	if err != nil {
		t.Fatal(err)
	}
	want := gdb.Map{"province_code": "11", "city_code": "1101", "district_code": "110101"}
	if !reflect.DeepEqual(clean, want) {
		t.Fatalf("area writes=%#v", clean)
	}
	row := normalizeRecord(page, gdb.Record{"province_code": gvar.New("11"), "city_code": gvar.New("1101"), "district_code": gvar.New("110101")})
	if row["province_code"] != "11" || row["city_code"] != "1101" || row["district_code"] != "110101" {
		t.Fatalf("area read=%#v", row)
	}
	delete(data, "district_code")
	if err := validateFormFields(ctx, page, form, data, 0); err == nil {
		t.Fatal("required district was not checked")
	}

	form.Fields[0].Required = false
	for key := range data {
		data[key] = ""
	}
	data["district_code"] = ""
	clean, err = allowedFormData(ctx, page, data)
	if err != nil || len(clean) != 3 || clean["city_code"] != "" || clean["district_code"] != "" {
		t.Fatalf("clear area=%#v, %v", clean, err)
	}

	form.Fields[0].Disabled = true
	stripped := clientFormData(form, data)
	if _, ok := stripped["city_code"]; ok {
		t.Fatalf("disabled area input=%#v", stripped)
	}
	clean, err = allowedFormData(ctx, page, data)
	if err != nil || len(clean) != 0 {
		t.Fatalf("disabled area writes=%#v, %v", clean, err)
	}
}

func TestSpecialRegionAreaInputUsesThreeColumns(t *testing.T) {
	ctx := context.Background()
	form := pageconfig.NewForm()
	form.Area("province_name", "city_name", "district_name", "省市区").Required()
	page := &areaRuntimePage{form: form}
	for _, test := range []struct{ province, district string }{
		{"香港特别行政区", "中西區"},
		{"澳门特别行政区", "花地瑪堂區"},
	} {
		t.Run(test.province, func(t *testing.T) {
			input := map[string]any{"province_name": test.province, "city_name": test.province, "district_name": test.district}
			data := clientFormData(form, input)
			if err := validateFormFields(ctx, page, form, map[string]any(data), 0); err != nil {
				t.Fatal(err)
			}
			clean, err := allowedFormData(ctx, page, map[string]any(data))
			if err != nil {
				t.Fatal(err)
			}
			want := gdb.Map{"province_name": test.province, "city_name": test.province, "district_name": test.district}
			if !reflect.DeepEqual(clean, want) {
				t.Fatalf("area=%#v", clean)
			}
			if input["city_name"] != test.province || input["district_name"] != test.district {
				t.Fatal("input was mutated")
			}
			// Canonical database-column input stays canonical on another submission.
			canonical := clientFormData(form, map[string]any(clean))
			again, err := allowedFormData(ctx, page, map[string]any(canonical))
			if err != nil || !reflect.DeepEqual(again, want) {
				t.Fatalf("resubmit=%#v, %v", again, err)
			}
		})
	}
	for _, data := range []map[string]any{
		{"province_name": "香港特别行政区", "city_name": "中西區", "district_name": ""},
		{"province_name": "香港特别行政区", "city_name": "香港特别行政区", "district_name": ""},
		{"province_name": "北京市", "city_name": "市辖区", "district_name": ""},
		{"province_name": "澳门特别行政区", "city_name": "", "district_name": ""},
	} {
		if err := validateFormFields(ctx, page, form, map[string]any(clientFormData(form, data)), 0); err == nil {
			t.Fatalf("incomplete area accepted: %#v", data)
		}
	}
}
