package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

type failingConfigAdapter struct{}

func (failingConfigAdapter) Available(context.Context, ...string) bool { return true }
func (failingConfigAdapter) Get(context.Context, string) (any, error) {
	return nil, errors.New("configuration backend failed")
}
func (failingConfigAdapter) Data(context.Context) (map[string]any, error) {
	return nil, errors.New("configuration backend failed")
}

func TestParseRefRejectsInvalidValues(t *testing.T) {
	useDiskRefConfig(t, true)
	valid := "local://upload/images/a.png"
	ref, err := ParseRef(valid)
	if err != nil || ref.String() != valid {
		t.Fatalf("ParseRef() = %#v, %v", ref, err)
	}
	for _, value := range []string{
		"", "/upload/a.png", "https://example.com/a.png", "local:///a.png",
		"local://../a.png", "local://a/../b.png", "local://a\\b.png",
		"local://a.png?x=1", "local://a:stream", "Local://a.png",
	} {
		if _, err := ParseRef(value); !errors.Is(err, ErrInvalidRef) {
			t.Errorf("ParseRef(%q) error = %v", value, err)
		}
	}
}

func TestStorageRefPersistenceConfiguration(t *testing.T) {
	ctx := context.Background()
	ref, err := NewRef("local", "upload/a.txt")
	if err != nil {
		t.Fatal(err)
	}

	useDiskRefConfig(t, false)
	if _, err := ParseRefWithContext(ctx, ref.String()); !errors.Is(err, ErrInvalidRef) {
		t.Fatalf("disabled ParseRef error = %v", err)
	}
	stored, err := ParseStoredRef(ctx, ref.Path, "local")
	if err != nil || stored != ref {
		t.Fatalf("disabled ParseStoredRef = %#v, %v", stored, err)
	}
	legacyStored, err := ParseStoredRef(ctx, ref.String(), "local")
	if err != nil || legacyStored != ref {
		t.Fatalf("disabled legacy ParseStoredRef = %#v, %v", legacyStored, err)
	}
	value, err := FormatRef(ctx, ref)
	if err != nil || value != ref.Path {
		t.Fatalf("disabled FormatRef = %q, %v", value, err)
	}

	useDiskRefConfig(t, true)
	stored, err = ParseStoredRef(ctx, ref.String(), "local")
	if err != nil || stored != ref {
		t.Fatalf("enabled ParseStoredRef = %#v, %v", stored, err)
	}
	value, err = FormatRef(ctx, ref)
	if err != nil || value != ref.String() {
		t.Fatalf("enabled FormatRef = %q, %v", value, err)
	}
}

