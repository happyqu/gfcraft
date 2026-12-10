package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/grand"
)

type Disk struct {
	name   string
	driver Driver
	urlTTL time.Duration
}

type diskContextKey struct{}

// WithDisk 为当前业务调用链指定磁盘；未设置时使用 storage.default。
func WithDisk(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, diskContextKey{}, name)
}

func configuredDisk(ctx context.Context) string {
	if name, ok := ctx.Value(diskContextKey{}).(string); ok && name != "" {
		return name
	}
	value, _ := configValue(ctx, "storage.default", "local")
	return value.String()
}

func UploadDiskName(ctx context.Context) string {
	if name, ok := ctx.Value(diskContextKey{}).(string); ok && name != "" {
		return name
	}
	value, _ := configValue(ctx, "adminx.upload.disk", "")
	if name := value.String(); name != "" {
		return name
	}
	return configuredDisk(ctx)
}

func DiskFor(ctx context.Context, name string) (*Disk, error) {
	managerMu.RLock()
	manager := defaultManager
	managerMu.RUnlock()
	return manager.Disk(ctx, name)
}

func Default(ctx context.Context) (*Disk, error) {
	name := configuredDisk(ctx)
	managerMu.RLock()
	manager := defaultManager
	managerMu.RUnlock()
	if name == "" {
		name = manager.defaultName
	}
	return manager.Disk(ctx, name)
}

func (d *Disk) Name() string { return d.name }

func (d *Disk) Put(ctx context.Context, name string, src io.Reader, opts ...PutOption) error {
	if src == nil {
		return fmt.Errorf("%w: nil reader", ErrInvalidPath)
	}
	normalized, err := NormalizePath(name)
	if err != nil {
		return err
	}
	return d.driver.Put(ctx, normalized, src, newPutOptions(opts...))
}

func (d *Disk) PutJSON(ctx context.Context, name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return d.Put(ctx, name, bytes.NewReader(data), ContentType("application/json"))
}

func (d *Disk) Get(ctx context.Context, name string) (*Object, error) {
	normalized, err := normalizePath(name)
	if err != nil {
		return nil, err
	}
	return d.driver.Get(ctx, normalized)
}

func (d *Disk) Exists(ctx context.Context, name string) (bool, error) {
	normalized, err := normalizePath(name)
	if err != nil {
		return false, err
	}
	return d.driver.Exists(ctx, normalized)
}

func (d *Disk) Delete(ctx context.Context, name string) error {
	normalized, err := normalizePath(name)
	if err != nil {
		return err
	}
	return d.driver.Delete(ctx, normalized)
}

func (d *Disk) Stat(ctx context.Context, name string) (ObjectInfo, error) {
	normalized, err := normalizePath(name)
	if err != nil {
		return ObjectInfo{}, err
	}
	return d.driver.Stat(ctx, normalized)
}

// Read 读取整个文件，对应 Laravel Storage::get；大文件使用 ReadStream。
func (d *Disk) Read(ctx context.Context, name string) ([]byte, error) {
	object, err := d.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	defer object.Body.Close()
	return io.ReadAll(object.Body)
}

func (d *Disk) ReadStream(ctx context.Context, name string) (io.ReadCloser, error) {
	object, err := d.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	return object.Body, nil
}

func (d *Disk) Missing(ctx context.Context, name string) (bool, error) {
	exists, err := d.Exists(ctx, name)
	return !exists, err
}

