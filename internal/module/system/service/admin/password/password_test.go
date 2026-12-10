package password

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

func TestHashWithConfiguredComplexity(t *testing.T) {
	const configYAML = "app:\n  env: test\n  password:\n    cost: 4\n"
	const settings = "adminx:\n  passwordComplexity:\n"
	const enabled = settings + "    enabled: true\n"
	const onlyNumber = enabled + "    minLength: 9\n    maxLength: 12\n" +
		"    requireUpper: false\n    requireLower: false\n    requireSpecial: false\n"

	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	for _, tc := range []struct {
		name, settings, plain, configError, hashError, hint string
	}{
		{name: "missing settings preserve existing behavior", plain: "123456"},
		{name: "missing settings enforce original minimum", plain: "12345", hashError: "密码长度必须为 6–100 位"},
		{name: "disabled", settings: settings + "    enabled: false\n", plain: "123456"},
		{name: "default rule accepts compliant password", settings: enabled, plain: "Abcd123!", hint: "8–16 个字符，仅限英文字母、数字和半角符号，须包含大写字母、小写字母、数字、特殊字符"},
		{name: "default rule rejects missing character classes", settings: enabled, plain: "12345678", hashError: "密码必须包含大写字母"},
		{name: "custom rule accepts numeric password", settings: onlyNumber, plain: "123456789", hint: "9–12 个字符，仅限英文字母、数字和半角符号，须包含数字"},
		{name: "custom minimum", settings: onlyNumber, plain: "12345678", hashError: "密码长度必须为 9–12 位"},
		{name: "custom maximum", settings: onlyNumber, plain: "1234567890123", hashError: "密码长度必须为 9–12 位"},
		{name: "unspecified flags use defaults", settings: onlyNumber, plain: "abcdefghi", hashError: "密码必须包含数字"},
		{name: "invalid range", settings: enabled + "    minLength: 17\n", configError: "8 <= minLength <= maxLength <= 100"},
		{name: "invalid type", settings: settings + "    enabled: 'true'\n", configError: "配置无效"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(configYAML+tc.settings), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := config.Initialize(ctx, config.Options{File: path})
			if tc.configError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.configError) {
					t.Fatalf("配置错误 = %v，期望包含 %q", err, tc.configError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			hashed, err := Hash(ctx, tc.plain)
			if tc.hashError != "" {
				if hashed != "" || err == nil || !strings.Contains(err.Error(), tc.hashError) {
					t.Fatalf("预期拒绝新密码并提示 %q，实际错误 %v", tc.hashError, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if ok, err := hashutil.VerifyPassword(ctx, tc.plain, hashed); err != nil || !ok {
				t.Fatalf("新密码哈希验证失败: %v", err)
			}
			wantHint := tc.hint
			if wantHint != "" {
				wantHint += "。可用特殊字符为 !\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
			}
			policy, err := CurrentPolicy(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got := policy.Help(); got != wantHint {
				t.Errorf("密码提示 = %q，期望 %q", got, wantHint)
			}
		})
	}
}