func TestStorageDiskRefIsDisabledByDefault(t *testing.T) {
	ctx := context.Background()
	adapter, err := gcfg.NewAdapterContent("storage:\n  default: local\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })

	ref, err := NewRef("local", "upload/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseRefWithContext(ctx, ref.String()); !errors.Is(err, ErrInvalidRef) {
		t.Fatalf("default ParseRef error = %v", err)
	}
	stored, err := ParseStoredRef(ctx, ref.String(), "local")
	if err != nil || stored != ref {
		t.Fatalf("default legacy ParseStoredRef = %#v, %v", stored, err)
	}
	value, err := FormatRef(ctx, ref)
	if err != nil || value != ref.Path {
		t.Fatalf("default FormatRef = %q, %v", value, err)
	}
}

func TestLocalDiskLaravelStyleOperations(t *testing.T) {
	configureStorage(t, t.TempDir())
	ctx := context.Background()
	disk, err := DiskFor(ctx, "local")
	if err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(ctx, "docs/a.txt", strings.NewReader("body"), ContentType("text/plain")); err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(ctx, "docs/a.txt", strings.NewReader("overwrite")); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("duplicate Put error = %v", err)
	}
	if exists, err := disk.Exists(ctx, "docs/a.txt"); err != nil || !exists {
		t.Fatalf("Exists = %v, %v", exists, err)
	}
	if missing, err := disk.Missing(ctx, "docs/missing.txt"); err != nil || !missing {
		t.Fatalf("Missing = %v, %v", missing, err)
	}
	if data, err := disk.Read(ctx, "docs/a.txt"); err != nil || string(data) != "body" {
		t.Fatalf("Read = %q, %v", data, err)
	}
	stream, err := disk.ReadStream(ctx, "docs/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(stream)
	stream.Close()
	if err != nil || string(data) != "body" {
		t.Fatalf("ReadStream = %q, %v", data, err)
	}
	if size, err := disk.Size(ctx, "docs/a.txt"); err != nil || size != 4 {
		t.Fatalf("Size = %d, %v", size, err)
	}
	if modified, err := disk.LastModified(ctx, "docs/a.txt"); err != nil || modified.IsZero() {
		t.Fatalf("LastModified = %v, %v", modified, err)
	}
	if err := disk.Copy(ctx, "docs/a.txt", "docs/nested/b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := disk.Move(ctx, "docs/nested/b.txt", "docs/c.txt"); err != nil {
		t.Fatal(err)
	}
	files, err := disk.AllFiles(ctx, "docs")
	if err != nil || strings.Join(files, ",") != "docs/a.txt,docs/c.txt" {
		t.Fatalf("AllFiles = %v, %v", files, err)
	}
	directories, err := disk.Directories(ctx, "docs")
	if err != nil || len(directories) != 0 {
		t.Fatalf("Directories = %v, %v", directories, err)
	}
	if err := disk.Append(ctx, "docs/c.txt", "+tail"); err != nil {
		t.Fatal(err)
	}
	if err := disk.Prepend(ctx, "docs/c.txt", "head+"); err != nil {
		t.Fatal(err)
	}
	if data, _ := disk.Read(ctx, "docs/c.txt"); string(data) != "head+body+tail" {
		t.Fatalf("append/prepend = %q", data)
	}
	url, err := disk.URL(ctx, "docs/a.txt")
	if err != nil || url != "/docs/a.txt" {
		t.Fatalf("URL = %q, %v", url, err)
	}
	resolved, err := ResolveURL(ctx, "/docs/a.txt")
	if err != nil || resolved != "/docs/a.txt" {
		t.Fatalf("ResolveURL = %q, %v", resolved, err)
	}
	if err := disk.DeleteFiles(ctx, "docs/a.txt", "docs/c.txt", "docs/missing.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := disk.Stat(ctx, "docs/a.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted Stat error = %v", err)
	}
}

func TestLocalDiskRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	configureStorage(t, root)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	disk, err := DiskFor(context.Background(), "local")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := disk.Read(context.Background(), "escape/secret.txt"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("symlink escape error = %v", err)
	}
}

func TestWithDiskOverridesDefaultWithoutChangingStoredPath(t *testing.T) {
	configureStorage(t, t.TempDir())
	ctx := WithDisk(context.Background(), "local")
	disk, err := Default(ctx)
	if err != nil || disk.Name() != "local" {
		t.Fatalf("Default() = %v, %v", disk, err)
	}
	ref, err := NewRef(disk.Name(), "upload/a.txt")
	if err != nil || ref.String() != "local://upload/a.txt" {
		t.Fatalf("NewRef() = %q, %v", ref.String(), err)
	}
}

func TestUploadDiskNameFallsBackToDefault(t *testing.T) {
	adapter, err := gcfg.NewAdapterContent("storage:\n  default: local\nadminx:\n  upload:\n    disk: oss\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	if got := UploadDiskName(context.Background()); got != "oss" {
		t.Fatalf("UploadDiskName = %q", got)
	}
	if got := UploadDiskName(WithDisk(context.Background(), "archive")); got != "archive" {
		t.Fatalf("explicit disk override = %q", got)
	}
	emptyAdapter, err := gcfg.NewAdapterContent("storage:\n  default: local\n")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(emptyAdapter)
	if got := UploadDiskName(context.Background()); got != "local" {
		t.Fatalf("UploadDiskName fallback = %q", got)
	}
}

func TestResolveURLKeepsExternalURL(t *testing.T) {
	const external = "https://doublec-files.eintone.com/images/example.png"
	actual, err := ResolveURL(context.Background(), external)
	if err != nil || actual != external {
		t.Fatalf("ResolveURL() = %q, %v", actual, err)
	}
}

func TestResolveURLUsesDefaultDiskForRelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	adapter, err := gcfg.NewAdapterContent(`
storage:
  diskRef:
    enabled: true
  default: archive
  disks:
    archive:
      driver: local
      publicBaseURL: https://media.example.com
adminx:
  upload:
    disk: local
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	t.Cleanup(UseManagerForTest("local"))

	const image = "uploads/photo.jpg"
	for _, tc := range []struct {
		value string
		url   string
		err   error
	}{
		{value: image, url: "https://media.example.com/" + image},
		{value: "local://" + image, url: "/" + image},
		{value: "missing://" + image, err: ErrDiskNotFound},
		{value: "/" + image, url: "https://media.example.com/" + image},
		{value: "//" + image, err: ErrInvalidRef},
		{value: "../" + image, err: ErrInvalidRef},
		{value: "/../" + image, err: ErrInvalidRef},
		{value: "local:///" + image, err: ErrInvalidRef},
	} {
		got, err := ResolveURL(context.Background(), tc.value)
		if got != tc.url || !errors.Is(err, tc.err) {
			t.Errorf("ResolveURL(%q) = %q, %v, want %q, %v", tc.value, got, err, tc.url, tc.err)
		}
	}
}

func TestResolveURLReadsLegacyDiskRefsWhenDisabled(t *testing.T) {
	t.Chdir(t.TempDir())
	adapter, err := gcfg.NewAdapterContent(`
storage:
  diskRef:
    enabled: false
  default: local
  disks:
    local:
      driver: local
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	t.Cleanup(UseManagerForTest("local"))

	const image = "uploads/photo.jpg"
	for _, tc := range []struct {
		value string
		url   string
		err   error
	}{
		{value: image, url: "/" + image},
		{value: "/" + image, url: "/" + image},
		{value: "local://" + image, url: "/" + image},
	} {
		got, err := ResolveURL(context.Background(), tc.value)
		if got != tc.url || !errors.Is(err, tc.err) {
			t.Errorf("ResolveURL(%q) = %q, %v, want %q, %v", tc.value, got, err, tc.url, tc.err)
		}
	}
}

func TestDiskCacheReloadsChangedConfiguration(t *testing.T) {
	configureStorage(t, t.TempDir())
	first, err := DiskFor(context.Background(), "local")
	if err != nil {
		t.Fatal(err)
	}
	secondRoot := t.TempDir()
	adapter, err := gcfg.NewAdapterContent("storage:\n  disks:\n    local:\n      driver: local\n      root: " + filepath.ToSlash(secondRoot) + "\n")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	second, err := DiskFor(context.Background(), "local")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("disk configuration changes did not recreate the cached disk")
	}
}

func TestDiskConfigDoesNotHideBackendErrors(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(failingConfigAdapter{})
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	if _, err := DiskFor(context.Background(), "local"); err == nil || !strings.Contains(err.Error(), "backend failed") {
		t.Fatalf("DiskFor() error = %v", err)
	}
}

