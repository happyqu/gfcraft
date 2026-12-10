package source

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	DefaultMaxPageSize    = 500
	DefaultMaxOptionLimit = 1000
	DefaultMaxExportRows  = 10000
)

// ConfiguredLimit 读取正整数配置，缺失或非法时使用回退值。
func ConfiguredLimit(ctx context.Context, key string, fallback int) int {
	limit := g.Cfg().MustGet(ctx, key, fallback).Int()
	if limit <= 0 {
		return fallback
	}
	return limit
}

// BoundedLimit 将客户端上限收敛到服务端允许的区间。
func BoundedLimit(value, fallback, maximum int) int {
	if value <= 0 {
		value = fallback
	}
	if value > maximum {
		return maximum
	}
	return value
}
