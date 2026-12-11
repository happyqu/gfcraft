package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type DiskConfig struct {
	Driver        string
	Root          string
	Prefix        string
	PublicBaseURL string
	SignedURLTTL  time.Duration
	Options       map[string]any
}

func DiskConfigFor(ctx context.Context, name string) (DiskConfig, error) {
	return loadDiskConfig(ctx, name)
}

func Environment(ctx context.Context) string {
	value, _ := configValue(ctx, "app.env", "prod")
	return value.String()
}

func diskRefEnabled(ctx context.Context) (bool, error) {
	value, err := configValue(ctx, "storage.diskRef.enabled", false)
	if err != nil {
		return false, err
	}
	return value.Bool(), nil
}

func loadDiskConfig(ctx context.Context, name string) (DiskConfig, error) {
	if !diskNamePattern.MatchString(name) {
		return DiskConfig{}, fmt.Errorf("%w: %s", ErrDiskNotFound, name)
	}
	base := "storage.disks." + name
	value, err := configValue(ctx, base, map[string]any{})
	if err != nil {
		return DiskConfig{}, err
	}
	options := value.Map()
	driver := gvar.New(options["driver"]).String()
	if name == "local" && driver == "" {
		driver = "local"
	}
	if driver == "" {
		return DiskConfig{}, fmt.Errorf("%w: %s", ErrDiskNotFound, name)
	}
	prefix, err := normalizePrefix(gvar.New(options["prefix"]).String())
	if err != nil {
		return DiskConfig{}, fmt.Errorf("storage disk %s prefix: %w", name, err)
	}
	ttl := 15 * time.Minute
	if raw, ok := options["signedURLTTL"]; ok {
		ttl = gvar.New(raw).Duration()
	}
	if ttl <= 0 || ttl > 24*time.Hour {
		return DiskConfig{}, fmt.Errorf("storage disk %s signedURLTTL must be between 0 and 24h", name)
	}
	return DiskConfig{
		Driver:        driver,
		Root:          gvar.New(options["root"]).String(),
		Prefix:        prefix,
		PublicBaseURL: gvar.New(options["publicBaseURL"]).String(),
		SignedURLTTL:  ttl,
		Options:       options,
	}, nil
}

func configValue(ctx context.Context, key string, fallback any) (*gvar.Var, error) {
	value, err := g.Cfg().Get(ctx, key)
	if err != nil {
		if gerror.Code(err) == gcode.CodeNotFound {
			return gvar.New(fallback), nil
		}
		return nil, err
	}
	if value == nil {
		return gvar.New(fallback), nil
	}
	return value, nil
}
