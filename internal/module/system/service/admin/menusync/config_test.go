package menusync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMenuIndexKeepsModuleIdentity(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Dir(defaultIndexPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultIndexPath, []byte("modules:\n  - key: alpha\n    file: business.yaml\n"), 0600); err != nil {
		t.Fatal(err)
	}
	modulePath := filepath.Join(dir, "business.yaml")
	for _, tc := range []struct {
		name, contents string
		fail           bool
	}{
		{"mismatch", "key: beta\ntitle: 业务菜单\n", true},
		{"matching", "key: ' alpha '\ntitle: 业务菜单\n", false},
		{"inherited", "title: 业务菜单\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(modulePath, []byte(tc.contents), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadWithOptions(t.Context(), Options{Module: "alpha"})
			if tc.fail {
				if err == nil || !strings.Contains(err.Error(), "alpha") || !strings.Contains(err.Error(), "beta") {
					t.Fatalf("异名模块不应被选中: %v", err)
				}
			} else if err != nil || len(cfg.Modules) != 1 || cfg.Modules[0].Key != "alpha" {
				t.Fatalf("模块归属不正确: %+v, %v", cfg, err)
			}
		})
	}
}
