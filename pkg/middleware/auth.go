package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/config"
	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/data"
	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/ratelimit"
	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/sanitize"
)

func NewAuthorizer(cfg *config.Config, lockout *ratelimit.Lockout) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqData, err := data.ReqDataFromContext(r.Context())
			if err != nil {
				log.Printf("%v", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			if lockout.IsBlocked(r.RemoteAddr) {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}

			if !CheckPermission(cfg, reqData, r.RemoteAddr) {
				logPermissionDenied(r.RemoteAddr, reqData)
				recordFailure(lockout, r.RemoteAddr)
				if cfg.Auth.Method != config.AuthMethodAllowedDomains && reqData.BasicAuth {
					w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
				}
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			// Failures are not cleared on success: otherwise a user could guess
			// other users' passwords endlessly by logging in between guesses.
			next.ServeHTTP(w, r)
		})
	}
}

// recordFailure counts a failed auth and logs when it starts a lockout.
// Requests rejected during a lockout are not logged, so a flood stays quiet.
func recordFailure(lockout *ratelimit.Lockout, remoteAddr string) {
	if lockout.RecordFailure(remoteAddr) {
		addr := sanitize.LogValue(remoteAddr)
		//nolint:gosec // value is sanitized above
		log.Printf("client '%s' is locked out after too many failures", addr)
	}
}

func logPermissionDenied(remoteAddr string, reqData *data.ReqData) {
	addr := sanitize.LogValue(remoteAddr)
	typ := sanitize.LogValue(reqData.Type)
	name := sanitize.LogValue(reqData.FullName)
	val := sanitize.LogValue(reqData.Value)
	//nolint:gosec // values are sanitized above
	log.Printf("client '%s' is not allowed to update '%s' data of '%s' to '%s'", addr, typ, name, val)
}

func CheckPermission(cfg *config.Config, reqData *data.ReqData, remoteAddr string) bool {
	if !config.AuthMethodIsValid(cfg.Auth.Method) {
		log.Printf("invalid auth method: %s", cfg.Auth.Method)
		return false
	}

	allowedAllowedDomains := CheckAllowedDomains(reqData.FullName, remoteAddr, cfg.Auth.AllowedDomains)
	if cfg.Auth.Method == config.AuthMethodAllowedDomains {
		return allowedAllowedDomains
	}

	allowedUsers := CheckUsers(reqData.FullName, reqData.Username, reqData.Password, cfg.Auth.Users)
	if cfg.Auth.Method == config.AuthMethodUsers {
		return allowedUsers
	}

	if cfg.Auth.Method == config.AuthMethodBoth {
		return allowedAllowedDomains && allowedUsers
	}

	if cfg.Auth.Method == config.AuthMethodAny {
		return allowedAllowedDomains || allowedUsers
	}

	return false
}

func CheckAllowedDomains(fqdn, clientIP string, allowedDomains config.AllowedDomains) bool {
	addr, err := netip.ParseAddr(clientIP)
	if err != nil {
		return false
	}
	addr = addr.Unmap()

	for domain, prefixes := range allowedDomains {
		if fqdn != domain && !IsSubDomain(fqdn, domain) {
			continue
		}
		if slices.ContainsFunc(prefixes, func(p netip.Prefix) bool { return p.Contains(addr) }) {
			return true
		}
	}
	return false
}

func CheckUsers(fqdn, username, password string, users []config.User) bool {
	if fqdn == "" || username == "" || password == "" {
		return false
	}
	allowed := 0
	for _, user := range users {
		credsMatch := constantTimeEqual(user.Username, username) & constantTimeEqual(user.Password, password)
		domainMatch := 0
		for _, domain := range user.Domains {
			if fqdn == domain || IsSubDomain(fqdn, domain) {
				domainMatch = 1
			}
		}
		allowed |= credsMatch & domainMatch
	}
	return allowed == 1
}

// constantTimeEqual compares SHA-256 hashes: ConstantTimeCompare returns
// early when the lengths differ, which would reveal the length of a
// username or password.
func constantTimeEqual(a, b string) int {
	ha, hb := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:])
}

func IsSubDomain(sub, parent string) bool {
	subParts := strings.Split(sub, ".")
	parentParts := strings.Split(parent, ".")

	// Parent domain must be a wildcard domain
	// The subdomain must have at least the same amount of parts as the parent domain
	if parentParts[0] != "*" || len(subParts) < len(parentParts) {
		return false
	}

	// All domain parts up to the asterisk must match
	offset := len(subParts) - len(parentParts[1:])
	return slices.Equal(parentParts[1:], subParts[offset:])
}
