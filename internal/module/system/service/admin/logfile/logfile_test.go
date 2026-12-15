package logfile

import (
	"os"
	"path/filepath"
	"runtime"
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

func TestDeleteLogs(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "logs")
	if err := os.MkdirAll(filepath.Join(dir, "folder.log"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.log", "b.LOG", "c.log", "keep.txt", "folder.log/nested.log", "../outside.log"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	link := os.Symlink(filepath.Join(base, "outside.log"), filepath.Join(dir, "link.log")) == nil
	for _, name := range []string{"", "keep.txt", "folder.log", "folder.log/nested.log", "../outside.log", "link.log"} {
		if _, err := Delete(dir, name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if _, err := DeleteAll(""); err == nil {
		t.Fatal("accepted empty directory")
	}
	if result, err := Delete(dir, "a.log"); err != nil || result.Deleted != 1 {
		t.Fatal(result, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.log")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if result, err := DeleteAll(dir); err != nil || result.Deleted != 2 || result.Failed != 0 {
		t.Fatal(result, err)
	}
	for _, name := range []string{"keep.txt", "folder.log/nested.log", "../outside.log"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if link {
		if _, err := os.Lstat(filepath.Join(dir, "link.log")); err != nil {
			t.Fatal(err)
		}
	}
	if result, err := DeleteAll(dir); err != nil || result.Deleted != 0 {
		t.Fatal(result, err)
	}
}

func TestPageGeneration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "current.log")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(before *int64) *Page {
		t.Helper()
		page, err := Read(dir, "current.log", before)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	write("short")
	if page := read(nil); page.Start != 0 || page.Generation != "" {
		t.Fatal("short log should not require a cursor")
	}
	content := strings.Repeat("a", pageBytes+100)
	write(content)
	latest := read(nil)
	if latest.Generation == "" {
		t.Fatal("missing generation for a multi-page log")
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.WriteString("more")
	if closeErr := file.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	if read(&latest.Start).Generation != latest.Generation {
		t.Fatal("appending invalidated an older page")
	}
	write("b" + content[1:])
	replaced := read(&latest.Start)
	if replaced.Generation == latest.Generation {
		t.Fatal("rewritten prefix was not detected")
	}
	if runtime.GOOS == "plan9" || runtime.GOOS == "js" || runtime.GOOS == "wasip1" {
		return
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	write("b" + content[1:])
	if read(&latest.Start).Generation == replaced.Generation {
		t.Fatal("same-name replacement with identical prefix was not detected")
	}
}
