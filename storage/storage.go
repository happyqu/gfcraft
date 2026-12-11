// Package storage 提供基于逻辑磁盘的可扩展文件存取能力。
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
)

type FileView struct {
	Ref string `json:"ref"`
	URL string `json:"url"`
}

func View(ctx context.Context, value string) (*FileView, error) {
	if value == "" {
		return nil, nil
	}
	url, err := ResolveURL(ctx, value)
	if err != nil {
		return nil, err
	}
	return &FileView{Ref: value, URL: url}, nil
}

func Put(ctx context.Context, name string, src io.Reader, opts ...PutOption) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.Put(ctx, name, src, opts...)
}

func Get(ctx context.Context, name string) (*Object, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.Get(ctx, name)
}

func Read(ctx context.Context, name string) ([]byte, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.Read(ctx, name)
}

func ReadStream(ctx context.Context, name string) (io.ReadCloser, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.ReadStream(ctx, name)
}

func PutJSON(ctx context.Context, name string, value any) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.PutJSON(ctx, name, value)
}

func PutFile(ctx context.Context, directory string, file *ghttp.UploadFile) (Ref, error) {
	disk, err := Default(ctx)
	if err != nil {
		return Ref{}, err
	}
	return disk.PutFile(ctx, directory, file)
}

func PutFileAs(ctx context.Context, directory string, file *ghttp.UploadFile, name string) (Ref, error) {
	disk, err := Default(ctx)
	if err != nil {
		return Ref{}, err
	}
	return disk.PutFileAs(ctx, directory, file, name)
}

func Exists(ctx context.Context, name string) (bool, error) {
	disk, err := Default(ctx)
	if err != nil {
		return false, err
	}
	return disk.Exists(ctx, name)
}

func Delete(ctx context.Context, name string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.Delete(ctx, name)
}

func DeleteFiles(ctx context.Context, names ...string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.DeleteFiles(ctx, names...)
}

func Missing(ctx context.Context, name string) (bool, error) {
	disk, err := Default(ctx)
	if err != nil {
		return false, err
	}
	return disk.Missing(ctx, name)
}

func Size(ctx context.Context, name string) (int64, error) {
	disk, err := Default(ctx)
	if err != nil {
		return 0, err
	}
	return disk.Size(ctx, name)
}

func MimeType(ctx context.Context, name string) (string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return "", err
	}
	return disk.MimeType(ctx, name)
}

func LastModified(ctx context.Context, name string) (time.Time, error) {
	disk, err := Default(ctx)
	if err != nil {
		return time.Time{}, err
	}
	return disk.LastModified(ctx, name)
}

func Files(ctx context.Context, directory string) ([]string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.Files(ctx, directory)
}

func AllFiles(ctx context.Context, directory string) ([]string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.AllFiles(ctx, directory)
}

func Directories(ctx context.Context, directory string) ([]string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.Directories(ctx, directory)
}

func AllDirectories(ctx context.Context, directory string) ([]string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return nil, err
	}
	return disk.AllDirectories(ctx, directory)
}

func DeleteDirectory(ctx context.Context, directory string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.DeleteDirectory(ctx, directory)
}

func Copy(ctx context.Context, source, destination string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.Copy(ctx, source, destination)
}

func Move(ctx context.Context, source, destination string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.Move(ctx, source, destination)
}

func Prepend(ctx context.Context, name, content string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.Prepend(ctx, name, content)
}

func Append(ctx context.Context, name, content string) error {
	disk, err := Default(ctx)
	if err != nil {
		return err
	}
	return disk.Append(ctx, name, content)
}

func Stat(ctx context.Context, name string) (ObjectInfo, error) {
	disk, err := Default(ctx)
	if err != nil {
		return ObjectInfo{}, err
	}
	return disk.Stat(ctx, name)
}

func URL(ctx context.Context, name string) (string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return "", err
	}
	return disk.URL(ctx, name)
}

func TemporaryURL(ctx context.Context, name string, ttl time.Duration) (string, error) {
	disk, err := Default(ctx)
	if err != nil {
		return "", err
	}
	return disk.TemporaryURL(ctx, name, ttl)
}

// ResolveURL 按磁盘能力生成公开或限时签名 URL。未指定磁盘的相对路径和站点相对路径使用默认磁盘。
func ResolveURL(ctx context.Context, value string) (string, error) {
	if value == "" || strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return value, nil
	}
	ref, refErr := ParseRef(value)
	path := ref.Path
	var (
		disk *Disk
		err  error
	)
	if refErr == nil {
		disk, err = DiskFor(ctx, ref.Disk)
	} else {
		if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
			value = value[1:]
		}
		path, err = NormalizePath(value)
		if err != nil {
			return "", refErr
		}
		disk, err = Default(ctx)
	}
	if err != nil {
		return "", err
	}
	url, err := disk.URL(ctx, path)
	if err == nil {
		return url, nil
	}
	if !errors.Is(err, ErrURLUnsupported) {
		return "", err
	}
	url, temporaryErr := disk.TemporaryURL(ctx, path, 0)
	if temporaryErr != nil {
		return "", fmt.Errorf("resolve file URL: %w", temporaryErr)
	}
	return url, nil
}

func ResolveDiskURL(ctx context.Context, diskName, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	disk, err := DiskFor(ctx, diskName)
	if err != nil {
		return "", err
	}
	url, err := disk.URL(ctx, value)
	if err == nil {
		return url, nil
	}
	if !errors.Is(err, ErrURLUnsupported) {
		return "", err
	}
	return disk.TemporaryURL(ctx, value, 0)
}
