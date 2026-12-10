package controller

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
)

func TestAdminConfigMenuSearch(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   bool
	}{
		{name: "default enabled", config: "app:\n  env: test\n", want: true},
		{name: "explicit enabled", config: "adminx:\n  menuSearch: true\n", want: true},
		{name: "disabled", config: "adminx:\n  menuSearch: false\n", want: false},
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
			if res.MenuSearch != test.want {
				t.Fatalf("MenuSearch = %v, want %v", res.MenuSearch, test.want)
			}
		})
	}
}
