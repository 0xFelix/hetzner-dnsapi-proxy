package middleware

import (
	"net/http"

	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/ratelimit"
)

func NewRateLimit(limiter *ratelimit.Limiter, onExceeded http.HandlerFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Rejections are not logged, so a flood stays quiet.
			if !limiter.Allow(r.RemoteAddr) {
				onExceeded(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RateLimitExceeded(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTooManyRequests)
}

func NicRateLimitExceeded(w http.ResponseWriter, _ *http.Request) {
	writeNicToken(w, http.StatusOK, nicTokenAbuse)
}
