package compose

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

type spyComposeOps struct {
	ComposeStackOperations
	reviewProjectParam string
	reviewReqProjectID string
	saveProjectParam   string
	saveReqProjectID   string
}

func (s *spyComposeOps) Review(_ context.Context, projectID string, req any) (any, error) {
	s.reviewProjectParam = projectID
	if r, ok := req.(ComposeStackRequest); ok {
		s.reviewReqProjectID = r.ProjectID
	}
	return &ComposeReview{}, nil
}

func (s *spyComposeOps) Save(_ context.Context, projectID string, req any) (any, error) {
	s.saveProjectParam = projectID
	if r, ok := req.(ComposeStackRequest); ok {
		s.saveReqProjectID = r.ProjectID
	}
	return &ComposeStack{}, nil
}

func TestReviewAndSaveOverrideBodyProjectID(t *testing.T) {
	ops := &spyComposeOps{}
	h := NewComposeStackHandler(ops)
	e := echo.New()

	reqReview := httptest.NewRequest(http.MethodPost, "/api/projects/proj-route/stacks/review", bytes.NewBufferString(`{"projectId":"proj-other","name":"s"}`))
	reqReview.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	recReview := httptest.NewRecorder()
	cReview := e.NewContext(reqReview, recReview)
	cReview.SetParamNames("id")
	cReview.SetParamValues("proj-route")
	if err := h.Review(cReview); err != nil {
		t.Fatalf("Review failed: %v", err)
	}
	if recReview.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recReview.Code)
	}
	if ops.reviewProjectParam != "proj-route" || ops.reviewReqProjectID != "proj-route" {
		t.Fatalf("expected route project ID override, got param=%q req=%q", ops.reviewProjectParam, ops.reviewReqProjectID)
	}

	reqSave := httptest.NewRequest(http.MethodPost, "/api/projects/proj-route/stacks", bytes.NewBufferString(`{"projectId":"proj-other","name":"s"}`))
	reqSave.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	recSave := httptest.NewRecorder()
	cSave := e.NewContext(reqSave, recSave)
	cSave.SetParamNames("id")
	cSave.SetParamValues("proj-route")
	if err := h.Save(cSave); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if recSave.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recSave.Code)
	}
	if ops.saveProjectParam != "proj-route" || ops.saveReqProjectID != "proj-route" {
		t.Fatalf("expected route project ID override, got param=%q req=%q", ops.saveProjectParam, ops.saveReqProjectID)
	}
}
