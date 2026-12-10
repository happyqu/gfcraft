package storage

import (
	"fmt"
	"strings"
)

// Ref 是数据库、JSON、缓存和内部业务统一使用的完整文件引用。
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

func ParseRef(value string) (Ref, error) {
	disk, name, found := strings.Cut(value, "://")
	if !found || strings.EqualFold(disk, "http") || strings.EqualFold(disk, "https") || strings.EqualFold(disk, "data") || strings.EqualFold(disk, "blob") {
		return Ref{}, fmt.Errorf("%w: %q", ErrInvalidRef, value)
	}
	return NewRef(disk, name)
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
