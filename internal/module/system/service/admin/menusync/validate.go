package menusync

import (
	"context"
	"regexp"
	"strings"

	"github.com/happyqu/gfcraft/utils/exception"
)

var stableKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func Validate(ctx context.Context, config *Config) error {
	if config == nil {
		return exception.Error("菜单配置不能为空")
	}
	if len(config.Modules) == 0 {
		return exception.Error("菜单配置至少需要一个模块")
	}

	moduleKeys := make(map[string]struct{})
	paths := make(map[string]string)
	for _, module := range config.Modules {
		if module == nil {
			return exception.Error("菜单模块不能为空")
		}
		module.Key = strings.TrimSpace(module.Key)
		module.Title = strings.TrimSpace(module.Title)
		module.Icon = strings.TrimSpace(module.Icon)
		if module.Key == "" {
			return exception.Error("菜单模块 key 不能为空")
		}
		if !stableKey.MatchString(module.Key) || len(module.Key) > 80 {
			return exception.Errorf("菜单模块 key 只允许字母、数字、下划线和连字符，最多 80 字符: %s", module.Key)
		}
		if module.Title == "" {
			return exception.Errorf("菜单模块 %s 的 title 不能为空", module.Key)
		}
		if _, ok := moduleKeys[module.Key]; ok {
			return exception.Errorf("菜单模块 key 重复: %s", module.Key)
		}
		moduleKeys[module.Key] = struct{}{}

		pageKeys := make(map[string]struct{})
		for _, page := range module.Pages {
			if err := validatePage(module, page, pageKeys, paths); err != nil {
				return err
			}
		}
	}

	return nil
}

func validatePage(module *ModuleConfig, page *PageConfig, pageKeys map[string]struct{}, paths map[string]string) error {
	if page == nil {
		return exception.Errorf("菜单模块 %s 存在空页面配置", module.Key)
	}
	normalizePage(module, page)
	if page.Key == "" {
		return exception.Errorf("菜单模块 %s 的页面 key 不能为空", module.Key)
	}
	if !stableKey.MatchString(page.Key) || len(module.Key)+len(page.Key)+1 > 191 {
		return exception.Errorf("菜单页面 key 格式错误或过长: %s.%s", module.Key, page.Key)
	}
	if page.Title == "" {
		return exception.Errorf("菜单页面 %s.%s 的 title 不能为空", module.Key, page.Key)
	}
	if _, ok := pageKeys[page.Key]; ok {
		return exception.Errorf("菜单模块 %s 的页面 key 重复: %s", module.Key, page.Key)
	}
	pageKeys[page.Key] = struct{}{}
	if page.Type == "adminx" && page.Table == "" {
		return exception.Errorf("adminx 菜单页面 %s.%s 的 table 不能为空", module.Key, page.Key)
	}
	if isExternalPageType(page.Type) && !isExternalURL(page.Path) {
		return exception.Errorf("外链菜单页面 %s.%s 的 path 必须以 http:// 或 https:// 开头", module.Key, page.Key)
	}
	if page.Path != "" {
		if owner, ok := paths[page.Path]; ok {
			return exception.Errorf("菜单 path 重复: %s (%s, %s.%s)", page.Path, owner, module.Key, page.Key)
		}
		paths[page.Path] = module.Key + "." + page.Key
	}
	for _, child := range page.Children {
		if err := validatePage(module, child, pageKeys, paths); err != nil {
			return err
		}
	}
	return nil
}

func normalizePage(module *ModuleConfig, page *PageConfig) {
	page.Key = strings.TrimSpace(page.Key)
	page.Title = strings.TrimSpace(page.Title)
	page.Icon = strings.TrimSpace(page.Icon)
	page.Type = strings.TrimSpace(page.Type)
	page.Table = strings.TrimSpace(page.Table)
	page.Path = normalizePath(page.Path, page.Type)
	page.Component = strings.TrimSpace(page.Component)
	page.Perms = strings.TrimSpace(page.Perms)
	if page.Type == "" {
		if len(page.Children) > 0 {
			page.Type = "custom"
		} else {
			page.Type = "adminx"
		}
	}
	if page.Path == "" && len(page.Children) == 0 {
		page.Path = "/" + module.Key + "/" + kebab(page.Key)
	}
	if page.Perms == "" && len(page.Children) == 0 {
		page.Perms = module.Key + ":" + page.Key
	}
}

func normalizePath(path, pageType string) string {
	path = strings.TrimSpace(path)
	if isExternalPageType(pageType) {
		return path
	}
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}
	return "/" + path
}

func isExternalPageType(pageType string) bool {
	return pageType == "external-blank" || pageType == "external_iframe" || pageType == "external-iframe" || pageType == "external_blank"
}

func isExternalURL(path string) bool {
	lower := strings.ToLower(strings.TrimSpace(path))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

func kebab(value string) string {
	var builder strings.Builder
	for index, r := range value {
		if r >= 'A' && r <= 'Z' {
			if index > 0 {
				builder.WriteByte('-')
			}
			builder.WriteRune(r + ('a' - 'A'))
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}
