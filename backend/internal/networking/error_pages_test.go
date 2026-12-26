package networking

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	config "codedock/backend/configs"
)

func TestRenderErrorPageDefaultsAndStatuses(t *testing.T) {
	cases := []struct {
		kind      string
		wantCode  int
		wantTitle string
	}{
		{"404", http.StatusNotFound, "Page Not Found"},
		{"502", http.StatusBadGateway, "Bad Gateway"},
		{"503", http.StatusServiceUnavailable, "Service Unavailable"},
		{"504", http.StatusGatewayTimeout, "Gateway Timeout"},
		{"maintenance", http.StatusServiceUnavailable, "Under Maintenance"},
		{"unknown", http.StatusServiceUnavailable, "Service Unavailable"},
	}

	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			code, body := RenderErrorPage(tc.kind, "app.example.com:8443", "")
			if code != tc.wantCode {
				t.Fatalf("status = %d, want %d", code, tc.wantCode)
			}
			for _, substr := range []string{
				tc.wantTitle,
				"app.example.com",
				"Powered by <span>Codedock</span>",
				"prefers-color-scheme: dark",
				"noindex, nofollow",
				`class="mark"`,
			} {
				if !strings.Contains(body, substr) {
					t.Errorf("expected body to contain %q", substr)
				}
			}
			if strings.Contains(body, ":8443") {
				t.Errorf("expected port to be stripped from host display")
			}
		})
	}
}

func TestRenderErrorPageEscapesHostAndHandlesProxies(t *testing.T) {
	_, body := RenderErrorPage("503", `<script>alert(1)</script>.example.com:443, other.local`, "")
	if strings.Contains(body, "<script>") {
		t.Fatalf("unescaped script tag found in rendered HTML")
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;.example.com") {
		t.Fatalf("expected escaped primary host in rendered HTML")
	}
	if strings.Contains(body, "other.local") {
		t.Fatalf("expected only first X-Forwarded-Host value to be used")
	}

	info := ResolveErrorPage("502", "[::1]:8080")
	if info.Host != "::1" {
		t.Fatalf("expected IPv6 host %q, got %q", "::1", info.Host)
	}

	// Multi-byte UTF-8 truncation must preserve valid UTF-8 and stay within 253 bytes.
	utf8Host := strings.Repeat("é", 200)
	utf8Info := ResolveErrorPage("503", utf8Host)
	if !utf8.ValidString(utf8Info.Host) {
		t.Fatalf("expected valid UTF-8 after host truncation")
	}
	if len(utf8Info.Host) > 253 {
		t.Fatalf("expected truncated host <= 253 bytes, got %d", len(utf8Info.Host))
	}
}

func TestRenderErrorPageCustomOverrideAndValidation(t *testing.T) {
	custom := "<html><body><h1>Custom Down Page</h1></body></html>"
	code, body := RenderErrorPage("502", "app.example.com", custom)
	if code != http.StatusBadGateway || body != custom {
		t.Fatalf("expected custom HTML with 502, got code=%d body=%q", code, body)
	}

	_, body = RenderErrorPage("503", "app.example.com", "   \n  ")
	if !strings.Contains(body, "Powered by <span>Codedock</span>") {
		t.Fatalf("expected whitespace-only custom HTML to fall back to default")
	}

	oversized := strings.Repeat("a", MaxCustomErrorPageBytes+1)
	if err := ValidateCustomErrorPage(oversized); err == nil {
		t.Fatalf("expected ValidateCustomErrorPage to reject oversized HTML")
	}
	_, body = RenderErrorPage("503", "app.example.com", oversized)
	if !strings.Contains(body, "Powered by <span>Codedock</span>") {
		t.Fatalf("expected oversized custom HTML to fall back to default")
	}
}

func TestEnsureTraefikErrorPagesWritesAndUpdatesIdempotently(t *testing.T) {
	cfg := config.Get()
	prevDockerHost := cfg.Traefik.DockerHost
	cfg.Traefik.DockerHost = ""
	t.Cleanup(func() { cfg.Traefik.DockerHost = prevDockerHost })

	dir := t.TempDir()
	if err := EnsureTraefikErrorPages(dir, 9090); err != nil {
		t.Fatalf("first EnsureTraefikErrorPages failed: %v", err)
	}
	dest := filepath.Join(dir, errorPagesDynamicFile)
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read generated yaml: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"codedock-error-pages:",
		"codedock-catchall-errors:",
		"codedock-error-pages-router:",
		"codedock-catchall-http:",
		"codedock-catchall-https:",
		"http://host.docker.internal:9090",
		"/_codedock/errors/{status}",
		"servers: []",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("generated yaml missing %q:\n%s", want, content)
		}
	}
	if strings.Contains(content, `"404"`) {
		t.Errorf("catchall should not advertise 404 when codedock-noop emits 503:\n%s", content)
	}

	// Re-running with same port is a no-op.
	if err := EnsureTraefikErrorPages(dir, 9090); err != nil {
		t.Fatalf("second EnsureTraefikErrorPages failed: %v", err)
	}

	// Changing port updates the file.
	if err := EnsureTraefikErrorPages(dir, 8081); err != nil {
		t.Fatalf("port-update EnsureTraefikErrorPages failed: %v", err)
	}
	updated, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read updated yaml: %v", err)
	}
	if !strings.Contains(string(updated), "http://host.docker.internal:8081") {
		t.Fatalf("expected updated backend port in yaml:\n%s", updated)
	}
}
