package docker

import "strings"

var protectedControlPlaneNames = map[string]struct{}{
	"codedock-control-plane": {},
	"codedock-postgres":      {},
	"codedock-traefik":       {},
	"codedock-loki":          {},
	"codedock-tsdb":          {},
}

// IsProtectedControlPlaneContainer reports whether name refers to a Codedock
// control-plane or infrastructure container that project workloads must never
// exec into, modify, or stop via user-supplied commands.
func IsProtectedControlPlaneContainer(name string) bool {
	cleaned := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name), "/"))
	if cleaned == "" {
		return false
	}
	if _, ok := protectedControlPlaneNames[cleaned]; ok {
		return true
	}
	return strings.HasPrefix(cleaned, "codedock-control-plane-") ||
		strings.HasPrefix(cleaned, "codedock-postgres-") ||
		strings.HasPrefix(cleaned, "codedock-traefik-")
}