func configureStorage(t *testing.T, root string) {
	t.Helper()
	adapter, err := gcfg.NewAdapterContent("storage:\n  default: local\n  disks:\n    local:\n      driver: local\n      root: " + filepath.ToSlash(root) + "\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	restoreManager := UseManagerForTest("local")
	t.Cleanup(func() {
		restoreManager()
		g.Cfg().SetAdapter(previous)
	})
}

func useDiskRefConfig(t *testing.T, enabled bool) {
	t.Helper()
	value := "false"
	if enabled {
		value = "true"
	}
	adapter, err := gcfg.NewAdapterContent("storage:\n  diskRef:\n    enabled: " + value + "\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
}

func TestDiskConfigDoesNotReadEnvironmentImplicitly(t *testing.T) {
	t.Setenv("ALIYUN_OSS_ACCESS_KEY_ID", "env-id")
	t.Setenv("ALIYUN_OSS_ACCESS_KEY_SECRET", "env-secret")
	t.Setenv("ALIYUN_OSS_SECURITY_TOKEN", "env-token")
	t.Setenv("ALIYUN_OSS_BUCKET", "env-bucket")
	adapter, err := gcfg.NewAdapterContent(`
storage:
  disks:
    oss:
      driver: oss
      accessKeyID: ""
      accessKeySecret: ""
      securityToken: ""
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	cfg, err := DiskConfigFor(context.Background(), "oss")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"accessKeyID", "accessKeySecret", "securityToken", "bucket"} {
		if value, _ := cfg.Options[key].(string); value != "" {
			t.Fatalf("empty or absent field %s must not read environment variables", key)
		}
	}
}

func TestDeleteDirectoryRejectsRootBeforeDriver(t *testing.T) {
	disk := &Disk{name: "test"}
	for _, directory := range []string{"", "/", "///", "..", "a/../b"} {
		if err := disk.DeleteDirectory(context.Background(), directory); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("DeleteDirectory(%q) = %v", directory, err)
		}
	}
}

func TestLocalDiskRejectsSymlinkOperations(t *testing.T) {
	root := t.TempDir()
	configureStorage(t, root)
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"escape": outside, "secret.txt": secret, "root-link": root} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
	}
	ctx := context.Background()
	disk, err := DiskFor(ctx, "local")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := disk.Read(ctx, "secret.txt"); err == nil {
		t.Fatal("read followed an escaping final symlink")
	}
	if _, err := disk.Stat(ctx, "secret.txt"); err == nil {
		t.Fatal("stat followed an escaping final symlink")
	}
	if err := disk.Put(ctx, "escape/new/a.txt", strings.NewReader("new")); err == nil {
		t.Fatal("put followed an escaping parent")
	}
	if _, err := os.Stat(filepath.Join(outside, "new")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created a directory outside storage: %v", err)
	}
	if _, err := disk.AllFiles(ctx, "escape"); err == nil {
		t.Fatal("list followed an escaping directory")
	}
	for _, name := range []string{"escape", "root-link", ""} {
		if err := disk.DeleteDirectory(ctx, name); err == nil {
			t.Fatalf("delete directory accepted %q", name)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := disk.Delete(ctx, "empty"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("delete directory as file = %v", err)
	}
	if got, err := os.ReadFile(secret); err != nil || string(got) != "secret" {
		t.Fatalf("outside file changed: %q, %v", got, err)
	}
}

func TestOSSDriverIsNotBuiltIn(t *testing.T) {
	adapter, err := gcfg.NewAdapterContent("storage:\n  default: local\n  disks:\n    oss:\n      driver: oss\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	restore := UseManagerForTest("local")
	t.Cleanup(func() {
		restore()
		g.Cfg().SetAdapter(previous)
	})
	if _, err := DiskFor(context.Background(), "oss"); !errors.Is(err, ErrDriverNotFound) {
		t.Fatalf("unregistered external driver: %v", err)
	}
}

func TestBusinessStorageDriverRegistration(t *testing.T) {
	root := t.TempDir()
	const name = "test-business-disk"
	adapter, err := gcfg.NewAdapterContent("storage:\n  default: archive\n  disks:\n    archive:\n      driver: " + name + "\n      customOption: example\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	restore := UseManagerForTest("archive")
	t.Cleanup(func() {
		restore()
		g.Cfg().SetAdapter(previous)
		factoryMu.Lock()
		delete(factories, name)
		factoryMu.Unlock()
	})
	Register(name, func(ctx context.Context, cfg DiskConfig) (Driver, error) {
		if cfg.Options["customOption"] != "example" {
			t.Fatalf("driver did not receive business options: %v", cfg.Options)
		}
		return &localDriver{root: root}, nil
	})
	ctx := context.Background()
	disk, err := Default(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if disk.Name() != "archive" {
		t.Fatalf("wrong disk: %s", disk.Name())
	}
	if err := disk.Put(ctx, "a.txt", strings.NewReader("custom")); err != nil {
		t.Fatal(err)
	}
	if got, err := disk.Read(ctx, "a.txt"); err != nil || string(got) != "custom" {
		t.Fatalf("custom driver read = %q, %v", got, err)
	}
}
