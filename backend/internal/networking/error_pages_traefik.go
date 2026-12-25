package networking

import (
	"fmt"
	"os"
	"path/filepath"

	config "codedock/backend/configs"
)

const errorPagesDynamicFile = "codedock-error-pages.yaml"

// ErrorPagesMiddlewareEnabled reports whether the local Traefik dynamic config
// directory is mounted into Traefik so file-provider error middleware is available.
func ErrorPagesMiddlewareEnabled() bool {
	return config.Get().Traefik.DockerHost == ""
}

// BuildTraefikErrorPagesYAML renders the Traefik dynamic configuration that routes
// /_codedock/errors to codedockd, defines gateway and catch-all error middlewares,
// and installs lowest-priority HTTP/HTTPS catch-all routers.
func BuildTraefikErrorPagesYAML(backendPort int) string {
	if backendPort <= 0 {
		backendPort = 8080
	}
	return fmt.Sprintf(`http:
  middlewares:
    codedock-error-pages:
      errors:
        status:
          - "502"
          - "503"
          - "504"
        service: "codedock-error-pages-svc"
        query: "/_codedock/errors/{status}"
    codedock-catchall-errors:
      errors:
        status:
          - "404"
          - "502"
          - "503"
          - "504"
        service: "codedock-error-pages-svc"
        query: "/_codedock/errors/{status}"
  routers:
    codedock-error-pages-router:
      rule: "PathPrefix(`+"`"+`/_codedock/errors`+"`"+`)"
      priority: 100000
      service: "codedock-error-pages-svc"
      entryPoints:
        - "web"
        - "websecure"
    codedock-catchall-http:
      rule: "PathPrefix(`+"`"+`/`+"`"+`)"
      priority: 1
      entryPoints:
        - "web"
      service: "codedock-noop"
      middlewares:
        - "codedock-catchall-errors"
    codedock-catchall-https:
      rule: "PathPrefix(`+"`"+`/`+"`"+`)"
      priority: 1
      entryPoints:
        - "websecure"
      service: "codedock-noop"
      tls: {}
      middlewares:
        - "codedock-catchall-errors"
  services:
    codedock-error-pages-svc:
      loadBalancer:
        servers:
          - url: "http://host.docker.internal:%d"
    codedock-noop:
      loadBalancer:
        servers: []
`, backendPort)
}

// EnsureTraefikErrorPages writes codedock-error-pages.yaml to the Traefik dynamic
// config directory when it is missing or out of date.
// When Traefik.DockerHost points to an external daemon, the local dynamic directory
// is not mounted into Traefik, so this is a no-op.
func EnsureTraefikErrorPages(dynamicDir string, backendPort int) error {
	if !ErrorPagesMiddlewareEnabled() {
		return nil
	}
	if dynamicDir == "" {
		dynamicDir = DynamicDir
	}
	if err := os.MkdirAll(dynamicDir, 0755); err != nil {
		return fmt.Errorf("create traefik dynamic dir: %w", err)
	}

	content := BuildTraefikErrorPagesYAML(backendPort)
	destPath := filepath.Join(dynamicDir, errorPagesDynamicFile)
	existing, err := os.ReadFile(destPath)
	if err == nil && string(existing) == content {
		return nil
	}
	return os.WriteFile(destPath, []byte(content), 0644)
}
