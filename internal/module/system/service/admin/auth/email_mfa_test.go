package auth

import (
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/cache"
	"github.com/happyqu/gfcraft/internal/model/entity"
)

func TestLoginSecuritySettings(t *testing.T) {
	old := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(old)
	adapter, err := gcfg.NewAdapterContent("adminx:\n  login:\n    lockout:\n      maxAttempts: 3\n    ipWhitelist: false\n    emailMFA:\n      enabled: true\n  mail:\n    host: smtp.example.org\n")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	cfg, err := loginSettings(t.Context())
	if err != nil || cfg.Lockout.MaxAttempts != 3 || cfg.IPWhitelist == nil || *cfg.IPWhitelist || !cfg.EmailMFA.Enabled {
		t.Fatal("login settings", err)
	}
	smtp, err := mailSettings(t.Context())
	if err != nil || smtp.Host != "smtp.example.org" || smtp.Port != 465 {
		t.Fatal("mail settings", err)
	}
	rules := loginIPLimitConfig{Allowlist: []string{"192.0.2.1"}, Denylist: []string{"192.0.2.2"}}
	enabled := true
	for _, tc := range []struct {
		ip   string
		flag *bool
		want bool
	}{
		{"192.0.2.3", nil, false}, {"192.0.2.3", cfg.IPWhitelist, true}, {"192.0.2.2", cfg.IPWhitelist, false}, {"192.0.2.1", &enabled, true}, {"192.0.2.3", &enabled, false},
	} {
		if got, err := checkIPRules(tc.ip, rules, tc.flag); err != nil || got != tc.want {
			t.Errorf("%s: %v %v", tc.ip, got, err)
		}
	}
	if ok, _ := checkIPRules("192.0.2.1", loginIPLimitConfig{}, &enabled); ok {
		t.Fatal("empty required whitelist accepted")
	}
}

func TestLockoutResetAfter(t *testing.T) {
	old := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(old)
	for _, tc := range []struct {
		value string
		want  time.Duration
	}{
		{"", 15 * time.Minute}, {"30s", 30 * time.Second}, {"1h30m", 90 * time.Minute}, {"0m", 0}, {"-5s", 0}, {"invalid", 0},
	} {
		data := "adminx:\n  login:\n    lockout:\n      maxAttempts: 5\n"
		if tc.value != "" {
			data += "      resetAfter: " + tc.value + "\n"
		}
		adapter, err := gcfg.NewAdapterContent(data)
		if err != nil {
			t.Fatal(err)
		}
		g.Cfg().SetAdapter(adapter)
		cfg, err := loginSettings(t.Context())
		if (err != nil) != (tc.want == 0) || err == nil && cfg.resetInterval != tc.want {
			t.Errorf("%q: got %v, %v", tc.value, cfg.resetInterval, err)
		}
	}
}

func TestEmailCodeRedis(t *testing.T) {
	addr := os.Getenv("CACHE_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set CACHE_TEST_REDIS_ADDR for Redis integration")
	}
	old := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(old)
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf("redis:\n  prefix: mfa%d\n  cache:\n    address: %q\n    maintNotifications: false\n", time.Now().UnixNano(), addr))
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	ctx := t.Context()
	a := &LoginAccount{user: &entity.SysUser{Id: 7, Status: 1, Email: "alice@example.com", Password: "hash"}}
	put := func(code string) {
		if err := cache.Put(ctx, "admin:login:mfa:7", loginCode.codeDigest(a, code), time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	put("098765")
	stale := loginCode.codeDigest(a, "098765")
	put("012345")
	if removed, err := cache.DeleteIfEqual(ctx, "admin:login:mfa:7", stale); err != nil || removed {
		t.Fatal("resend lost", err)
	}
	if recoveryCode.verify(ctx, a, "012345") == nil {
		t.Fatal("login code accepted for recovery")
	}
	a.user.Email = "changed@example.com"
	if loginCode.verify(ctx, a, "012345") == nil {
		t.Fatal("changed email accepted")
	}
	a.user.Email = "alice@example.com"
	if err := loginCode.verify(ctx, a, "012345"); err != nil {
		t.Fatal(err)
	}
	if loginCode.verify(ctx, a, "012345") == nil {
		t.Fatal("replay accepted")
	}
	put("234567")
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- loginCode.verify(ctx, a, "234567") }()
	}
	if (<-results == nil) == (<-results == nil) {
		t.Fatal("expected exactly one successful verification")
	}
	put("123456")
	for range 5 {
		if loginCode.verify(ctx, a, "111111") == nil {
			t.Fatal("wrong code accepted")
		}
	}
	if loginCode.verify(ctx, a, "123456") == nil {
		t.Fatal("attempt limit ignored")
	}
}

