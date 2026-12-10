package access

import (
	"reflect"
	"testing"
)

func TestNormalizeAdminPermissions(t *testing.T) {
	got, err := NormalizePermissions([]string{"admin:*", "admin:sys:user:query", "admin:sys:user:query"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"admin:*", "admin:sys:user:query"}) {
		t.Fatalf("规范化结果错误：%v", got)
	}
	for _, invalid := range []string{"*", "sys:user:query", " admin:sys:user:query", "", "sys:user:query, *", "sys:user:\nquery"} {
		if _, err := NormalizePermissions([]string{invalid}); err == nil {
			t.Errorf("未拒绝无效权限 %q", invalid)
		}
	}
}
