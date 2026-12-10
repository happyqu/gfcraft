package oss

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	aliyun "github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/storage"
)

func TestDriverAgainstMockOSS(t *testing.T) {
	var mu sync.Mutex
	objects := map[string][]byte{}
	headRequests, getRequests, copyRequests := 0, 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		key := strings.TrimPrefix(request.URL.Path, "/")
		switch request.Method {
		case http.MethodPut:
			if request.Header.Get("If-None-Match") != "" {
				writer.WriteHeader(http.StatusBadRequest)
				return
			}
			if _, exists := objects[key]; exists && request.Header.Get("X-Oss-Forbid-Overwrite") == "true" {
				writer.Header().Set("Content-Type", "application/xml")
				writer.WriteHeader(http.StatusConflict)
				_, _ = io.WriteString(writer, "<Error><Code>FileAlreadyExists</Code><Message>object already exists</Message></Error>")
				return
			}
			if source := request.Header.Get("X-Oss-Copy-Source"); source != "" {
				copyRequests++
				source, _ = url.QueryUnescape(strings.TrimPrefix(source, "/"))
				data, ok := objects[source]
				if !ok {
					writer.WriteHeader(http.StatusNotFound)
					return
				}
				objects[key] = append([]byte(nil), data...)
				writer.Header().Set("Content-Type", "application/xml")
				_, _ = io.WriteString(writer, "<CopyObjectResult><ETag>test-etag</ETag><LastModified>2026-01-01T00:00:00.000Z</LastModified></CopyObjectResult>")
				return
			}
			data, _ := io.ReadAll(request.Body)
			objects[key] = data
			writer.Header().Set("ETag", "test-etag")
		case http.MethodGet:
			getRequests++
			data, exists := objects[key]
			if !exists {
				writer.WriteHeader(http.StatusNotFound)
				return
			}
			writer.Header().Set("Content-Type", "text/plain")
			writer.Header().Set("Content-Length", "4")
			writer.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
			writer.Write(data)
		case http.MethodHead:
			headRequests++
			if _, exists := objects[key]; !exists {
				writer.WriteHeader(http.StatusNotFound)
				return
			}
			writer.Header().Set("Content-Type", "text/plain")
			writer.Header().Set("Content-Length", "4")
			writer.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		case http.MethodDelete:
			delete(objects, key)
			writer.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()
	client, err := aliyun.New(server.URL, "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	bucket, err := client.Bucket("test-bucket")
	if err != nil {
		t.Fatal(err)
	}
	driver := &driver{bucket: bucket, prefix: "go-admin/test", publicBaseURL: "https://cdn.example.com"}
	ctx := context.Background()
	if err := driver.Put(ctx, "upload/a.txt", strings.NewReader("body"), storage.PutOptions{ContentLength: 4, ContentType: "text/plain"}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	_, exists := objects["test-bucket/go-admin/test/upload/a.txt"]
	mu.Unlock()
	if !exists {
		t.Fatal("object prefix not applied")
	}
	if err := driver.Put(ctx, "upload/a.txt", strings.NewReader("body"), storage.PutOptions{ContentLength: -1}); !errors.Is(err, storage.ErrAlreadyExists) {
		t.Fatalf("duplicate Put error = %v", err)
	}
	object, err := driver.Get(ctx, "upload/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(object.Body)
	object.Body.Close()
	if err != nil || string(data) != "body" {
		t.Fatalf("Get = %q, %v", data, err)
	}
	if object.Info.Size != 4 || object.Info.ContentType != "text/plain" {
		t.Fatalf("Get info = %#v", object.Info)
	}
	if err := driver.Copy(ctx, "upload/a.txt", "upload/b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := driver.Copy(ctx, "upload/a.txt", "upload/b.txt"); !errors.Is(err, storage.ErrAlreadyExists) {
		t.Fatalf("duplicate Copy error = %v", err)
	}
	mu.Lock()
	if getRequests != 1 || headRequests != 0 || copyRequests != 1 || string(objects["test-bucket/go-admin/test/upload/b.txt"]) != "body" {
		t.Errorf("unexpected request counts: GET=%d HEAD=%d COPY=%d", getRequests, headRequests, copyRequests)
	}
	mu.Unlock()
	if url, err := driver.URL(ctx, "upload/a.txt"); err != nil || url != "https://cdn.example.com/go-admin/test/upload/a.txt" {
		t.Fatalf("URL = %q, %v", url, err)
	}
	if url, err := driver.TemporaryURL(ctx, "upload/a.txt", time.Minute); err != nil || !strings.Contains(url, "Signature=") {
		t.Fatalf("TemporaryURL = %q, %v", url, err)
	}
	if err := driver.Delete(ctx, "upload/a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := driver.Stat(ctx, "upload/a.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Stat after delete = %v", err)
	}
}

func TestExplicitRegistration(t *testing.T) {
	adapter, err := gcfg.NewAdapterContent(`
storage:
  default: cloud
  disks:
    cloud:
      driver: oss
      endpoint: https://oss-cn-hangzhou.aliyuncs.com
      accessKeyID: test-id
      accessKeySecret: test-secret
      bucket: test-bucket
      prefix: uploads
      publicBaseURL: https://cdn.example.com
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	restore := storage.UseManagerForTest("cloud")
	t.Cleanup(func() {
		restore()
		g.Cfg().SetAdapter(previous)
	})
	ctx := context.Background()
	if _, err := storage.Default(ctx); !errors.Is(err, storage.ErrDriverNotFound) {
		t.Fatalf("import unexpectedly registered OSS: %v", err)
	}
	Register()
	disk, err := storage.Default(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value, err := disk.URL(ctx, "a.txt"); err != nil || value != "https://cdn.example.com/uploads/a.txt" {
		t.Fatalf("configured OSS disk = %q, %v", value, err)
	}
}

func TestNewRejectsIncompleteConfig(t *testing.T) {
	if _, err := New(context.Background(), storage.DiskConfig{Driver: "oss"}); err == nil {
		t.Fatal("incomplete OSS configuration accepted")
	}
}
