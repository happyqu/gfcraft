package upload

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/storage"
)

func TestResourceUploadIsolation(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx := WithUploadResource(context.Background(), "shop:goods")
	other := WithUploadResource(context.Background(), "banner:items")
	payload := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+yX2sAAAAASUVORK5CYII="
	path, err := SaveUploadBase64(ctx, "image", "example.png", payload)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(path, "upload/resources/shop/goods/images/") {
		t.Fatalf("wrong resource directory: %s", path)
	}
	legacyRef := "local://" + path
	normalized, err := NormalizeUploadRef(ctx, legacyRef)
	if err != nil || normalized != path {
		t.Fatalf("legacy upload reference normalization = %#v, %v", normalized, err)
	}
	for _, denied := range []context.Context{other, context.Background(), WithUploadResource(ctx, "shop"), WithUploadResource(ctx, "shop:goodsExtra")} {
		if _, err := DeleteUpload(denied, &DeleteUploadReq{Ref: path}); err == nil {
			t.Fatal("foreign or unbound resource removed file")
		}
	}
	filePath := filepath.Join("resource", "public", filepath.FromSlash(path))
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("denied deletion changed file: %v", err)
	}
	if _, err := DeleteUpload(ctx, &DeleteUploadReq{Ref: legacyRef}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Fatalf("own attachment still exists: %v", err)
	}
	if _, err := DeleteUpload(ctx, &DeleteUploadReq{Ref: path}); err != nil {
		t.Fatalf("repeat removal: %v", err)
	}
	if _, err := SaveUploadBase64(context.Background(), "image", "unbound.png", payload); err == nil {
		t.Fatal("未绑定资源仍可上传")
	}
	for _, ctx := range []context.Context{ctx, other, context.Background()} {
		if _, err := DeleteUpload(ctx, &DeleteUploadReq{Ref: "local://upload/images/20261104/a.png"}); err == nil {
			t.Fatal("历史通用目录仍可删除")
		}
	}
}

