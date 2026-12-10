package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type localDriver struct {
	root          string
	prefix        string
	publicBaseURL string
}

func init() {
	Register("local", func(ctx context.Context, config DiskConfig) (Driver, error) {
		root := config.Root
		if root == "" {
			root = "resource/public"
		}
		absolute, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(absolute, 0755); err != nil {
			return nil, err
		}
		return &localDriver{root: absolute, prefix: config.Prefix, publicBaseURL: strings.TrimRight(config.PublicBaseURL, "/")}, nil
	})
}

// Open the logical disk as a separate root. Per-operation handles also avoid
// leaking descriptors when a cached disk is replaced after a config change.
func (d *localDriver) openRoot(create bool) (*os.Root, error) {
	root, err := os.OpenRoot(d.root)
	if err != nil {
		return nil, err
	}
	if d.prefix == "" {
		return root, nil
	}
	defer root.Close()
	prefix := filepath.FromSlash(d.prefix)
	if create {
		if err := root.MkdirAll(prefix, 0755); err != nil {
			return nil, err
		}
	}
	return root.OpenRoot(prefix)
}

func (d *localDriver) Put(ctx context.Context, name string, src io.Reader, opts PutOptions) error {
	return d.write(ctx, name, src, false)
}

func (d *localDriver) Replace(ctx context.Context, name string, src io.Reader, opts PutOptions) error {
	return d.write(ctx, name, src, true)
}

func (d *localDriver) write(ctx context.Context, name string, src io.Reader, replace bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := NormalizePath(name); err != nil {
		return err
	}
	root, err := d.openRoot(true)
	if err != nil {
		return localError(name, err)
	}
	defer root.Close()
	filename := filepath.FromSlash(name)
	parent := filepath.Dir(filename)
	if err := root.MkdirAll(parent, 0755); err != nil {
		return localError(name, err)
	}
	// Keep the temporary and destination names relative to the same open
	// directory, including the final atomic publication.
	dir, err := root.OpenRoot(parent)
	if err != nil {
		return localError(name, err)
	}
	defer dir.Close()
	temporaryName := ".storage-" + rand.Text()
	temporary, err := dir.OpenFile(temporaryName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(temporaryName)
	defer temporary.Close()
	if _, err := copyWithContext(ctx, temporary, src); err != nil {
		return err
	}
	// Local is a public disk served by a separate web-server process.
	if err := temporary.Chmod(0644); err != nil {
		return err
	}
	if err := temporary.Sync(); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	target := filepath.Base(filename)
	if replace {
		return localError(name, dir.Rename(temporaryName, target))
	}
	if err := dir.Link(temporaryName, target); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%w: %s", ErrAlreadyExists, name)
		}
		return localError(name, err)
	}
	return nil
}

func (d *localDriver) List(ctx context.Context, opts ListOptions) ([]string, error) {
	root, err := d.openRoot(false)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, localError(opts.Directory, err)
	}
	defer root.Close()
	if opts.Directory != "" {
		if _, err := NormalizePath(opts.Directory); err != nil {
			return nil, err
		}
		dir, err := root.OpenRoot(filepath.FromSlash(opts.Directory))
		if errors.Is(err, fs.ErrNotExist) {
			return []string{}, nil
		}
		if err != nil {
			return nil, localError(opts.Directory, err)
		}
		defer dir.Close()
		root = dir
	}
	files := []string{}
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			if !opts.Recursive && name != "." {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), ".storage-") {
			return nil
		}
		name = joinObjectName(opts.Directory, name)
		if _, err := NormalizePath(name); err == nil {
			files = append(files, name)
		}
		return nil
	})
	return files, localError(opts.Directory, err)
}

func (d *localDriver) DeleteDirectory(ctx context.Context, directory string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name, err := normalizePath(strings.Trim(directory, "/"))
	if err != nil {
		return err
	}
	root, err := d.openRoot(false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return localError(name, err)
	}
	defer root.Close()
	filename := filepath.FromSlash(name)
	info, err := root.Lstat(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return localError(name, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: not a directory", ErrInvalidPath)
	}
	// RemoveAll removes symlinks rather than their targets, and cannot escape
	// the open root even if a path component is replaced concurrently.
	return localError(name, root.RemoveAll(filename))
}

func (d *localDriver) Get(ctx context.Context, name string) (*Object, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := d.openRoot(false)
	if err != nil {
		return nil, localError(name, err)
	}
	defer root.Close()
	filename := filepath.FromSlash(name)
	info, err := root.Stat(filename)
	if err != nil {
		return nil, localError(name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: not a regular file", ErrInvalidPath)
	}
	file, err := root.Open(filename)
	if err != nil {
		return nil, localError(name, err)
	}
	info, err = file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("%w: not a regular file", ErrInvalidPath)
	}
	return &Object{Body: file, Info: localObjectInfo(name, info)}, nil
}

func (d *localDriver) Exists(ctx context.Context, name string) (bool, error) {
	_, err := d.Stat(ctx, name)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (d *localDriver) Delete(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := d.openRoot(false)
	if err != nil {
		return localError(name, err)
	}
	defer root.Close()
	filename := filepath.FromSlash(name)
	info, err := root.Lstat(filename)
	if err != nil {
		return localError(name, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: not a regular file", ErrInvalidPath)
	}
	return localError(name, root.Remove(filename))
}

func (d *localDriver) Stat(ctx context.Context, name string) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, err
	}
	root, err := d.openRoot(false)
	if err != nil {
		return ObjectInfo{}, localError(name, err)
	}
	defer root.Close()
	info, err := root.Stat(filepath.FromSlash(name))
	if err != nil {
		return ObjectInfo{}, localError(name, err)
	}
	if !info.Mode().IsRegular() {
		return ObjectInfo{}, fmt.Errorf("%w: not a regular file", ErrInvalidPath)
	}
	return localObjectInfo(name, info), nil
}

func localObjectInfo(name string, info fs.FileInfo) ObjectInfo {
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return ObjectInfo{Name: name, Size: info.Size(), ContentType: contentType, LastModified: info.ModTime()}
}

func (d *localDriver) URL(ctx context.Context, name string) (string, error) {
	return publicURL(d.publicBaseURL, d.prefix, name), nil
}

func localError(name string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	// os.Root reports an escaping path as a PathError or LinkError; Go does
	// not expose the underlying traversal sentinel.
	if err != nil && strings.Contains(err.Error(), "path escapes from parent") {
		return fmt.Errorf("%w: %s: %w", ErrInvalidPath, name, err)
	}
	return err
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, &contextReader{ctx: ctx, reader: src})
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextReader) Read(buffer []byte) (int, error) {
	select {
	case <-r.ctx.Done():
		return 0, r.ctx.Err()
	default:
		return r.reader.Read(buffer)
	}
}

func joinObjectName(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "/" + name
}

func publicURL(baseURL, prefix, name string) string {
	return strings.TrimRight(baseURL, "/") + "/" + strings.ReplaceAll(url.PathEscape(joinObjectName(prefix, name)), "%2F", "/")
}
