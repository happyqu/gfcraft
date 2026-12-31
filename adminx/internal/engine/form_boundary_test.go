package engine

import (
	"context"
	"reflect"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/fields"
	schemaadmin "github.com/happyqu/gfcraft/adminx/internal/schema"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type formBoundaryPage struct {
	testPage
	form      *pageconfig.Form
	submitted pageconfig.FormData
}

func (p *formBoundaryPage) Form() *pageconfig.Form { return p.form }
func (p *formBoundaryPage) SubmitForm(ctx context.Context, data pageconfig.FormData) (*pageconfig.FormResult, error) {
	p.submitted = data
	return &pageconfig.FormResult{Message: "saved"}, nil
}

func TestMappedDateRangeReadWriteAndValidation(t *testing.T) {
	ctx := context.Background()
	form := pageconfig.NewForm()
	form.DateTimeRange("active_time").DateRangeFields("start_at", "end_at").Required()
	p := &formBoundaryPage{form: form}
	input := map[string]any{"start_at": "2026-11-01 00:00:00", "end_at": "2026-11-03 00:00:00"}
	if err := validateFormData(ctx, p, form, input, 0); err != nil {
		t.Fatal(err)
	}
	clean, err := allowedFormData(ctx, p, input)
	if err != nil {
		t.Fatal(err)
	}
	want := gdb.Map{"start_at": input["start_at"], "end_at": input["end_at"]}
	if !reflect.DeepEqual(clean, want) {
		t.Fatalf("mapped writes=%#v", clean)
	}
	row := normalizeRecord(p, gdb.Record{"start_at": gvar.New(input["start_at"]), "end_at": gvar.New(input["end_at"])})
	if !reflect.DeepEqual(row, input) {
		t.Fatalf("mapped read=%#v", row)
	}
	schema := schemaadmin.BuildFormSchema(form)
	if !reflect.DeepEqual(schema.Fields[0].Props["rangeFields"], []string{"start_at", "end_at"}) {
		t.Fatalf("schema=%#v", schema.Fields[0])
	}
	if err := validateFormData(ctx, p, form, map[string]any{"start_at": input["start_at"]}, 0); err == nil {
		t.Fatal("missing upper bound accepted")
	}
	form.Fields[0].Disabled = true
	stripped := clientFormData(form, map[string]any{"active_time": []any{1, 2}, "start_at": input["start_at"], "end_at": input["end_at"]})
	if len(stripped) != 0 {
		t.Fatalf("disabled range leaked: %#v", stripped)
	}
	form.Fields[0].Disabled = false
	form.Ignore("active_time")
	clean, err = allowedFormData(ctx, p, input)
	if err != nil || len(clean) != 0 {
		t.Fatalf("ignored range=%#v, %v", clean, err)
	}
}

func TestTimeFormFormatsAndMappedFields(t *testing.T) {
	ctx := context.Background()
	form := pageconfig.NewForm()
	form.Time("remind_at").Format("HH:mm")
	form.TimeRange("business_hours").Format("H:i").DateRangeFields("open_at", "close_at").Required()
	schema := schemaadmin.BuildFormSchema(form)
	for index, wantType := range []string{pageconfig.FormFieldTime, pageconfig.FormFieldTimeRange} {
		field := schema.Fields[index]
		if field.Type != wantType || field.Props["valueFormat"] != "HH:mm" {
			t.Fatalf("wrong time schema: %#v", field)
		}
	}
	if !reflect.DeepEqual(schema.Fields[1].Props["rangeFields"], []string{"open_at", "close_at"}) {
		t.Fatalf("wrong time range mapping: %#v", schema.Fields[1])
	}
	p := &formBoundaryPage{form: form}
	input := map[string]any{"remind_at": "09:00", "open_at": "00:00", "close_at": "18:30"}
	if err := validateFormData(ctx, p, form, input, 0); err != nil {
		t.Fatal(err)
	}
	clean, err := allowedFormData(ctx, p, input)
	if err != nil || !reflect.DeepEqual(clean, gdb.Map{"remind_at": "09:00", "open_at": "00:00", "close_at": "18:30"}) {
		t.Fatalf("wrong time writes: %#v, %v", clean, err)
	}
	delete(input, "close_at")
	if err := validateFormData(ctx, p, form, input, 0); err == nil {
		t.Fatal("missing upper time bound accepted")
	}
}

func TestStandaloneRejectsInvalidNestedNamesButKeepsOpaqueKeys(t *testing.T) {
	configured := pageconfig.NewForm()
	configured.Embeds("profile").Fields(func(f *fields.EmbeddedFields) {
		f.Text("mobile_number")
	})
	configured.KeyValue("settings")
	p := &formBoundaryPage{form: configured}
	if _, err := SubmitForm(context.Background(), p, map[string]any{"profile": map[string]any{"mobileNumber": "138"}}); err == nil {
		t.Fatal("camelCase nested key accepted")
	}
	if p.submitted != nil {
		t.Fatal("invalid data reached submit handler")
	}
	if _, err := SubmitForm(context.Background(), p, map[string]any{"profile": map[string]any{"mobile_number": "138"}, "settings": map[string]any{"customKey": "preserved"}}); err != nil {
		t.Fatal(err)
	}
	if p.submitted["settings"].(map[string]any)["customKey"] != "preserved" {
		t.Fatal("opaque keys modified")
	}
}
