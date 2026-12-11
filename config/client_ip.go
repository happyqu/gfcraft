package config

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type clientIPKey struct{}

// ClientIPMiddleware resolves client addresses using the configured proxy CIDRs.
func ClientIPMiddleware(ctx context.Context) (ghttp.HandlerFunc, error) {
	value, err := g.Cfg().Get(ctx, "server.trustedProxies")
	if err != nil {
		return nil, err
	}
	var trusted []netip.Prefix
	for _, entry := range value.Strings() {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(entry))
		if err != nil || prefix.Addr().Is4In6() {
			return nil, fmt.Errorf("invalid server.trustedProxies entry %q: expected an IPv4 or IPv6 CIDR", entry)
		}
		trusted = append(trusted, prefix.Masked())
	}
	return func(r *ghttp.Request) {
		ip := resolveClientIP(r.GetRemoteIp(), r.Header.Values("X-Forwarded-For"), trusted)
		r.SetCtx(context.WithValue(r.Context(), clientIPKey{}, ip))
		r.Middleware.Next()
	}, nil
}

// ClientIP returns the client address used by authentication and audit logging.
func ClientIP(r *ghttp.Request) string {
	if ip, ok := r.Context().Value(clientIPKey{}).(string); ok {
		return ip
	}
	return resolveClientIP(r.GetRemoteIp(), nil, nil)
}

func resolveClientIP(peer string, forwarded []string, trusted []netip.Prefix) string {
	addr, err := netip.ParseAddr(peer)
	if err != nil {
		return ""
	}
	addr = addr.WithZone("").Unmap()
	isTrusted := func(addr netip.Addr) bool {
		return slices.ContainsFunc(trusted, func(prefix netip.Prefix) bool { return prefix.Contains(addr) })
	}
	if !isTrusted(addr) {
		return addr.String()
	}
	if len(forwarded) == 0 {
		return ""
	}
	// Walk from the connected proxy toward the client and stop at the trust boundary.
	for i := len(forwarded) - 1; i >= 0; i-- {
		hops := strings.Split(forwarded[i], ",")
		for j := len(hops) - 1; j >= 0; j-- {
			addr, err = netip.ParseAddr(strings.TrimSpace(hops[j]))
			if err != nil || addr.Zone() != "" {
				return ""
			}
			addr = addr.Unmap()
			if !isTrusted(addr) {
				return addr.String()
			}
		}
	}
	return addr.String()
}
