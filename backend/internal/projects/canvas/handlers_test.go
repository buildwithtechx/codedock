package canvas

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

type canvasOpsStub struct {
	envID string
	req   any
}

func (s *canvasOpsStub) ListSummaries(context.Context, string) (any, error) { return nil, nil }
func (s *canvasOpsStub) GetSummary(context.Context, string) (any, error)    { return nil, nil }
func (s *canvasOpsStub) GetEnvironmentCanvas(context.Context, string) (any, error) {
	return nil, nil
}
func (s *canvasOpsStub) ApplyTopology(_ context.Context, envID string, req any) error {
	s.envID = envID
	s.req = req
	return nil
}
func (s *canvasOpsStub) ReadObservation(context.Context, any, string) (any, error) {
	return nil, nil
}

func TestApplyTopologyBindsTypedRequest(t *testing.T) {
	e := echo.New()
	ops := &canvasOpsStub{}
	h := NewCanvasHandler(ops)

	body := `{"revision":"rev-42","dependencies":[{"source":"db-1","target":"app-2","kind":"dependency"}]}`
	req := httptest.NewRequest(http.MethodPut, "/environments/env-9/canvas", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("env-9")

	if err := h.ApplyTopology(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if ops.envID != "env-9" {
		t.Fatalf("envID = %q, want env-9", ops.envID)
	}
	got, ok := ops.req.(TopologyApplyRequest)
	if !ok {
		t.Fatalf("forwarded req type = %T, want TopologyApplyRequest", ops.req)
	}
	if got.Revision != "rev-42" || len(got.Dependencies) != 1 {
		t.Fatalf("unexpected request: %+v", got)
	}
	edge := got.Dependencies[0]
	if edge.Source != "db-1" || edge.Target != "app-2" || edge.Kind != "dependency" {
		t.Fatalf("unexpected edge: %+v", edge)
	}
}

func TestApplyTopologyRejectsMalformedJSON(t *testing.T) {
	e := echo.New()
	ops := &canvasOpsStub{}
	h := NewCanvasHandler(ops)

	req := httptest.NewRequest(http.MethodPut, "/environments/env-9/canvas", strings.NewReader(`{"revision":123}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("env-9")

	if err := h.ApplyTopology(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if ops.envID != "" {
		t.Fatalf("expected service not to be called, got envID %q", ops.envID)
	}
}
