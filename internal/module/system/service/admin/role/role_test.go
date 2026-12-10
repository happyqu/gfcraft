package role

import "testing"

func TestValidateRoleCode(t *testing.T) {
	for _, code := range []string{"admin:administrator"} {
		got, err := validateRoleCode(code)
		if err != nil || got != "admin:administrator" {
			t.Fatalf("角色编码 %q：%q，%v", code, got, err)
		}
	}
	for _, code := range []string{"administrator", " admin:administrator ", "", "*", "member:vip", "role:admin:test", "admin:test, root", "admin:"} {
		if _, err := validateRoleCode(code); err == nil {
			t.Errorf("未拒绝无效角色编码 %q", code)
		}
	}
}
