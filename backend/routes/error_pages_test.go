package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestErrorPageRouteReturnsHTMLAndJSON(t *testing.T) {
	e := echo.New()
	registerErrorPageRoute(e, nil)

	// HTML response (browser-style Accept header)
	req := httptest.NewRequest(http.MethodGet, "/_codedock/errors/502", nil)
	req.Header.Set("X-Forwarded-Host", "demo.example.com:443")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("HTML status = %d, want 502", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("expected text/html content type, got %q", rec.Header().Get("Content-Type"))
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("expected Cache-Control no-store, got %q", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options nosniff, got %q", got)
	}
	if got := rec.Header().Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'none'") {
		t.Fatalf("expected restrictive Content-Security-Policy header, got %q", got)
	}
	if !strings.Contains(rec.Body.String(), "demo.example.com") || !strings.Contains(rec.Body.String(), "Bad Gateway") {
		t.Fatalf("unexpected HTML body: %s", rec.Body.String())
	}

	// JSON response (API client Accept header)
	req = httptest.NewRequest(http.MethodGet, "/_codedock/errors/503", nil)
	req.Header.Set("X-Forwarded-Host", "api.example.com")
	req.Header.Set("Accept", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("JSON status = %d, want 503", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode JSON response: %v", err)
	}
	if payload["code"] != float64(503) || payload["host"] != "api.example.com" || payload["status"] != "error" {
		t.Fatalf("unexpected JSON payload: %#v", payload)
	}

	// Query host fallback (used by Settings UI live preview when X-Forwarded-Host is absent)
	req = httptest.NewRequest(http.MethodGet, "/_codedock/errors/maintenance?host=preview.example.com", nil)
	req.Header.Set("Accept", "text/html")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "preview.example.com") {
		t.Fatalf("expected query host preview HTML, got code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Quality-weight negotiation
	if prefersJSON("application/json;q=0.5, text/html;q=0.9") {
		t.Fatalf("expected text/html with higher q-value to win")
	}
	if !prefersJSON("text/html;q=0.2, application/json;q=0.8") {
		t.Fatalf("expected application/json with higher q-value to win")
	}
	if prefersJSON("application/json;q=0") {
		t.Fatalf("expected q=0 to reject JSON")
	}
}
