package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/utils/validate"
)

// AdminPasswordComplexity 返回当前环境对后台新密码启用的复杂度规则。
func AdminPasswordComplexity(ctx context.Context) (validate.PasswordComplexityRule, bool, error) {
	return adminPasswordComplexity(ctx, g.Cfg())
}

func adminPasswordComplexity(ctx context.Context, cfg *gcfg.Config) (validate.PasswordComplexityRule, bool, error) {
	const key = "adminx.passwordComplexity"
	settings := struct {
		Enabled bool `json:"enabled"`
		validate.PasswordComplexityRule
	}{PasswordComplexityRule: validate.DefaultPasswordComplexityRule}

	value, err := cfg.Get(ctx, key)
	if err != nil {
		return validate.PasswordComplexityRule{}, false, fmt.Errorf("读取 %s 失败: %w", key, err)
	}
	if value != nil {
		data, err := value.MarshalJSON()
		if err != nil {
			return validate.PasswordComplexityRule{}, false, fmt.Errorf("读取 %s 失败: %w", key, err)
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&settings); err != nil {
			return validate.PasswordComplexityRule{}, false, fmt.Errorf("%s 配置无效: %w", key, err)
		}
	}
	// 各入口共用复杂度规则，配置区间须落在命令行创建和后台接口共同支持的长度范围内。
	if settings.Enabled && (settings.MinLength < 8 || settings.MaxLength > 100 || settings.MinLength > settings.MaxLength) {
		return validate.PasswordComplexityRule{}, false, fmt.Errorf("%s 要求 8 <= minLength <= maxLength <= 100", key)
	}
	return settings.PasswordComplexityRule, settings.Enabled, nil
}
