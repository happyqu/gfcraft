package config

import (
	"net/netip"
	"testing"
)

func TestResolveClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/24"), netip.MustParsePrefix("2001:db8:1::/64")}
	for _, tc := range []struct {
		name      string
		peer      string
		forwarded []string
		want      string
	}{
		{"direct connection", "192.0.2.10", []string{"192.0.2.20"}, "192.0.2.10"},
		{"trusted proxy chain", "10.0.0.2", []string{"192.0.2.20, 198.51.100.10", "2001:db8:1::2"}, "198.51.100.10"},
		{"mapped address", "::ffff:10.0.0.2", []string{"::ffff:192.0.2.20"}, "192.0.2.20"},
		{"missing proxy header", "10.0.0.2", nil, ""},
		{"invalid proxy header", "10.0.0.2", []string{"unknown"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveClientIP(tc.peer, tc.forwarded, trusted); got != tc.want {
				t.Fatalf("client IP = %q, want %q", got, tc.want)
			}
		})
	}
}
