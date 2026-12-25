package password

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
	"github.com/happyqu/gfcraft/utils/validate"
)

// Policy 汇总后台表单和密码写入共用的长度与复杂度规则。
type Policy struct {
	MinLength  int
	MaxLength  int
	complexity *validate.PasswordComplexityRule
}

func CurrentPolicy(ctx context.Context) (Policy, error) {
	policy := Policy{MinLength: 6, MaxLength: 100}
	rule, enabled, err := config.AdminPasswordComplexity(ctx)
	if enabled {
		policy = Policy{MinLength: rule.MinLength, MaxLength: rule.MaxLength, complexity: &rule}
	}
	return policy, err
}

func (p Policy) LengthMessage() string {
	return fmt.Sprintf("密码长度必须为 %d–%d 位", p.MinLength, p.MaxLength)
}

// Help 根据当前规则生成新密码输入框的提示，和后端校验共用特殊字符清单。
func (p Policy) Help() string {
	rule := p.complexity
	if rule == nil {
		return ""
	}
	var required []string
	if rule.RequireUpper {
		required = append(required, "大写字母")
	}
	if rule.RequireLower {
		required = append(required, "小写字母")
	}
	if rule.RequireNumber {
		required = append(required, "数字")
	}
	if rule.RequireSpecial {
		required = append(required, "特殊字符")
	}
	help := fmt.Sprintf("%d–%d 个字符，仅限英文字母、数字和半角符号", rule.MinLength, rule.MaxLength)
	if len(required) > 0 {
		help += "，须包含" + strings.Join(required, "、")
	}
	return help + "。可用特殊字符为 " + validate.PasswordSpecialCharacters
}

// Hash 在写入后台账号新密码之前校验复杂度，通过后沿用现有哈希逻辑。
func Hash(ctx context.Context, plain string) (string, error) {
	if err := Validate(ctx, plain); err != nil {
		return "", err
	}
	return hashutil.Password(ctx, plain)
}

// Validate 校验新密码，找回密码时在消耗验证码之前调用。
func Validate(ctx context.Context, plain string) error {
	policy, err := CurrentPolicy(ctx)
	if err != nil {
		return err
	}
	if length := utf8.RuneCountInString(plain); length < policy.MinLength || length > policy.MaxLength {
		return exception.Error(policy.LengthMessage())
	}
	if policy.complexity != nil {
		if ok, reasons := validate.CheckPasswordComplexityWithRule(plain, *policy.complexity); !ok {
			return exception.Error(strings.Join(reasons, "，"))
		}
	}
	return nil
}

// ResetFields 在同一条更新中修改密码并解冻，保留管理员设置的启停状态。
func ResetFields(hash string) map[string]any {
	c := dao.SysUser.Columns()
	return map[string]any{c.Password: hash, c.IsFrozen: 0, c.LoginFailures: 0, c.PasswordChangedAt: nil}
}

// ChangeFields 用于用户本人设置新密码，记录改密时间。
func ChangeFields(hash string) map[string]any {
	fields := ResetFields(hash)
	fields[dao.SysUser.Columns().PasswordChangedAt] = gtime.Now()
	return fields
}
