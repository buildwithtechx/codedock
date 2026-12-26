package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/users"
)

func TestActionsHandler_Lifecycle(t *testing.T) {
	e := echo.New()
	handler := NewActionsHandler(newMemoryActionsRepo())

	// 1. List initial workflows (should be empty by default)
	req := httptest.NewRequest(http.MethodGet, "/actions/workflows", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	withUserClaims(c, "owner-1", users.UserRoleOwner)
	if err := handler.ListWorkflows(c); err != nil {
		t.Fatalf("unexpected ListWorkflows error: %v", err)
	}
	var wfResp struct {
		Data []*ActionWorkflow `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &wfResp); err != nil {
		t.Fatalf("failed to decode workflows: %v", err)
	}
	if len(wfResp.Data) != 0 {
		t.Fatalf("expected 0 workflows initially, got %d", len(wfResp.Data))
	}

	// 2. Create a new workflow
	createBody, _ := json.Marshal(CreateWorkflowRequest{
		Name:        "Deploy Production",
		Description: "Staged deployment pipeline",
		Trigger:     "manual",
		YAML:        "name: Deploy\non: workflow_dispatch\n",
	})
	req = httptest.NewRequest(http.MethodPost, "/actions/workflows", bytes.NewReader(createBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	if err := handler.CreateWorkflow(c); err != nil {
		t.Fatalf("unexpected CreateWorkflow error: %v", err)
	}
	var createdWf struct {
		Data ActionWorkflow `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &createdWf)
	if createdWf.Data.Name != "Deploy Production" {
		t.Fatalf("expected name 'Deploy Production', got %q", createdWf.Data.Name)
	}

	// 2b. Dispatch workflow to create a run
	req = httptest.NewRequest(http.MethodPost, "/actions/workflows/"+createdWf.Data.ID+"/dispatch", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(createdWf.Data.ID)
	withUserClaims(c, "owner-1", users.UserRoleOwner)
	if err := handler.DispatchWorkflow(c); err != nil {
		t.Fatalf("unexpected DispatchWorkflow error: %v", err)
	}

	// 3. List and get runs
	req = httptest.NewRequest(http.MethodGet, "/actions/runs", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	withUserClaims(c, "owner-1", users.UserRoleOwner)
	if err := handler.ListRuns(c); err != nil {
		t.Fatalf("unexpected ListRuns error: %v", err)
	}
	var runsResp struct {
		Data []*ActionRun `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &runsResp)
	if len(runsResp.Data) == 0 {
		t.Fatalf("expected dispatched run")
	}
	runID := runsResp.Data[0].ID

	// 4. Retry run
	req = httptest.NewRequest(http.MethodPost, "/actions/runs/"+runID+"/retry", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(runID)
	withUserClaims(c, "owner-1", users.UserRoleOwner)
	if err := handler.RetryRun(c); err != nil {
		t.Fatalf("unexpected RetryRun error: %v", err)
	}
	var retryResp struct {
		Data ActionRun `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &retryResp)
	if retryResp.Data.Status != "running" {
		t.Fatalf("expected status 'running', got %q", retryResp.Data.Status)
	}
	newRunID := retryResp.Data.ID

	// 5. Cancel run
	req = httptest.NewRequest(http.MethodPost, "/actions/runs/"+newRunID+"/cancel", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(newRunID)
	withUserClaims(c, "owner-1", users.UserRoleOwner)
	if err := handler.CancelRun(c); err != nil {
		t.Fatalf("unexpected CancelRun error: %v", err)
	}
	var cancelResp struct {
		Data ActionRun `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &cancelResp)
	if cancelResp.Data.Status != "cancelled" {
		t.Fatalf("expected status 'cancelled', got %q", cancelResp.Data.Status)
	}

	// 6. Inspect destination capabilities
	inspectBody, _ := json.Marshal(InspectDestinationRequest{ServerID: "srv-prod-1"})
	req = httptest.NewRequest(http.MethodPost, "/actions/runners/inspect", bytes.NewReader(inspectBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	if err := handler.InspectDestination(c); err != nil {
		t.Fatalf("unexpected InspectDestination error: %v", err)
	}

	// 7. Register a new runner
	runnerBody, _ := json.Marshal(CreateRunnerRequest{
		ServerID: "srv-prod-1",
		Name:     "ARM64 Native Runner",
		Mode:     "native",
		Labels:   []string{"arm64", "linux"},
		Enabled:  true,
	})
	req = httptest.NewRequest(http.MethodPost, "/actions/runners", bytes.NewReader(runnerBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	if err := handler.CreateRunner(c); err != nil {
		t.Fatalf("unexpected CreateRunner error: %v", err)
	}
	var runnerResp struct {
		Data ActionRunner `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &runnerResp)

	// 8. Reject duplicate runner on same server
	req = httptest.NewRequest(http.MethodPost, "/actions/runners", bytes.NewReader(runnerBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	if err := handler.CreateRunner(c); err == nil {
		t.Fatalf("expected conflict on duplicate runner, got nil")
	}

	// 9. Delete workflow, runner, and run
	req = httptest.NewRequest(http.MethodDelete, "/actions/workflows/"+createdWf.Data.ID, nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(createdWf.Data.ID)
	if err := handler.DeleteWorkflow(c); err != nil {
		t.Fatalf("unexpected DeleteWorkflow error: %v", err)
	}

	req = httptest.NewRequest(http.MethodDelete, "/actions/runners/"+runnerResp.Data.ID, nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(runnerResp.Data.ID)
	if err := handler.DeleteRunner(c); err != nil {
		t.Fatalf("unexpected DeleteRunner error: %v", err)
	}

	req = httptest.NewRequest(http.MethodDelete, "/actions/runs/"+runID, nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(runID)
	if err := handler.DeleteRun(c); err != nil {
		t.Fatalf("unexpected DeleteRun error: %v", err)
	}
}

func TestActionsWorkflowAuthorization(t *testing.T) {
	e := echo.New()
	repo := newMemoryActionsRepo()
	repo.workflows["wf-proj-1"] = &ActionWorkflow{ID: "wf-proj-1", ProjectID: "proj-1", Name: "Allowed WF"}
	repo.workflows["wf-proj-2"] = &ActionWorkflow{ID: "wf-proj-2", ProjectID: "proj-2", Name: "Denied WF"}
	repo.workflows["wf-global"] = &ActionWorkflow{ID: "wf-global", ProjectID: "", Name: "Global WF"}
	repo.runs["run-1"] = &ActionRun{ID: "run-1", WorkflowID: "wf-proj-1", Name: "Allowed Run"}
	repo.runs["run-2"] = &ActionRun{ID: "run-2", WorkflowID: "wf-proj-2", Name: "Denied Run"}
	repo.runs["run-g"] = &ActionRun{ID: "run-g", WorkflowID: "wf-global", Name: "Global Run"}

	handler := NewActionsHandler(repo)
	handler.SetAccessChecker(stubProjectAccess{allow: map[string]bool{"member-1:proj-1": true}})

	// ListWorkflows filters to only proj-1 for member-1
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/actions/workflows", nil), rec)
	withUserClaims(c, "member-1", users.UserRoleMember)
	if err := handler.ListWorkflows(c); err != nil {
		t.Fatalf("unexpected ListWorkflows error: %v", err)
	}
	var wfResp struct {
		Data []*ActionWorkflow `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &wfResp); err != nil {
		t.Fatalf("failed to decode workflows: %v", err)
	}
	if len(wfResp.Data) != 1 || wfResp.Data[0].ID != "wf-proj-1" {
		t.Fatalf("expected only wf-proj-1, got %+v", wfResp.Data)
	}

	// ListRuns filters to only run-1 for member-1
	rec = httptest.NewRecorder()
	c = e.NewContext(httptest.NewRequest(http.MethodGet, "/actions/runs", nil), rec)
	withUserClaims(c, "member-1", users.UserRoleMember)
	if err := handler.ListRuns(c); err != nil {
		t.Fatalf("unexpected ListRuns error: %v", err)
	}
	var runResp struct {
		Data []*ActionRun `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &runResp); err != nil {
		t.Fatalf("failed to decode runs: %v", err)
	}
	if len(runResp.Data) != 1 || runResp.Data[0].ID != "run-1" {
		t.Fatalf("expected only run-1, got %+v", runResp.Data)
	}

	// DispatchWorkflow denies wf-proj-2 and wf-global, allows wf-proj-1
	for _, tc := range []struct {
		wfID string
		code int
	}{
		{"wf-proj-2", http.StatusForbidden},
		{"wf-global", http.StatusForbidden},
		{"wf-proj-1", http.StatusOK},
	} {
		rec = httptest.NewRecorder()
		c = e.NewContext(httptest.NewRequest(http.MethodPost, "/actions/workflows/"+tc.wfID+"/dispatch", nil), rec)
		c.SetParamNames("id")
		c.SetParamValues(tc.wfID)
		withUserClaims(c, "member-1", users.UserRoleMember)
		err := handler.DispatchWorkflow(c)
		if tc.code == http.StatusOK {
			if err != nil {
				t.Fatalf("expected dispatch of %s to succeed, got %v", tc.wfID, err)
			}
		} else {
			he, ok := err.(*echo.HTTPError)
			if !ok || he.Code != tc.code {
				t.Fatalf("expected HTTP %d for %s, got %v", tc.code, tc.wfID, err)
			}
		}
	}
}

type countingProjectAccess struct {
	allow map[string]bool
	calls map[string]int
}

func (s *countingProjectAccess) HasPermission(_ context.Context, projectID, userID, _, _ string) bool {
	s.calls[projectID]++
	return s.allow[userID+":"+projectID]
}

func TestActionsListCachesProjectPermissionLookups(t *testing.T) {
	e := echo.New()
	repo := newMemoryActionsRepo()
	repo.workflows["wf-a1"] = &ActionWorkflow{ID: "wf-a1", ProjectID: "proj-a", Name: "A1"}
	repo.workflows["wf-a2"] = &ActionWorkflow{ID: "wf-a2", ProjectID: "proj-a", Name: "A2"}
	repo.workflows["wf-a3"] = &ActionWorkflow{ID: "wf-a3", ProjectID: "proj-a", Name: "A3"}
	repo.workflows["wf-b1"] = &ActionWorkflow{ID: "wf-b1", ProjectID: "proj-b", Name: "B1"}
	repo.workflows["wf-b2"] = &ActionWorkflow{ID: "wf-b2", ProjectID: "proj-b", Name: "B2"}
	repo.runs["run-a1"] = &ActionRun{ID: "run-a1", WorkflowID: "wf-a1", Name: "RA1"}
	repo.runs["run-b1"] = &ActionRun{ID: "run-b1", WorkflowID: "wf-b1", Name: "RB1"}

	checker := &countingProjectAccess{
		allow: map[string]bool{"member-1:proj-a": true},
		calls: map[string]int{},
	}
	handler := NewActionsHandler(repo)
	handler.SetAccessChecker(checker)

	// ListWorkflows should check each distinct project ID once.
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/actions/workflows", nil), rec)
	withUserClaims(c, "member-1", users.UserRoleMember)
	if err := handler.ListWorkflows(c); err != nil {
		t.Fatalf("unexpected ListWorkflows error: %v", err)
	}
	if checker.calls["proj-a"] != 1 || checker.calls["proj-b"] != 1 {
		t.Fatalf("expected 1 lookup per project in ListWorkflows, got %+v", checker.calls)
	}

	// ListRuns should also check each distinct project ID once.
	checker.calls = map[string]int{}
	rec = httptest.NewRecorder()
	c = e.NewContext(httptest.NewRequest(http.MethodGet, "/actions/runs", nil), rec)
	withUserClaims(c, "member-1", users.UserRoleMember)
	if err := handler.ListRuns(c); err != nil {
		t.Fatalf("unexpected ListRuns error: %v", err)
	}
	if checker.calls["proj-a"] != 1 || checker.calls["proj-b"] != 1 {
		t.Fatalf("expected 1 lookup per project in ListRuns, got %+v", checker.calls)
	}
}
