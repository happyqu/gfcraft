package storage

import (
	"context"
	"fmt"
	"strings"
)

// Ref 表示磁盘和路径的完整内存引用；数据库格式由 FormatRef 决定。
type Ref struct {
	Disk string
	Path string
}

func NewRef(disk, name string) (Ref, error) {
	if !diskNamePattern.MatchString(disk) {
		return Ref{}, fmt.Errorf("%w: disk %q", ErrInvalidRef, disk)
	}
	normalized, err := normalizePath(name)
	if err != nil {
		return Ref{}, fmt.Errorf("%w: %v", ErrInvalidRef, err)
	}
	return Ref{Disk: disk, Path: normalized}, nil
}

// ParseRef 使用当前全局配置解析完整磁盘引用。
func ParseRef(value string) (Ref, error) {
	return ParseRefWithContext(context.Background(), value)
}

// ParseRefWithContext 在启用 diskRef 时解析完整磁盘引用。
func ParseRefWithContext(ctx context.Context, value string) (Ref, error) {
	enabled, err := diskRefEnabled(ctx)
	if err != nil {
		return Ref{}, err
	}
	if !enabled {
		return Ref{}, fmt.Errorf("%w: disk:// references are disabled", ErrInvalidRef)
	}
	return parseRefSyntax(value)
}

func parseRefSyntax(value string) (Ref, error) {
	disk, name, found := strings.Cut(value, "://")
	if !found || strings.EqualFold(disk, "http") || strings.EqualFold(disk, "https") || strings.EqualFold(disk, "data") || strings.EqualFold(disk, "blob") {
		return Ref{}, fmt.Errorf("%w: %q", ErrInvalidRef, value)
	}
	return NewRef(disk, name)
}

// ParseStoredRef 解析数据库中的存储值，并兼容切换 diskRef 前保存的完整磁盘引用。
func ParseStoredRef(ctx context.Context, value, disk string) (Ref, error) {
	if strings.Contains(value, "://") {
		return parseRefSyntax(value)
	}
	normalized, err := NormalizePath(value)
	if err != nil {
		return Ref{}, fmt.Errorf("%w: %v", ErrInvalidRef, err)
	}
	return NewRef(disk, normalized)
}

// FormatRef 按 diskRef 配置生成数据库中的存储值。关闭开关时只返回相对路径。
func FormatRef(ctx context.Context, ref Ref) (string, error) {
	if ref.Empty() {
		return "", nil
	}
	ref, err := NewRef(ref.Disk, ref.Path)
	if err != nil {
		return "", err
	}
	enabled, err := diskRefEnabled(ctx)
	if err != nil {
		return "", err
	}
	if enabled {
		return ref.String(), nil
	}
	return ref.Path, nil
}

func IsRef(value string) bool {
	_, err := ParseRef(value)
	return err == nil
}

func (r Ref) String() string {
	if r.Empty() {
		return ""
	}
	return r.Disk + "://" + r.Path
}

func (r Ref) Empty() bool {
	return r.Disk == "" && r.Path == ""
}

func trimRootRelativePath(value string) string {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return value[1:]
	}
	return value
}
