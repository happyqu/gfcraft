package config

import (
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestAdminTokenLifetime(t *testing.T) {
	cfg := g.Cfg()
	previous := cfg.GetAdapter()
	t.Cleanup(func() { cfg.SetAdapter(previous) })
	for _, tc := range []struct {
		name, content string
		want          time.Duration
	}{
		{"default", "{}", 2*time.Hour},
		{"independent", `{"session":{"lifetime":86400}}`, 2*time.Hour},
		{"min", `{"adminx":{"login":{"tokenLifetime":1}}}`, time.Second},
		{"max", `{"adminx":{"login":{"tokenLifetime":7200}}}`, 2*time.Hour},
		{"zero", `{"adminx":{"login":{"tokenLifetime":0}}}`, 0},
		{"negative", `{"adminx":{"login":{"tokenLifetime":-1}}}`, 0},
		{"too long", `{"adminx":{"login":{"tokenLifetime":7201}}}`, 0},
		{"fraction", `{"adminx":{"login":{"tokenLifetime":1.5}}}`, 0},
		{"invalid", `{"adminx":{"login":{"tokenLifetime":"bad"}}}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := gcfg.NewAdapterContent(tc.content)
			if err != nil {
				t.Fatal(err)
			}
			cfg.SetAdapter(a)
			got, err := AdminTokenLifetime(t.Context())
			if tc.want == 0 {
				if err == nil || !strings.Contains(err.Error(), "adminx.login.tokenLifetime") {
					t.Fatalf("invalid lifetime accepted: %v, %v", got, err)
				}
			} else if err != nil || got != tc.want {
				t.Fatalf("lifetime = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
