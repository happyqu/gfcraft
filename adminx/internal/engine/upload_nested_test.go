package engine

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
)

func TestResourceMultipartAndNestedUploads(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx := upload.WithUploadResource(context.Background(), "test:media")
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("attachment", "report.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("report bytes")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(1024); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = req.MultipartForm.RemoveAll() })
	ref, err := upload.SaveUploadFile(ctx, "file", &ghttp.UploadFile{FileHeader: req.MultipartForm.File["attachment"][0]})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ref, "local://upload/resources/test/media/files/") {
		t.Fatalf("multipart escaped resource: %s", ref)
	}
	form := pageconfig.NewForm()
	form.HasMany("items").Fields(func(f *fields.EmbeddedFields) {
		f.Image("image")
	})
	value, err := cleanNestedValue(ctx, form.Fields[0], []any{map[string]any{"image": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+yX2sAAAAASUVORK5CYII="}})
	if err != nil {
		t.Fatal(err)
	}
	image := value.([]any)[0].(map[string]any)["image"].(string)
	if !strings.HasPrefix(image, "local://upload/resources/test/media/images/") {
		t.Fatalf("nested upload escaped resource: %s", image)
	}
}
