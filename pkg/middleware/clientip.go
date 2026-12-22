package middleware

import (
	"log"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/sanitize"
)

func NewSetClientIP(trustedProxies []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			addrPort, err := netip.ParseAddrPort(r.RemoteAddr)
			if err != nil {
				addr := sanitize.LogValue(r.RemoteAddr)
				//nolint:gosec // addr is sanitized above; err contains no user-controlled data
				log.Printf("failed to parse remote address %s: %v", addr, err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			remote := addrPort.Addr()
			r.RemoteAddr = remote.String()
			if slices.ContainsFunc(trustedProxies, func(p netip.Prefix) bool { return p.Contains(remote) }) {
				ip := r.Header.Get("X-Real-Ip")
				if ip == "" {
					ip = forwardedClient(r.Header.Get("X-Forwarded-For"), trustedProxies)
				}
				if ip != "" {
					parsed, err := netip.ParseAddr(ip)
					if err != nil {
						sanitized := sanitize.LogValue(ip)
						//nolint:gosec // sanitized is sanitized above; r.RemoteAddr is already a parsed IP
						log.Printf("ignoring invalid forwarded client IP %q from proxy %s", sanitized, r.RemoteAddr)
					} else {
						r.RemoteAddr = parsed.String()
					}
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// forwardedClient returns the X-Forwarded-For entry added by the nearest
// untrusted hop: entries are read from the right, skipping trusted proxies.
// The leftmost entries are whatever the client sent and can be forged.
func forwardedClient(header string, trustedProxies []netip.Prefix) string {
	for _, entry := range slices.Backward(strings.Split(header, ",")) {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		addr, err := netip.ParseAddr(entry)
		if err != nil || !slices.ContainsFunc(trustedProxies, func(p netip.Prefix) bool { return p.Contains(addr) }) {
			return entry
		}
	}
	return ""
}
