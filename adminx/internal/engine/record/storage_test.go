package record

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/storage"
)

func TestResolveStorageFieldsBuildsFileViewsForNestedFields(t *testing.T) {
	t.Chdir(t.TempDir())
	adapter, err := gcfg.NewAdapterContent(`
storage:
  diskRef:
    enabled: true
  default: local
  disks:
    media:
      driver: local
      publicBaseURL: https://uploads.example.com
adminx:
  upload:
    disk: media
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	t.Cleanup(storage.UseManagerForTest("local"))

	form := pageconfig.NewForm()
	form.Image("cover")
	form.Table("media").Columns(func(columns *fields.TableColumns) {
		columns.Image("url")
		columns.Text("link")
	})
	page := &displayTestPage{form: form}
	row := map[string]any{
		"cover": "local://upload/resources/test/media/images/20261209/a.png",
		"media": `[{"url":"upload/resources/test/media/images/20261209/b.png","link":"https://example.com"}]`,
	}
	if err := ResolveStorageFields(context.Background(), page, row); err != nil {
		t.Fatal(err)
	}
	cover := row["cover"].(*storage.FileView)
	if cover.Ref != "local://upload/resources/test/media/images/20261209/a.png" || cover.URL != "/upload/resources/test/media/images/20261209/a.png" {
		t.Fatalf("cover = %#v", cover)
	}
	media := row["media"].([]any)[0].(map[string]any)
	image := media["url"].(*storage.FileView)
	if image.Ref != "upload/resources/test/media/images/20261209/b.png" ||
		image.URL != "https://uploads.example.com/"+image.Ref || media["link"] != "https://example.com" {
		t.Fatalf("media = %#v", media)
	}
}
