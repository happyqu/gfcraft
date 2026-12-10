package validate

import "strings"

// PasswordSpecialCharacters 是密码复杂度规则允许使用的半角特殊字符。
const PasswordSpecialCharacters = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

// PasswordComplexityRule 密码复杂度规则。
type PasswordComplexityRule struct {
	MinLength      int
	MaxLength      int
	RequireUpper   bool
	RequireLower   bool
	RequireNumber  bool
	RequireSpecial bool
}

// DefaultPasswordComplexityRule 默认密码复杂度规则。
var DefaultPasswordComplexityRule = PasswordComplexityRule{
	MinLength:      8,
	MaxLength:      16,
	RequireUpper:   true,
	RequireLower:   true,
	RequireNumber:  true,
	RequireSpecial: true,
}

// IsPasswordComplex 判断密码是否符合默认复杂度规则。
func IsPasswordComplex(password string) bool {
	ok, _ := CheckPasswordComplexity(password)
	return ok
}

// CheckPasswordComplexity 使用默认规则校验密码复杂度，返回是否通过及未通过原因。
func CheckPasswordComplexity(password string) (bool, []string) {
	return CheckPasswordComplexityWithRule(password, DefaultPasswordComplexityRule)
}

// CheckPasswordComplexityWithRule 使用指定规则校验密码复杂度，返回是否通过及未通过原因。
func CheckPasswordComplexityWithRule(password string, rule PasswordComplexityRule) (bool, []string) {
	rule = normalizePasswordComplexityRule(rule)

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
		hasInvalid bool
		reasons    []string
	)

	length := len(password)
	if length < rule.MinLength {
		reasons = append(reasons, "密码长度不足")
	}
	if rule.MaxLength >= 0 && length > rule.MaxLength {
		reasons = append(reasons, "密码长度超出限制")
	}

	for _, r := range password {
		switch {
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= 'a' && r <= 'z':
			hasLower = true
		case r >= '0' && r <= '9':
			hasNumber = true
		case strings.ContainsRune(PasswordSpecialCharacters, r):
			hasSpecial = true
		default:
			hasInvalid = true
		}
	}

	if hasInvalid {
		reasons = append(reasons, "密码只能包含英文字母、数字和特殊字符")
	}
	if rule.RequireUpper && !hasUpper {
		reasons = append(reasons, "密码必须包含大写字母")
	}
	if rule.RequireLower && !hasLower {
		reasons = append(reasons, "密码必须包含小写字母")
	}
	if rule.RequireNumber && !hasNumber {
		reasons = append(reasons, "密码必须包含数字")
	}
	if rule.RequireSpecial && !hasSpecial {
		reasons = append(reasons, "密码必须包含特殊字符")
	}

	return len(reasons) == 0, reasons
}

func normalizePasswordComplexityRule(rule PasswordComplexityRule) PasswordComplexityRule {
	if rule.MinLength < 0 {
		rule.MinLength = 0
	}
	if rule.MaxLength == 0 {
		rule.MaxLength = -1
	}
	return rule
}
