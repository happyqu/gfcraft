// Package config loads application settings and configures sessions and timezones.
package config

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"gopkg.in/yaml.v3"
)

type Options struct {
	Env  string
	File string
}

// Parse removes global options so they work before and after every subcommand.
// args excludes the executable name. Other command options are passed through.
func Parse(args []string, getenv func(string) string) (Options, []string, error) {
	options := Options{Env: getenv("APP_ENV"), File: strings.TrimSpace(getenv("APP_CONFIG"))}
	remaining := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			remaining = append(remaining, args[i:]...)
			break
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if name != "--env" && name != "--config" {
			remaining = append(remaining, arg)
			continue
		}
		if !hasValue {
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return Options{}, nil, fmt.Errorf("%s requires a value", name)
			}
			i++
			value = args[i]
		}
		if strings.TrimSpace(value) == "" {
			return Options{}, nil, fmt.Errorf("%s requires a value", name)
		}
		if name == "--env" {
			options.Env = value
		} else {
			options.File = strings.TrimSpace(value)
		}
	}
	if options.Env != "" {
		if err := validateEnv(options.Env); err != nil {
			return Options{}, nil, err
		}
	}
	if options.File == "" {
		fileEnv := options.Env
		if fileEnv == "" {
			fileEnv = "local"
		}
		// This restriction only applies when constructing a portable filename.
		if strings.Contains(fileEnv, "..") || strings.ContainsAny(fileEnv, `<>:"/\|?*`) {
			return Options{}, nil, fmt.Errorf("environment %q cannot be used in a configuration filename; use --config instead", fileEnv)
		}
		options.File = filepath.Join("manifest", "config", "config."+fileEnv+".yaml")
	}
	return options, remaining, nil
}

func validateEnv(env string) error {
	if env == "" || env != strings.TrimSpace(env) || strings.ContainsFunc(env, unicode.IsControl) {
		return fmt.Errorf("environment must be a non-empty string without surrounding whitespace or control characters")
	}
	return nil
}

// Load snapshots exactly one file. Missing/invalid files never fall back to another
// environment, and edits take effect only after restarting the process.
func Load(ctx context.Context, options Options) (gcfg.Adapter, string, error) {
	path, err := filepath.Abs(options.File)
	if err != nil {
		return nil, "", fmt.Errorf("resolve configuration path: %w", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read configuration %q: %w; copy the matching config.<env>.yaml.example first", path, err)
	}
	content, err = expandConfigEnv(content)
	if err != nil {
		return nil, "", fmt.Errorf("configuration %q: %w", path, err)
	}
	adapter, err := gcfg.NewAdapterContent(string(content))
	if err != nil {
		// Parser errors can include secret-bearing source lines.
		return nil, "", fmt.Errorf("invalid configuration syntax in %q", path)
	}
	cfg := gcfg.NewWithAdapter(adapter)
	value := cfg.MustGet(ctx, "app.env")
	env, ok := value.Val().(string)
	if !ok {
		return nil, "", fmt.Errorf("configuration app.env must be a non-empty string")
	}
	if err := validateEnv(env); err != nil {
		return nil, "", fmt.Errorf("configuration app.env: %w", err)
	}
	if options.Env != "" && env != options.Env {
		return nil, "", fmt.Errorf("configuration app.env %q does not match selected environment %q", env, options.Env)
	}
	if _, _, err := adminPasswordComplexity(ctx, cfg); err != nil {
		return nil, "", err
	}
	return adapter, path, nil
}

func Initialize(ctx context.Context, options Options) (string, error) {
	adapter, path, err := Load(ctx, options)
	if err != nil {
		return "", err
	}
	g.Cfg().SetAdapter(adapter)
	return path, nil
}

var configEnvPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// 只展开 YAML/JSON 的值节点，不拼接原始文本，避免环境变量改变配置结构。
// 展开仅发生在启动时，变量值中的占位符不会再次展开。
func expandConfigEnv(content []byte) ([]byte, error) {
	if !configEnvPattern.Match(content) {
		return content, nil
	}
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("invalid configuration syntax")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("configuration must contain exactly one document")
	}
	changed, err := expandConfigNode(&doc, "")
	if err != nil {
		return nil, err
	}
	if !changed {
		return content, nil
	}
	result, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, fmt.Errorf("cannot encode resolved configuration")
	}
	return result, nil
}

func expandConfigNode(node *yaml.Node, path string) (bool, error) {
	if node.Kind == yaml.ScalarNode {
		if !configEnvPattern.MatchString(node.Value) {
			return false, nil
		}
		if path == "app.password.key" && node.Value == "${APP_PASSWORD_KEY}" && strings.TrimSpace(os.Getenv("APP_PASSWORD_KEY")) == "" {
			return false, fmt.Errorf("app.password.key requires APP_PASSWORD_KEY")
		}
		node.Value = configEnvPattern.ReplaceAllStringFunc(node.Value, func(placeholder string) string {
			return os.Getenv(placeholder[2 : len(placeholder)-1])
		})
		// 默认保持字符串类型。需要原生数值或布尔值时使用显式 YAML 类型标签。
		if node.Tag == "!!str" {
			node.Style = node.Style&yaml.TaggedStyle | yaml.DoubleQuotedStyle
		} else {
			if node.Value == "" {
				switch node.Tag {
				case "!!int":
					node.Value = "0"
				case "!!bool":
					node.Value = "false"
				}
			}
			var typed any
			if err := node.Decode(&typed); err != nil {
				return false, fmt.Errorf("invalid environment value type (field %s)", path)
			}
		}
		return true, nil
	}
	// Alias 指向原节点，原节点只展开一次；映射键不做变量替换。
	if node.Kind == yaml.AliasNode {
		return false, nil
	}
	changed := false
	for i := 0; i < len(node.Content); i++ {
		childPath := path
		if node.Kind == yaml.MappingNode {
			key := node.Content[i].Value
			if path == "" {
				childPath = key
			} else {
				childPath = path + "." + key
			}
			i++
		} else if node.Kind == yaml.SequenceNode {
			childPath = fmt.Sprintf("%s[%d]", path, i)
		}
		resolved, err := expandConfigNode(node.Content[i], childPath)
		if err != nil {
			return false, err
		}
		changed = changed || resolved
	}
	return changed, nil
}