func TestEmailTemplates(t *testing.T) {
	old := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(old)
	adapter, err := gcfg.NewAdapterContent(`
adminx:
  mail:
      templates:
        login:
          subject: "登录验证"
          body: |-
            验证码 {{.Code}}
            有效期 {{.Minutes}} 分钟
        resetPassword:
          body: "重置密码 {{.Code}}"
`)
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	cfg, err := mailSettings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	subject, body, err := loginCode.renderEmail(cfg, "012345")
	if err != nil || subject != "登录验证" || body != "验证码 012345\n有效期 5 分钟" {
		t.Fatalf("%q %q %v", subject, body, err)
	}
	subject, body, err = recoveryCode.renderEmail(cfg, "654321")
	if err != nil || subject != "AdminX password reset code" || body != "重置密码 654321" {
		t.Fatalf("%q %q %v", subject, body, err)
	}
	subject, body, err = loginCode.renderEmail(emailConfig{}, "012345")
	if err != nil || subject != "AdminX login code" || body != "后台登录验证码为 012345，5 分钟内有效，请勿泄露。" {
		t.Fatal("default template", err)
	}
	cfg.Templates.Login.Subject = "test\r\nBcc: other@example.com"
	if _, _, err := loginCode.renderEmail(cfg, "012345"); err == nil {
		t.Fatal("multiline subject accepted")
	}
	cfg.Templates.ResetPassword.Body = "缺少验证码"
	if _, _, err := recoveryCode.renderEmail(cfg, "012345"); err == nil {
		t.Fatal("missing code accepted")
	}
}

func TestMaskEmail(t *testing.T) {
	for input, want := range map[string]string{
		" alice@example.com ": "a***@example.com",
		"a@example.com":       "***@example.com",
		"用户@example.com":      "用***@example.com",
		"invalid":             "",
	} {
		if got := maskEmail(input); got != want {
			t.Errorf("maskEmail(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestIndependentLoginFeatures(t *testing.T) {
	old := g.Cfg().GetAdapter()
	defer g.Cfg().SetAdapter(old)
	ctx := t.Context()
	for _, mfa := range []bool{false, true} {
		for _, forgot := range []bool{false, true} {
			adapter, err := gcfg.NewAdapterContent(fmt.Sprintf("adminx:\n  login:\n    emailMFA:\n      enabled: %t\n    forgotPassword:\n      enabled: %t\n", mfa, forgot))
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			cfg, err := loginSettings(ctx)
			if err != nil || cfg.EmailMFA.Enabled != mfa || ForgotPasswordEnabled(ctx) != forgot {
				t.Fatalf("MFA=%t recovery=%t: %v", mfa, forgot, err)
			}
			if !forgot {
				for _, code := range []string{"", "123456"} {
					res, err := RecoverPassword(ctx, &v1.RecoverPasswordReq{Username: "alice", Email: "alice@example.com", EmailCode: code})
					if res != nil || err == nil || err.Error() != "未开启自助找回密码，请联系管理员" {
						t.Fatalf("disabled recovery: %v", err)
					}
				}
			}
		}
	}
}
