package controller

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
)

func TestAdminConfig(t *testing.T) {
	tests := []struct {
		name       string
		config     string
		env        string
		envName    string
		menuSearch bool
	}{
		{name: "default enabled", config: "app:\n  env: test\n", env: "test", menuSearch: true},
		{name: "explicit enabled", config: "adminx:\n  menuSearch: true\n", menuSearch: true},
		{name: "disabled", config: "adminx:\n  menuSearch: false\n", menuSearch: false},
		{
			name:       "custom environment name",
			config:     "app:\n  env: test\n  envName: '  验收环境  '\n",
			env:        "test",
			envName:    "验收环境",
			menuSearch: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			previous := g.Cfg().GetAdapter()
			adapter, err := gcfg.NewAdapterContent(test.config)
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			t.Cleanup(func() {
				g.Cfg().SetAdapter(previous)
			})

			res, err := NewConfig().AdminConfig(context.Background(), &v1.AdminConfigReq{})
			if err != nil {
				t.Fatal(err)
			}
			if res.Env != test.env || res.EnvName != test.envName {
				t.Fatalf("Env = %q, EnvName = %q, want %q and %q", res.Env, res.EnvName, test.env, test.envName)
			}
			if res.MenuSearch != test.menuSearch {
				t.Fatalf("MenuSearch = %v, want %v", res.MenuSearch, test.menuSearch)
			}
		})
	}
}
