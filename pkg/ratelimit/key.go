package ratelimit

import "net/netip"

// ipv6ClientPrefixBits is the network size one IPv6 client usually gets.
const ipv6ClientPrefixBits = 64

// clientKey is the key rate limiting and lockout count against. IPv6
// clients are grouped by /64, the usual size of one subscriber's network,
// so rotating addresses inside it does not get around the limits.
// IPv4-mapped IPv6 counts as its IPv4 address. Anything that is not an
// address is used as is.
func clientKey(addr string) string {
	ip, err := netip.ParseAddr(addr)
	if err != nil {
		return addr
	}
	ip = ip.Unmap()
	if ip.Is4() {
		return ip.String()
	}
	prefix, err := ip.Prefix(ipv6ClientPrefixBits)
	if err != nil {
		return addr
	}
	return prefix.String()
}
