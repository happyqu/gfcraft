package middleware

import (
	"strings"
	"testing"
)

func TestSanitizeAuditJSON(t *testing.T) {
	got := sanitizeAuditJSON([]byte(`{"username":"alice","newPassword":"secret-one","nested":[{"api_key":"secret-two","X-Token":"secret-three"}]}`))
	for _, secret := range []string{"secret-one", "secret-two", "secret-three"} {
		if strings.Contains(got, secret) {
			t.Fatalf("sensitive value leaked: %s", got)
		}
	}
	if !strings.Contains(got, "alice") || strings.Count(got, "[REDACTED]") != 3 {
		t.Fatalf("unexpected audit payload: %s", got)
	}
	if got := sanitizeAuditJSON([]byte("invalid")); got != "" {
		t.Fatal("invalid JSON must not be logged")
	}
	if got := sanitizeAuditJSON([]byte(strings.Repeat("x", maxAuditRequestBytes+1))); !strings.Contains(got, "omitted") {
		t.Fatal("oversized requests must be omitted")
	}
}
