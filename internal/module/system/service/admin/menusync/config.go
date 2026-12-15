package menusync

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/encoding/gyaml"

	builtinmenu "github.com/happyqu/gfcraft/manifest/menu"
	"github.com/happyqu/gfcraft/utils/exception"
)

const defaultIndexPath = "manifest/menu/menu.yaml"

type IndexConfig struct {
	Modules []*ModuleRef `yaml:"modules"`
}

type ModuleRef struct {
	Key     string `yaml:"key"`
	File    string `yaml:"file"`
	Order   int    `yaml:"order"`
	Enabled *bool  `yaml:"enabled"`
}

type ModuleConfig struct {
	Key     string        `yaml:"key"`
	Title   string        `yaml:"title"`
	Icon    string        `yaml:"icon"`
	Order   int           `yaml:"order"`
	Enabled *bool         `yaml:"enabled"`
	Pages   []*PageConfig `yaml:"pages"`
}

type PageConfig struct {
	Key       string        `yaml:"key"`
	Title     string        `yaml:"title"`
	Icon      string        `yaml:"icon"`
	Type      string        `yaml:"type"`
	Table     string        `yaml:"table"`
	Path      string        `yaml:"path"`
	Component string        `yaml:"component"`
	Perms     string        `yaml:"perms"`
	Order     int           `yaml:"order"`
	Enabled   *bool         `yaml:"enabled"`
	Children  []*PageConfig `yaml:"children"`
}

type Config struct {
	Modules []*ModuleConfig
}

type Options struct {
	Module string
	DryRun bool
}

func Load(ctx context.Context) (*Config, error) {
	return LoadWithOptions(ctx, Options{})
}

func LoadWithOptions(ctx context.Context, options Options) (*Config, error) {
	options.Module = strings.TrimSpace(options.Module)
	config := &Config{}
	// 系统菜单跟随框架版本发布，不从业务项目读取或覆盖。
	if options.Module == "" || options.Module == "system" {
		var system ModuleConfig
		if err := gyaml.DecodeTo(builtinmenu.System, &system); err != nil {
			return nil, exception.Wrap(err, "解析内置系统菜单失败")
		}
		system.Order = 10
		config.Modules = append(config.Modules, &system)
	}
	if options.Module != "system" {
		indexPath, err := resolveIndexPath()
		if err != nil {
			return nil, err
		}
		if indexPath != "" {
			index, err := readYAML[IndexConfig](indexPath)
			if err != nil {
				return nil, err
			}
			baseDir := filepath.Dir(indexPath)
			for _, ref := range index.Modules {
				if ref == nil {
					return nil, exception.Error("菜单模块引用不能为空")
				}
				key := strings.TrimSpace(ref.Key)
				if key == "system" {
					return nil, exception.Error("system 菜单由 GFCraft 内置，业务菜单不能重复注册")
				}
				if options.Module != "" && key != options.Module {
					continue
				}
				file := strings.TrimSpace(ref.File)
				if file == "" {
					return nil, exception.Errorf("菜单模块 %s 的 file 不能为空", ref.Key)
				}
				modulePath := file
				if !filepath.IsAbs(modulePath) {
					modulePath = filepath.Join(baseDir, filepath.FromSlash(file))
				}
				module, err := readYAML[ModuleConfig](modulePath)
				if err != nil {
					return nil, err
				}
				module.Key = strings.TrimSpace(module.Key)
				if module.Key == "" {
					module.Key = key
				} else if key != "" && module.Key != key {
					return nil, exception.Errorf("菜单模块索引 key %s 与文件 key %s 不一致", key, module.Key)
				}
				if module.Key == "system" {
					return nil, exception.Error("system 菜单由 GFCraft 内置，业务菜单不能重复注册")
				}
				if ref.Order > 0 {
					module.Order = ref.Order
				}
				if ref.Enabled != nil {
					module.Enabled = ref.Enabled
				}
				config.Modules = append(config.Modules, module)
			}
		}
	}
	if options.Module != "" && len(config.Modules) == 0 {
		return nil, exception.Errorf("菜单模块不存在: %s", options.Module)
	}
	if err := Validate(ctx, config); err != nil {
		return nil, err
	}
	return config, nil
}

func readYAML[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, exception.Wrapf(err, "读取菜单配置失败: %s", path)
	}

	var value T
	if err := gyaml.DecodeTo(data, &value); err != nil {
		return nil, exception.Wrapf(err, "解析菜单配置失败: %s", path)
	}
	return &value, nil
}

func resolveIndexPath() (string, error) {
	candidates := []string{
		defaultIndexPath,
		filepath.Join("server", "manifest", "menu", "menu.yaml"),
		filepath.Join("..", "server", "manifest", "menu", "menu.yaml"),
	}
	for _, candidate := range candidates {
		path := filepath.Clean(candidate)
		if _, err := os.Stat(path); err == nil {
			return filepath.Abs(path)
		} else if !os.IsNotExist(err) {
			return "", exception.Wrapf(err, "检查业务菜单配置失败: %s", path)
		}
	}
	// 没有业务菜单时，仍可使用内置系统菜单。
	return "", nil
}

func enabledValue(enabled *bool) bool {
	return enabled == nil || *enabled
}
