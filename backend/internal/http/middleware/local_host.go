package middleware

import (
	"net"
	"net/netip"
	"strings"
)

// IsLoopbackHost reports whether a Host header value strictly identifies the
// local loopback interface (localhost, 127.0.0.0/8, or ::1). It rejects
// spoofed prefixes such as "localhost.evil.com" or "127.0.0.1.nip.io".
func IsLoopbackHost(rawHost string) bool {
	host := strings.TrimSpace(rawHost)
	if host == "" {
		return false
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	host = strings.ToLower(strings.TrimSuffix(host, "."))

	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	return addr.IsLoopback()
}
