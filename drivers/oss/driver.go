// Package oss 提供业务可选的阿里云 OSS 存储驱动；导入本包不会自动注册。
package oss

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	aliyun "github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/happyqu/gfcraft/storage"
)

type driver struct {
	bucket        *aliyun.Bucket
	prefix        string
	publicBaseURL string
}

// Register 在业务应用启动前显式注册 OSS 驱动。
func Register() {
	storage.Register("oss", New)
}

// New 根据业务提供的磁盘配置创建 OSS 驱动，可用于自定义驱动名称。
func New(ctx context.Context, config storage.DiskConfig) (storage.Driver, error) {
	for _, key := range []string{"endpoint", "accessKeyID", "accessKeySecret", "bucket"} {
		if configString(config, key) == "" {
			return nil, fmt.Errorf("oss %s is required", key)
		}
	}
	options := []aliyun.ClientOption{aliyun.SecurityToken(configString(config, "securityToken"))}
	client, err := aliyun.New(configString(config, "endpoint"), configString(config, "accessKeyID"), configString(config, "accessKeySecret"), options...)
	if err != nil {
		return nil, err
	}
	bucket, err := client.Bucket(configString(config, "bucket"))
	if err != nil {
		return nil, err
	}
	return &driver{bucket: bucket, prefix: config.Prefix, publicBaseURL: config.PublicBaseURL}, nil
}

var (
	_ storage.Driver            = (*driver)(nil)
	_ storage.ReplaceDriver     = (*driver)(nil)
	_ storage.CopyDriver        = (*driver)(nil)
	_ storage.ListDriver        = (*driver)(nil)
	_ storage.PublicURLDriver   = (*driver)(nil)
	_ storage.TemporaryURLDriver = (*driver)(nil)
)

func (d *driver) key(name string) string { return join(d.prefix, name) }

func (d *driver) Put(ctx context.Context, name string, src io.Reader, opts storage.PutOptions) error {
	return d.put(ctx, name, src, opts, false)
}

func (d *driver) Replace(ctx context.Context, name string, src io.Reader, opts storage.PutOptions) error {
	return d.put(ctx, name, src, opts, true)
}

func (d *driver) put(ctx context.Context, name string, src io.Reader, opts storage.PutOptions, replace bool) error {
	options := []aliyun.Option{aliyun.WithContext(ctx)}
	if !replace {
		options = append(options, aliyun.ForbidOverWrite(true))
	}
	if opts.ContentType != "" {
		options = append(options, aliyun.ContentType(opts.ContentType))
	}
	if opts.CacheControl != "" {
		options = append(options, aliyun.CacheControl(opts.CacheControl))
	}
	if opts.ContentLength >= 0 {
		options = append(options, aliyun.ContentLength(opts.ContentLength))
	}
	return d.wrap(name, d.bucket.PutObject(d.key(name), src, options...))
}

func (d *driver) Get(ctx context.Context, name string) (*storage.Object, error) {
	var header http.Header
	body, err := d.bucket.GetObject(d.key(name), aliyun.WithContext(ctx), aliyun.GetResponseHeader(&header))
	if err != nil {
		return nil, d.wrap(name, err)
	}
	return &storage.Object{Body: body, Info: objectInfo(name, header)}, nil
}

func (d *driver) Exists(ctx context.Context, name string) (bool, error) {
	exists, err := d.bucket.IsObjectExist(d.key(name), aliyun.WithContext(ctx))
	return exists, d.wrap(name, err)
}

func (d *driver) Delete(ctx context.Context, name string) error {
	return d.wrap(name, d.bucket.DeleteObject(d.key(name), aliyun.WithContext(ctx)))
}

func (d *driver) Stat(ctx context.Context, name string) (storage.ObjectInfo, error) {
	header, err := d.bucket.GetObjectDetailedMeta(d.key(name), aliyun.WithContext(ctx))
	if err != nil {
		return storage.ObjectInfo{}, d.wrap(name, err)
	}
	return objectInfo(name, header), nil
}

func objectInfo(name string, header http.Header) storage.ObjectInfo {
	size, err := strconv.ParseInt(header.Get("Content-Length"), 10, 64)
	if err != nil {
		size = -1
	}
	modified, _ := http.ParseTime(header.Get("Last-Modified"))
	return storage.ObjectInfo{Name: name, Size: size, ContentType: header.Get("Content-Type"), ETag: header.Get("ETag"), LastModified: modified}
}

func (d *driver) Copy(ctx context.Context, source, destination string) error {
	if source == destination {
		return storage.ErrAlreadyExists
	}
	_, err := d.bucket.CopyObject(d.key(source), d.key(destination), aliyun.WithContext(ctx), aliyun.ForbidOverWrite(true))
	return d.wrap(destination, err)
}

func (d *driver) URL(ctx context.Context, name string) (string, error) {
	if d.publicBaseURL == "" {
		return "", storage.ErrURLUnsupported
	}
	return strings.TrimRight(d.publicBaseURL, "/") + "/" + escapePath(d.key(name)), nil
}

func (d *driver) TemporaryURL(ctx context.Context, name string, ttl time.Duration) (string, error) {
	return d.bucket.SignURL(d.key(name), aliyun.HTTPGet, int64(ttl/time.Second))
}

func (d *driver) List(ctx context.Context, opts storage.ListOptions) ([]string, error) {
	prefix := join(d.prefix, opts.Directory)
	if prefix != "" {
		prefix += "/"
	}
	marker := ""
	files := []string{}
	for {
		options := []aliyun.Option{aliyun.Prefix(prefix), aliyun.Marker(marker), aliyun.MaxKeys(1000), aliyun.WithContext(ctx)}
		if !opts.Recursive {
			options = append(options, aliyun.Delimiter("/"))
		}
		result, err := d.bucket.ListObjects(options...)
		if err != nil {
			return nil, err
		}
		for _, object := range result.Objects {
			name := strings.TrimPrefix(object.Key, d.prefix)
			name = strings.TrimPrefix(name, "/")
			if _, err := storage.NormalizePath(name); err == nil {
				files = append(files, name)
			}
		}
		if !result.IsTruncated {
			break
		}
		if result.NextMarker == "" || result.NextMarker == marker {
			return nil, errors.New("oss list returned an invalid next marker")
		}
		marker = result.NextMarker
	}
	return files, nil
}

func (d *driver) wrap(name string, err error) error {
	if err == nil {
		return nil
	}
	var serviceError aliyun.ServiceError
	if errors.As(err, &serviceError) {
		switch serviceError.StatusCode {
		case http.StatusNotFound:
			if serviceError.Code != "NoSuchBucket" {
				return fmt.Errorf("%w: %s: %w", storage.ErrNotFound, name, err)
			}
		case http.StatusConflict:
			if serviceError.Code == "FileAlreadyExists" || serviceError.Code == "ObjectAlreadyExists" {
				return fmt.Errorf("%w: %s: %w", storage.ErrAlreadyExists, name, err)
			}
		}
	}
	return err
}

func configString(config storage.DiskConfig, key string) string {
	value, _ := config.Options[key].(string)
	return value
}

func join(prefix, name string) string {
	prefix = strings.Trim(prefix, "/")
	name = strings.Trim(name, "/")
	if prefix == "" {
		return name
	}
	if name == "" {
		return prefix
	}
	return prefix + "/" + name
}

func escapePath(value string) string {
	return strings.ReplaceAll(url.PathEscape(value), "%2F", "/")
}
