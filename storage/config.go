package storage

import (
	"context"
	"fmt"
	"net/url"
	"strings"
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

type OSSDirectCredentials struct {
	AccessID      string
	Secret        string
	SecurityToken string
	Bucket        string
	UploadURL     string
	CallbackURL   string
}

func DiskConfigFor(ctx context.Context, name string) (DiskConfig, error) {
	return loadDiskConfig(ctx, name)
}

func OSSCredentials(config DiskConfig) (OSSDirectCredentials, error) {
	if config.Driver != "oss" {
		return OSSDirectCredentials{}, fmt.Errorf("storage driver %s is not oss", config.Driver)
	}
	credentials := OSSDirectCredentials{
		AccessID:      configString(config, "accessKeyID"),
		Secret:        configString(config, "accessKeySecret"),
		SecurityToken: configString(config, "securityToken"),
		Bucket:        configString(config, "bucket"),
		CallbackURL:   configString(config, "callbackURL"),
	}
	uploadURL, err := ossUploadURL(configString(config, "endpoint"), configString(config, "bucket"))
	if err != nil {
		return OSSDirectCredentials{}, err
	}
	credentials.UploadURL = uploadURL
	if credentials.AccessID == "" || credentials.Secret == "" || credentials.CallbackURL == "" {
		return OSSDirectCredentials{}, fmt.Errorf("oss direct upload credentials or callback URL is incomplete")
	}
	return credentials, nil
}

func ossUploadURL(endpoint, bucket string) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || bucket == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("oss endpoint or bucket is invalid")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" || strings.Trim(parsed.Path, "/") != "" {
		return "", fmt.Errorf("oss endpoint must not contain a path, query or fragment")
	}
	parsed.Host = bucket + "." + parsed.Host
	return strings.TrimRight(parsed.String(), "/"), nil
}

func Environment(ctx context.Context) string {
	value, _ := configValue(ctx, "app.env", "prod")
	return value.String()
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

func configString(config DiskConfig, key string) string {
	value, _ := config.Options[key].(string)
	return value
}
