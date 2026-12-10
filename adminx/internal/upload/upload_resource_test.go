package upload

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if !strings.HasPrefix(path, "local://upload/resources/shop/goods/images/") {
		t.Fatalf("wrong resource directory: %s", path)
	}
	for _, denied := range []context.Context{other, context.Background(), WithUploadResource(ctx, "shop"), WithUploadResource(ctx, "shop:goodsExtra")} {
		if _, err := DeleteUpload(denied, &DeleteUploadReq{Ref: path}); err == nil {
			t.Fatal("foreign or unbound resource removed file")
		}
	}
	filePath := filepath.Join("resource", "public", filepath.FromSlash(strings.TrimPrefix(path, "local://")))
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("denied deletion changed file: %v", err)
	}
	if _, err := DeleteUpload(ctx, &DeleteUploadReq{Ref: path}); err != nil {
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
