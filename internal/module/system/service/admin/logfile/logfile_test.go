package logfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestDirectoryUsesLoggerPath(t *testing.T) {
	cfg := g.Cfg()
	previous := cfg.GetAdapter()
	t.Cleanup(func() { cfg.SetAdapter(previous) })
	for _, tc := range []struct {
		config string
		want   string
	}{
		{`{"logger":{"path":"./logs"}}`, "./logs"},
		{`{"logger":{"path":""}}`, ""},
		{`{"logger":{"stdout":true}}`, ""},
	} {
		adapter, err := gcfg.NewAdapterContent(tc.config)
		if err != nil {
			t.Fatal(err)
		}
		cfg.SetAdapter(adapter)
		if got, err := Directory(t.Context()); err != nil || got != tc.want {
			t.Errorf("Directory() = %q, %v, want %q", got, err, tc.want)
		}
	}
}

func TestListAndReadLogFiles(t *testing.T) {
	directory := t.TempDir()
	content := strings.Repeat("第一条日志\r\n", 12000) + "<b>末尾日志</b>\n"
	write := func(name, text string) string {
		t.Helper()
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("recent.log", content)
	empty := write("empty.LOG", "")
	older := time.Now().Add(-time.Hour)
	if err := os.Chtimes(empty, older, older); err != nil {
		t.Fatal(err)
	}
	write("config.yaml", "other file")
	if err := os.Mkdir(filepath.Join(directory, "subdirectory.log"), 0o700); err != nil {
		t.Fatal(err)
	}
	list, err := List(directory)
	if err != nil || !list.Configured || len(list.Files) != 2 || list.Files[0].Name != "recent.log" {
		t.Fatalf("List() = %+v, %v", list, err)
	}
	latest, err := Read(directory, "recent.log", nil)
	if err != nil || latest.Start == 0 || latest.End-latest.Start > pageBytes ||
		!strings.HasPrefix(latest.Content, "第一条日志") || !strings.HasSuffix(latest.Content, "<b>末尾日志</b>\n") {
		t.Fatalf("latest page did not contain the expected complete lines: %v", err)
	}
	previous, err := Read(directory, "recent.log", &latest.Start)
	if err != nil || previous.Start != 0 || previous.Content+latest.Content != content {
		t.Fatalf("pages did not reconstruct the file: %v", err)
	}
	page, err := Read(directory, "empty.LOG", nil)
	if err != nil || page.Content != "" || page.End != 0 {
		t.Fatalf("empty page = %+v, %v", page, err)
	}
	for _, name := range []string{"config.yaml", "subdirectory.log", "../recent.log", `..\recent.log`} {
		if _, err := Read(directory, name, nil); err == nil {
			t.Errorf("Read accepted %q", name)
		}
	}
	if _, err := Read(directory, "empty.LOG", &latest.Start); err == nil {
		t.Error("Read accepted an offset past the file end")
	}
}

func TestReadPageKeepsUTF8AcrossLongLine(t *testing.T) {
	content := strings.Repeat("日", pageBytes/3+20)
	reader := strings.NewReader(content)
	latest, err := readPage(reader, int64(len(content)))
	if err != nil || latest.Start <= 0 || latest.Start%3 != 0 {
		t.Fatalf("page did not start at a character boundary: %v", err)
	}
	previous, err := readPage(reader, latest.Start)
	if err != nil || previous.Content+latest.Content != content {
		t.Fatalf("pages did not reconstruct the long line: %v", err)
	}
}
