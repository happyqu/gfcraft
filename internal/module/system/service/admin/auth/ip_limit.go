package auth

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/happyqu/gfcraft/internal/dao"
)

const (
	loginIPRuleTypeAllow  = "allow"
	loginIPRuleTypeDeny   = "deny"
	loginIPRuleTypeColumn = "rule_type"
	loginIPRuleIPColumn   = "ip_rule"
	loginIPRuleStatusCol  = "status"
)

type loginIPLimitConfig struct {
	Allowlist []string
	Denylist  []string
}

func checkLoginIP(ctx context.Context, ip string) error {
	config, err := loginIPLimitFromDB(ctx)
	if err != nil {
		return err
	}
	settings, err := loginSettings(ctx)
	if err != nil {
		return err
	}
	allowed, err := checkIPRules(ip, config, settings.IPWhitelist)
	if err != nil {
		return err
	}
	if !allowed {
		return fmt.Errorf("当前IP不允许登录")
	}

	return nil
}

func checkIPRules(ip string, rules loginIPLimitConfig, enabled *bool) (bool, error) {
	if enabled != nil {
		if *enabled && len(rules.Allowlist) == 0 {
			return false, nil
		}
		if !*enabled {
			rules.Allowlist = nil
		}
	}
	return isLoginIPAllowed(ip, rules)
}

func loginIPLimitFromDB(ctx context.Context) (loginIPLimitConfig, error) {
	records, err := dao.SysLoginIpRule.Ctx(ctx).
		Fields(loginIPRuleTypeColumn, loginIPRuleIPColumn).
		Where(loginIPRuleStatusCol, 1).
		All()
	if err != nil {
		return loginIPLimitConfig{}, fmt.Errorf("登录IP规则读取失败")
	}

	config := loginIPLimitConfig{}
	for _, record := range records {
		rule := strings.TrimSpace(record[loginIPRuleIPColumn].String())
		switch strings.TrimSpace(record[loginIPRuleTypeColumn].String()) {
		case loginIPRuleTypeAllow:
			config.Allowlist = append(config.Allowlist, rule)
		case loginIPRuleTypeDeny:
			config.Denylist = append(config.Denylist, rule)
		}
	}
	config.Allowlist = normalizeIPRules(config.Allowlist)
	config.Denylist = normalizeIPRules(config.Denylist)
	return config, nil
}

func isLoginIPAllowed(ip string, config loginIPLimitConfig) (bool, error) {
	if len(config.Allowlist) == 0 && len(config.Denylist) == 0 {
		return true, nil
	}

	parsedIP := net.ParseIP(strings.TrimSpace(ip))
	if parsedIP == nil {
		return false, fmt.Errorf("无法识别登录IP")
	}

	denied, err := ipMatchesRules(parsedIP, config.Denylist)
	if err != nil {
		return false, err
	}
	if denied {
		return false, nil
	}

	if len(config.Allowlist) == 0 {
		return true, nil
	}

	return ipMatchesRules(parsedIP, config.Allowlist)
}

func ipMatchesRules(ip net.IP, rules []string) (bool, error) {
	for _, rule := range rules {
		matches, err := ipMatchesRule(ip, rule)
		if err != nil {
			return false, err
		}
		if matches {
			return true, nil
		}
	}

	return false, nil
}

func ipMatchesRule(ip net.IP, rule string) (bool, error) {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return false, nil
	}

	if strings.Contains(rule, "/") {
		_, network, err := net.ParseCIDR(rule)
		if err != nil {
			return false, fmt.Errorf("登录IP限制规则无效: %s", rule)
		}
		return network.Contains(ip), nil
	}

	ruleIP := net.ParseIP(rule)
	if ruleIP == nil {
		return false, fmt.Errorf("登录IP限制规则无效: %s", rule)
	}

	return ruleIP.Equal(ip), nil
}

func normalizeIPRules(rules []string) []string {
	result := make([]string, 0, len(rules))
	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		if rule != "" {
			result = append(result, rule)
		}
	}
	return result
}

func ValidateLoginIPRule(rule string) error {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return fmt.Errorf("IP规则不能为空")
	}

	if strings.Contains(rule, "/") {
		if _, _, err := net.ParseCIDR(rule); err != nil {
			return fmt.Errorf("IP规则格式无效")
		}
		return nil
	}

	if net.ParseIP(rule) == nil {
		return fmt.Errorf("IP规则格式无效")
	}
	return nil
}
