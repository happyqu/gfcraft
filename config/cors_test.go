package config

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSExactOrigins(t *testing.T) {
	for _, value := range []string{"*", "null", "https://*.example.com", "https://admin.example.com/", "https://admin.example.com/path", "https://user@admin.example.com", "https://admin.example.com?q=x"} {
		if _, err := parseCORSOrigins([]string{value}); err == nil {
			t.Fatalf("accepted invalid origin %q", value)
		}
	}
	origins, err := parseCORSOrigins([]string{"https://admin.example.com", "http://localhost:5173"})
	if err != nil || !origins["http://localhost:5173"] || !origins["https://admin.example.com"] {
		t.Fatalf("origins = %v, %v", origins, err)
	}
}

func TestCORSRequests(t *testing.T) {
	origins := map[string]bool{"https://admin.example.com": true}
	for _, tc := range []struct {
		name, origin, method, requestedMethod, requestedHeaders string
		status int
		allowed bool
	}{
		{"same origin/no origin", "", "GET", "", "", 0, false},
		{"actual", "https://admin.example.com", "POST", "", "", 0, true},
		{"preflight", "https://admin.example.com", "OPTIONS", "POST", "content-type, x-token", 204, true},
		{"foreign", "https://evil.example.com", "POST", "", "", 0, false},
		{"foreign preflight", "https://evil.example.com", "OPTIONS", "POST", "x-token", 403, false},
		{"wrong port", "https://admin.example.com:444", "OPTIONS", "POST", "x-token", 403, false},
		{"disallowed method", "https://admin.example.com", "OPTIONS", "TRACE", "", 403, true},
		{"disallowed header", "https://admin.example.com", "OPTIONS", "POST", "x-unconfigured", 403, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/admin/user", nil)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Access-Control-Request-Method", tc.requestedMethod)
			r.Header.Set("Access-Control-Request-Headers", tc.requestedHeaders)
			h := make(http.Header)
			h.Add("Vary", "Accept-Encoding")
			if got := applyCORS(h, r, origins); got != tc.status {
				t.Fatalf("status = %d, want %d", got, tc.status)
			}
			if got := h.Get("Access-Control-Allow-Origin"); (got != "") != tc.allowed {
				t.Fatalf("allow origin = %q", got)
			}
			if h.Get("Access-Control-Allow-Credentials") != "" || h.Get("Vary") != "Accept-Encoding" {
				t.Fatalf("unexpected headers: %v", h)
			}
			if tc.status == 204 && (h.Get("Access-Control-Allow-Headers") == "" || h.Get("Access-Control-Expose-Headers") != "Content-Disposition") {
				t.Fatalf("incomplete preflight: %v", h)
			}
		})
	}
}