func (d *Disk) DeleteFiles(ctx context.Context, names ...string) error {
	for _, name := range names {
		if err := d.Delete(ctx, name); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}

func (d *Disk) Size(ctx context.Context, name string) (int64, error) {
	info, err := d.Stat(ctx, name)
	return info.Size, err
}

func (d *Disk) MimeType(ctx context.Context, name string) (string, error) {
	info, err := d.Stat(ctx, name)
	return info.ContentType, err
}

func (d *Disk) LastModified(ctx context.Context, name string) (time.Time, error) {
	info, err := d.Stat(ctx, name)
	return info.LastModified, err
}

func (d *Disk) Files(ctx context.Context, directory string) ([]string, error) {
	return d.list(ctx, directory, false)
}

func (d *Disk) AllFiles(ctx context.Context, directory string) ([]string, error) {
	return d.list(ctx, directory, true)
}

func (d *Disk) list(ctx context.Context, directory string, recursive bool) ([]string, error) {
	driver, ok := d.driver.(ListDriver)
	if !ok {
		return nil, fmt.Errorf("storage list unsupported: disk %s", d.name)
	}
	if directory != "" {
		var err error
		directory, err = normalizePath(strings.Trim(directory, "/"))
		if err != nil {
			return nil, err
		}
	}
	files, err := driver.List(ctx, ListOptions{Directory: directory, Recursive: recursive})
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	return files, nil
}

func (d *Disk) Directories(ctx context.Context, directory string) ([]string, error) {
	return d.directories(ctx, directory, false)
}

func (d *Disk) AllDirectories(ctx context.Context, directory string) ([]string, error) {
	return d.directories(ctx, directory, true)
}

func (d *Disk) DeleteDirectory(ctx context.Context, directory string) error {
	directory, err := normalizePath(strings.Trim(directory, "/"))
	if err != nil {
		return err
	}
	if driver, ok := d.driver.(DeleteDirectoryDriver); ok {
		return driver.DeleteDirectory(ctx, directory)
	}
	files, err := d.AllFiles(ctx, directory)
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := d.Delete(ctx, file); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}

func (d *Disk) directories(ctx context.Context, directory string, recursive bool) ([]string, error) {
	files, err := d.AllFiles(ctx, directory)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	result := []string{}
	base := strings.Trim(directory, "/")
	for _, file := range files {
		relative := strings.TrimPrefix(file, base)
		relative = strings.TrimPrefix(relative, "/")
		parts := strings.Split(relative, "/")
		depth := len(parts) - 1
		if !recursive && depth > 0 {
			depth = 1
		}
		for level := 1; level <= depth; level++ {
			name := strings.Join(parts[:level], "/")
			if base != "" {
				name = base + "/" + name
			}
			if !seen[name] {
				seen[name] = true
				result = append(result, name)
			}
		}
	}
	slices.Sort(result)
	return result, nil
}

func (d *Disk) Copy(ctx context.Context, source, destination string) error {
	source, err := normalizePath(source)
	if err != nil {
		return err
	}
	destination, err = normalizePath(destination)
	if err != nil {
		return err
	}
	if source == destination {
		return fmt.Errorf("%w: %s", ErrAlreadyExists, destination)
	}
	if driver, ok := d.driver.(CopyDriver); ok {
		return driver.Copy(ctx, source, destination)
	}
	object, err := d.Get(ctx, source)
	if err != nil {
		return err
	}
	defer object.Body.Close()
	return d.Put(ctx, destination, object.Body, ContentType(object.Info.ContentType), ContentLength(object.Info.Size))
}

func (d *Disk) Move(ctx context.Context, source, destination string) error {
	if err := d.Copy(ctx, source, destination); err != nil {
		return err
	}
	return d.Delete(ctx, source)
}

func (d *Disk) Prepend(ctx context.Context, name, content string) error {
	return d.PrependWithSeparator(ctx, name, content, "")
}

func (d *Disk) PrependWithSeparator(ctx context.Context, name, content, separator string) error {
	data, err := d.Read(ctx, name)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if len(data) > 0 {
		content += separator
	}
	return d.putReplace(ctx, name, strings.NewReader(content+string(data)))
}

func (d *Disk) Append(ctx context.Context, name, content string) error {
	return d.AppendWithSeparator(ctx, name, content, "")
}

func (d *Disk) AppendWithSeparator(ctx context.Context, name, content, separator string) error {
	data, err := d.Read(ctx, name)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if len(data) > 0 {
		content = separator + content
	}
	return d.putReplace(ctx, name, strings.NewReader(string(data)+content))
}

func (d *Disk) PutFile(ctx context.Context, directory string, file *ghttp.UploadFile) (Ref, error) {
	if file == nil {
		return Ref{}, errors.New("storage: upload file is required")
	}
	name := strings.ToLower(grand.S(32) + gfile.Ext(file.Filename))
	return d.PutFileAs(ctx, directory, file, name)
}

func (d *Disk) PutFileAs(ctx context.Context, directory string, file *ghttp.UploadFile, name string) (Ref, error) {
	if file == nil {
		return Ref{}, errors.New("storage: upload file is required")
	}
	if directory != "" {
		name = strings.Trim(directory, "/") + "/" + name
	}
	ref, err := NewRef(d.name, name)
	if err != nil {
		return Ref{}, err
	}
	source, err := file.Open()
	if err != nil {
		return Ref{}, err
	}
	defer source.Close()
	if err := d.Put(ctx, ref.Path, source, ContentLength(file.Size)); err != nil {
		return Ref{}, err
	}
	return ref, nil
}

func (d *Disk) Ref(name string) (Ref, error) {
	return NewRef(d.name, name)
}

func (d *Disk) putReplace(ctx context.Context, name string, src io.Reader) error {
	normalized, err := normalizePath(name)
	if err != nil {
		return err
	}
	if driver, ok := d.driver.(ReplaceDriver); ok {
		return driver.Replace(ctx, normalized, src, newPutOptions())
	}
	return fmt.Errorf("storage replace unsupported: disk %s", d.name)
}

func (d *Disk) URL(ctx context.Context, name string) (string, error) {
	normalized, err := normalizePath(name)
	if err != nil {
		return "", err
	}
	driver, ok := d.driver.(PublicURLDriver)
	if !ok {
		return "", fmt.Errorf("%w: disk %s", ErrURLUnsupported, d.name)
	}
	return driver.URL(ctx, normalized)
}

func (d *Disk) TemporaryURL(ctx context.Context, name string, ttl time.Duration) (string, error) {
	normalized, err := normalizePath(name)
	if err != nil {
		return "", err
	}
	driver, ok := d.driver.(TemporaryURLDriver)
	if !ok {
		return "", fmt.Errorf("%w: disk %s", ErrTemporaryURLUnsupported, d.name)
	}
	if ttl <= 0 {
		ttl = d.urlTTL
	}
	if ttl > d.urlTTL {
		return "", fmt.Errorf("temporary URL ttl exceeds disk limit %s", d.urlTTL)
	}
	return driver.TemporaryURL(ctx, normalized, ttl)
}

type manager struct {
	defaultName string
	mu          sync.RWMutex
	disks       map[string]cachedDisk
}

type cachedDisk struct {
	fingerprint [32]byte
	disk        *Disk
}

var (
	managerMu      sync.RWMutex
	defaultManager = &manager{defaultName: "local", disks: map[string]cachedDisk{}}
)

func (m *manager) Disk(ctx context.Context, name string) (*Disk, error) {
	config, err := loadDiskConfig(ctx, name)
	if err != nil {
		return nil, err
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%#v", config)))
	m.mu.RLock()
	cached, ok := m.disks[name]
	m.mu.RUnlock()
	if ok && cached.fingerprint == fingerprint {
		return cached.disk, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if cached, ok := m.disks[name]; ok && cached.fingerprint == fingerprint {
		return cached.disk, nil
	}
	driver, err := newDriver(ctx, config)
	if err != nil {
		return nil, err
	}
	disk := &Disk{name: name, driver: driver, urlTTL: config.SignedURLTTL}
	m.disks[name] = cachedDisk{fingerprint: fingerprint, disk: disk}
	return disk, nil
}

// UseManagerForTest 替换磁盘管理器，仅供测试隔离配置和客户端。
func UseManagerForTest(defaultName string) func() {
	managerMu.Lock()
	previous := defaultManager
	defaultManager = &manager{defaultName: defaultName, disks: map[string]cachedDisk{}}
	managerMu.Unlock()
	return func() {
		managerMu.Lock()
		defaultManager = previous
		managerMu.Unlock()
	}
}
