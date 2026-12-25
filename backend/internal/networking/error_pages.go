package networking

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	// MaxCustomErrorPageBytes caps custom HTML stored in server_settings.proxy_error_page.
	MaxCustomErrorPageBytes = 256 * 1024

	// ErrorPagesMiddlewareRef is the Traefik middleware reference for app routers (502/503/504).
	ErrorPagesMiddlewareRef = "codedock-error-pages@file"

	// CatchallErrorsMiddlewareRef is the Traefik middleware reference for catch-all routers (404/502/503/504).
	CatchallErrorsMiddlewareRef = "codedock-catchall-errors@file"
)

//go:embed templates/proxy_error.html.tmpl
var errorPageTemplates embed.FS

var defaultErrorPageTemplate = template.Must(template.ParseFS(errorPageTemplates, "templates/proxy_error.html.tmpl"))

// ErrorPageInfo describes the resolved HTTP status and copy for a proxy error page.
type ErrorPageInfo struct {
	StatusCode int    `json:"code"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Host       string `json:"host,omitempty"`
}

// ValidateCustomErrorPage rejects custom proxy error HTML that exceeds MaxCustomErrorPageBytes.
func ValidateCustomErrorPage(rawHTML string) error {
	if len(rawHTML) > MaxCustomErrorPageBytes {
		return fmt.Errorf("custom proxy error page exceeds maximum size of %d bytes", MaxCustomErrorPageBytes)
	}
	return nil
}

// ResolveErrorPage maps a route status parameter and host header to safe display metadata.
func ResolveErrorPage(kind, rawHost string) ErrorPageInfo {
	host := sanitizeErrorPageHost(rawHost)
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "404":
		return ErrorPageInfo{
			StatusCode: http.StatusNotFound,
			Title:      "Page Not Found",
			Message:    "No application is configured for this domain yet.",
			Host:       host,
		}
	case "502":
		return ErrorPageInfo{
			StatusCode: http.StatusBadGateway,
			Title:      "Bad Gateway",
			Message:    "The application server is unreachable or returned an invalid response.",
			Host:       host,
		}
	case "504":
		return ErrorPageInfo{
			StatusCode: http.StatusGatewayTimeout,
			Title:      "Gateway Timeout",
			Message:    "The application server took too long to respond.",
			Host:       host,
		}
	case "maintenance":
		return ErrorPageInfo{
			StatusCode: http.StatusServiceUnavailable,
			Title:      "Under Maintenance",
			Message:    "This service is temporarily down for maintenance. Please check back shortly.",
			Host:       host,
		}
	case "503":
		return ErrorPageInfo{
			StatusCode: http.StatusServiceUnavailable,
			Title:      "Service Unavailable",
			Message:    "No active deployment is currently serving this domain. Please try again in a moment.",
			Host:       host,
		}
	default:
		return ErrorPageInfo{
			StatusCode: http.StatusServiceUnavailable,
			Title:      "Service Unavailable",
			Message:    "This service is temporarily unavailable. Please try again shortly.",
			Host:       host,
		}
	}
}

// RenderErrorPage returns the HTTP status code and HTML body for a branded proxy error page.
// If customHTML is non-empty and within MaxCustomErrorPageBytes, it is returned verbatim.
// Otherwise it renders the embedded Go html/template.
func RenderErrorPage(kind, rawHost, customHTML string) (int, string) {
	info := ResolveErrorPage(kind, rawHost)
	if trimmed := strings.TrimSpace(customHTML); trimmed != "" && len(customHTML) <= MaxCustomErrorPageBytes {
		return info.StatusCode, trimmed
	}
	var buf bytes.Buffer
	if err := defaultErrorPageTemplate.Execute(&buf, info); err != nil {
		return info.StatusCode, fmt.Sprintf("<!doctype html><title>%d</title><h1>%d</h1><p>Powered by Codedock</p>", info.StatusCode, info.StatusCode)
	}
	return info.StatusCode, buf.String()
}

func sanitizeErrorPageHost(raw string) string {
	// Respect the first entry when proxies send comma-separated X-Forwarded-Host values.
	host := strings.TrimSpace(strings.Split(raw, ",")[0])
	if host == "" {
		return ""
	}
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	host = strings.TrimSpace(host)
	var b strings.Builder
	for _, r := range host {
		if r < 0x20 || r == 0x7f {
			continue
		}
		if b.Len()+utf8.RuneLen(r) > 253 {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}
