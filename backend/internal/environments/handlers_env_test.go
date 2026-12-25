package environments

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

type memVarRepo struct {
	vars map[string]string
}

func (m *memVarRepo) GetVars(context.Context, string) (map[string]string, error) {
	return m.vars, nil
}
func (m *memVarRepo) SetVar(_ context.Context, _, key, value string) error {
	if m.vars == nil {
		m.vars = map[string]string{}
	}
	m.vars[key] = value
	return nil
}

func TestSetVarsAcceptsNestedFlatAndRejectsMetadataOnly(t *testing.T) {
	vars := &memVarRepo{}
	svc := NewEnvironmentService(nil, vars)
	h := NewEnvironmentHandler(svc, nil, nil)
	e := echo.New()

	call := func(body string) (int, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/api/projects/p1/env", bytes.NewBufferString(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues("p1")
		c.Set("user", struct{ UserID, Role string }{UserID: "u1", Role: "admin"})
		if err := h.SetVars(c); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	// 1. Flat single secret variable payload must NOT store metadata keys.
	code, out := call(`{"key":"MY_FLAG","value":"supersecret","isSecret":true,"environmentId":"env-1"}`)
	if code != http.StatusOK {
		t.Fatalf("flat payload status=%d out=%v", code, out)
	}
	if vars.vars["MY_FLAG"] != "supersecret" {
		t.Fatalf("expected MY_FLAG saved, got %+v", vars.vars)
	}
	for _, bad := range []string{"key", "value", "isSecret", "environmentId"} {
		if _, exists := vars.vars[bad]; exists {
			t.Fatalf("metadata key %q must not be stored: %+v", bad, vars.vars)
		}
	}
	if data := out["data"].(map[string]any); data["MY_FLAG"] != "********" {
		t.Fatalf("expected secret value redacted in response, got %v", data["MY_FLAG"])
	}

	// 2. Nested variables payload redacts sensitive key names.
	code, out = call(`{"variables":{"PUBLIC_MODE":"demo","API_TOKEN":"tok-123"}}`)
	if code != http.StatusOK {
		t.Fatalf("nested payload status=%d out=%v", code, out)
	}
	if data := out["data"].(map[string]any); data["PUBLIC_MODE"] != "demo" || data["API_TOKEN"] != "********" {
		t.Fatalf("unexpected nested response: %v", data)
	}

	// 3. Metadata-only flat payload must fail with 400.
	code, _ = call(`{"isSecret":true,"environmentId":"env-1"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 for metadata-only payload, got %d", code)
	}
}