func TestResourceUploadKeyEncodingAndDirectoryBoundaries(t *testing.T) {
	adapter, err := gcfg.NewAdapterContent(`
storage:
  diskRef:
    enabled: true
  default: local
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })

	keys := []string{"shop:goods", "shop:Goods", "shop/goods", "shop:goods/../files", "shop:goods~2f", "shop:con", "shop:~636f6e", "shop:中文"}
	seen := map[string]string{}
	for _, key := range keys {
		prefix, err := uploadResourcePrefix(WithUploadResource(context.Background(), key))
		if err != nil {
			t.Fatal(err)
		}
		folded := strings.ToLower(prefix)
		if old, exists := seen[folded]; exists {
			t.Fatalf("keys %q and %q collide: %s", old, key, prefix)
		}
		seen[folded] = key
		if strings.Contains(prefix, "..") || strings.Contains(prefix, "\\") {
			t.Fatalf("unsafe key encoding: %s", prefix)
		}
	}
	ctx := WithUploadResource(context.Background(), "shop:goods")
	for _, url := range []string{
		"upload/resources/shop/goods2/images/20261104/a.png",
		"upload/resources/shop/goods/images/20261104/files/20261104/a.png",
		"upload/resources/shop/goods/images/not-a-date/a.png",
		"UPLOAD/RESOURCES/shop/goods/images/20261104/a.png",
	} {
		if isAllowedUploadPath(ctx, url) {
			t.Fatalf("foreign layout allowed: %s", url)
		}
	}
	for _, key := range []string{"", ":goods", "shop:", "shop::goods"} {
		if _, err := uploadResourcePrefix(WithUploadResource(context.Background(), key)); err == nil {
			t.Fatalf("empty resource component allowed: %q", key)
		}
	}
	for _, path := range []string{
		"local://upload/resources./shop/goods/images/20261104/a.png",
		"local://upload/resources /shop/goods/images/20261104/a.png",
		"local://upload/resources/shop/goods/images/20261104/a.png:stream",
	} {
		if _, err := NormalizeUploadRef(ctx, path); err == nil {
			t.Fatalf("Windows path alias allowed: %s", path)
		}
	}
}

func TestResourceUploadDiskIsolation(t *testing.T) {
	t.Chdir(t.TempDir())
	adapter, err := gcfg.NewAdapterContent(`{
		"storage": {
			"diskRef": {"enabled": true},
			"default": "local",
			"disks": {
				"local": {"driver": "local", "root": "resource/public"},
				"archive": {"driver": "local", "root": "resource/archive"}
			}
		},
		"adminx": {"upload": {"disk": "archive"}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	t.Cleanup(storage.UseManagerForTest("local"))

	ctx := WithUploadResource(context.Background(), "shop:goods")
	localCtx := storage.WithDisk(ctx, "local")
	const name = "upload/resources/shop/goods/files/20261210/report.txt"

	for _, diskName := range []string{"local", "archive"} {
		disk, err := storage.DiskFor(ctx, diskName)
		if err != nil {
			t.Fatal(err)
		}
		if err := disk.Put(ctx, name, strings.NewReader(diskName)); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		ctx     context.Context
		allowed string
		denied  string
	}{
		{ctx: ctx, allowed: "archive", denied: "local"},
		{ctx: localCtx, allowed: "local", denied: "archive"},
	} {
		deniedRef := tc.denied + "://" + name
		if _, err := NormalizeUploadRef(tc.ctx, deniedRef); err == nil {
			t.Fatalf("foreign disk reference accepted: %s", deniedRef)
		}
		if _, err := DeleteUpload(tc.ctx, &DeleteUploadReq{Ref: deniedRef}); err == nil {
			t.Fatalf("foreign disk deletion accepted: %s", deniedRef)
		}
		disk, err := storage.DiskFor(ctx, tc.denied)
		if err != nil {
			t.Fatal(err)
		}
		if data, err := disk.Read(ctx, name); err != nil || string(data) != tc.denied {
			t.Fatalf("denied deletion changed %s: %q, %v", deniedRef, data, err)
		}

		allowedRef := tc.allowed + "://" + name
		if normalized, err := NormalizeUploadRef(tc.ctx, allowedRef); err != nil || normalized != allowedRef {
			t.Fatalf("configured disk reference rejected: %v, %v", normalized, err)
		}
		foreignResourceRef := tc.allowed + "://upload/resources/shop/other/files/20261210/report.txt"
		if _, err := NormalizeUploadRef(tc.ctx, foreignResourceRef); err == nil {
			t.Fatalf("foreign resource reference accepted: %s", foreignResourceRef)
		}
		if _, err := DeleteUpload(tc.ctx, &DeleteUploadReq{Ref: foreignResourceRef}); err == nil {
			t.Fatalf("foreign resource deletion accepted: %s", foreignResourceRef)
		}
	}

	for _, tc := range []struct {
		ctx  context.Context
		disk string
	}{
		{ctx: ctx, disk: "archive"},
		{ctx: localCtx, disk: "local"},
	} {
		ref := tc.disk + "://" + name
		for i := 0; i < 2; i++ {
			if _, err := DeleteUpload(tc.ctx, &DeleteUploadReq{Ref: ref}); err != nil {
				t.Fatalf("delete %s (attempt %d): %v", ref, i+1, err)
			}
		}
		disk, err := storage.DiskFor(ctx, tc.disk)
		if err != nil {
			t.Fatal(err)
		}
		if exists, err := disk.Exists(ctx, name); err != nil || exists {
			t.Fatalf("allowed attachment still exists on %s: %v, %v", tc.disk, exists, err)
		}
	}
}

func TestResourceUploadWritesDiskRefWhenEnabled(t *testing.T) {
	t.Chdir(t.TempDir())
	adapter, err := gcfg.NewAdapterContent(`
storage:
  diskRef:
    enabled: true
  default: local
  disks:
    local:
      driver: local
      root: resource/public
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	t.Cleanup(storage.UseManagerForTest("local"))

	ctx := WithUploadResource(context.Background(), "test:media")
	payload := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+yX2sAAAAASUVORK5CYII="
	ref, err := SaveUploadBase64(ctx, "image", "example.png", payload)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ref, "local://upload/resources/test/media/images/") {
		t.Fatalf("enabled upload reference = %q", ref)
	}
	normalized, err := NormalizeUploadRef(ctx, ref)
	if err != nil || normalized != ref {
		t.Fatalf("enabled NormalizeUploadRef = %#v, %v", normalized, err)
	}
	if _, err := DeleteUpload(ctx, &DeleteUploadReq{Ref: ref}); err != nil {
		t.Fatal(err)
	}
}
