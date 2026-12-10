package storage

import (
	"context"
	"io"
	"time"
)

type Driver interface {
	Put(ctx context.Context, name string, src io.Reader, opts PutOptions) error
	Get(ctx context.Context, name string) (*Object, error)
	Exists(ctx context.Context, name string) (bool, error)
	Delete(ctx context.Context, name string) error
	Stat(ctx context.Context, name string) (ObjectInfo, error)
}

type ListOptions struct {
	Directory string
	Recursive bool
}

type ListDriver interface {
	List(ctx context.Context, opts ListOptions) ([]string, error)
}

type CopyDriver interface {
	Copy(ctx context.Context, source, destination string) error
}

type DeleteDirectoryDriver interface {
	DeleteDirectory(ctx context.Context, directory string) error
}

type ReplaceDriver interface {
	Replace(ctx context.Context, name string, src io.Reader, opts PutOptions) error
}

type PublicURLDriver interface {
	URL(ctx context.Context, name string) (string, error)
}

type TemporaryURLDriver interface {
	TemporaryURL(ctx context.Context, name string, ttl time.Duration) (string, error)
}

type Object struct {
	Body io.ReadCloser
	Info ObjectInfo
}

type ObjectInfo struct {
	Name         string
	Size         int64
	ContentType  string
	ETag         string
	LastModified time.Time
}

type PutOptions struct {
	ContentType   string
	CacheControl  string
	ContentLength int64
}

type PutOption func(*PutOptions)

func ContentType(value string) PutOption {
	return func(options *PutOptions) { options.ContentType = value }
}

func CacheControl(value string) PutOption {
	return func(options *PutOptions) { options.CacheControl = value }
}

func ContentLength(value int64) PutOption {
	return func(options *PutOptions) { options.ContentLength = value }
}

func newPutOptions(opts ...PutOption) PutOptions {
	options := PutOptions{ContentLength: -1}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	return options
}
