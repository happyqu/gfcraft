package auth

import "testing"

func TestIsLoginIPAllowedWithoutRules(t *testing.T) {
	allowed, err := isLoginIPAllowed("203.0.113.10", loginIPLimitConfig{})
	if err != nil {
		t.Fatalf("isLoginIPAllowed returned error: %v", err)
	}
	if !allowed {
		t.Fatal("expected IP to be allowed when no rules are configured")
	}
}

func TestIsLoginIPAllowedWithAllowlist(t *testing.T) {
	config := loginIPLimitConfig{
		Allowlist: []string{"192.168.1.0/24", "2001:db8::/32"},
	}

	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{name: "ipv4 cidr match", ip: "192.168.1.20", want: true},
		{name: "ipv4 cidr miss", ip: "192.168.2.20", want: false},
		{name: "ipv6 cidr match", ip: "2001:db8::1", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := isLoginIPAllowed(tt.ip, config)
			if err != nil {
				t.Fatalf("isLoginIPAllowed returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("isLoginIPAllowed(%q) = %v, want %v", tt.ip, got, tt.want)
			}
		})
	}
}

func TestIsLoginIPAllowedDenylistTakesPrecedence(t *testing.T) {
	config := loginIPLimitConfig{
		Allowlist: []string{"10.0.0.0/8"},
		Denylist:  []string{"10.0.0.5"},
	}

	allowed, err := isLoginIPAllowed("10.0.0.5", config)
	if err != nil {
		t.Fatalf("isLoginIPAllowed returned error: %v", err)
	}
	if allowed {
		t.Fatal("expected denylist to take precedence over allowlist")
	}
}

func TestIsLoginIPAllowedRejectsInvalidRule(t *testing.T) {
	_, err := isLoginIPAllowed("10.0.0.5", loginIPLimitConfig{
		Allowlist: []string{"bad-rule"},
	})
	if err == nil {
		t.Fatal("expected invalid rule error")
	}
}

func TestValidateLoginIPRule(t *testing.T) {
	validRules := []string{"127.0.0.1", "::1", "10.0.0.0/8", "2001:db8::/32"}
	for _, rule := range validRules {
		if err := ValidateLoginIPRule(rule); err != nil {
			t.Fatalf("ValidateLoginIPRule(%q) returned error: %v", rule, err)
		}
	}

	invalidRules := []string{"", "bad-rule", "10.0.0.0/99"}
	for _, rule := range invalidRules {
		if err := ValidateLoginIPRule(rule); err == nil {
			t.Fatalf("ValidateLoginIPRule(%q) expected error", rule)
		}
	}
}
