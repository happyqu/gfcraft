package transport

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/grand"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func TestWriteExportResultStreamsCSV(t *testing.T) {
	const filename = "分批测试.csv"
	const content = "\ufeffID,名称\n1,同名\n3,'=formula\n"
	path := filepath.Join(t.TempDir(), "export.csv")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	server := g.Server("adminx-export-" + grand.S(8))
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.BindHandler("/export", func(request *ghttp.Request) {
		result := &pageconfig.ExportResult{
			Filename:    filename,
			ContentType: "text/csv; charset=utf-8",
			Path:        path,
			Cleanup:     func() { _ = os.Remove(path) },
		}
		if err := writeExportResult(request, result); err != nil {
			request.Response.WriteStatus(http.StatusInternalServerError, err.Error())
		}
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/export", server.GetListenedPort()))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || string(body) != content {
		t.Fatalf("export response = %d, %q, %v", response.StatusCode, body, err)
	}
	disposition, parameters, err := mime.ParseMediaType(response.Header.Get("Content-Disposition"))
	if err != nil || disposition != "attachment" || parameters["filename"] != filename {
		t.Fatalf("attachment header = %q, %v, %v", disposition, parameters, err)
	}
	if response.Header.Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("content type = %q", response.Header.Get("Content-Type"))
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("temporary export file still present: %v", err)
	}
}
