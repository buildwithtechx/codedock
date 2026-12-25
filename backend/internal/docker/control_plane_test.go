package docker

import "testing"

func TestIsProtectedControlPlaneContainer(t *testing.T) {
	protected := []string{
		"codedock-control-plane",
		"/codedock-control-plane",
		"CODEDOCK-POSTGRES",
		"codedock-traefik",
		"codedock-loki",
		"codedock-tsdb",
		"codedock-control-plane-1",
		"codedock-postgres-replica",
	}
	for _, name := range protected {
		if !IsProtectedControlPlaneContainer(name) {
			t.Errorf("expected %q to be protected", name)
		}
	}
	allowed := []string{
		"",
		"my-app",
		"codedock-app-web",
		"postgres-user-db",
		"codedock-codedock-db-postgres-prod-db",
	}
	for _, name := range allowed {
		if IsProtectedControlPlaneContainer(name) {
			t.Errorf("expected %q NOT to be protected", name)
		}
	}
}
