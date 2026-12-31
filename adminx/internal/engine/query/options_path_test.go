package query

import (
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

type optionPathTestPage struct {
	pageconfig.BasePage
	form *pageconfig.Form
}

func (p *optionPathTestPage) Form() *pageconfig.Form     { return p.form }
func (p *optionPathTestPage) Grid() *pageconfig.Grid     { return nil }
func (p *optionPathTestPage) Filter() *pageconfig.Filter { return nil }
func (p *optionPathTestPage) Detail() *pageconfig.Detail { return nil }

func TestRecursiveOptionPathsForResourcesAndPureForms(t *testing.T) {
	form := pageconfig.NewForm()
	form.Select("category_id").From("category", "id", "name")
	for _, name := range []string{"items", "profile", "metadata"} {
		addSpecTable := func(f *fields.EmbeddedFields) {
			f.Table("spec_values").Columns(func(c *fields.TableColumns) {
				c.Select("spec_id").From("spec", "id", "name")
			})
		}
		switch name {
		case "items":
			form.HasMany(name).Fields(addSpecTable)
		case "profile":
			form.HasOne(name).Fields(addSpecTable)
		default:
			form.Embeds(name).Fields(addSpecTable)
		}
	}
	page := &optionPathTestPage{BasePage: pageconfig.NewBasePage("test"), form: form}
	for _, path := range []string{"category_id", "items.spec_values.spec_id", "profile.spec_values.spec_id", "metadata.spec_values.spec_id"} {
		for _, lookup := range []func() (pageconfig.Field, bool){
			func() (pageconfig.Field, bool) { return findOptionSourceField(page, path) },
			func() (pageconfig.Field, bool) { return findFormOptionSourceField(form, path) },
		} {
			field, ok := lookup()
			if !ok || field.Props["source"].(map[string]any)["type"] != "table" {
				t.Fatalf("declared source not found: %s", path)
			}
		}
	}
	for _, path := range []string{"", "categoryId", "items.specValues.specId", "items..spec_id", "items.spec_values.spec_id.extra", "items.spec_values.unknown", "category_id.name", ".items", "items.spec_values."} {
		if _, ok := findOptionSourceField(page, path); ok {
			t.Fatalf("undeclared source found: %s", path)
		}
	}
}
