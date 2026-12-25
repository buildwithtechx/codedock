package security

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

type testUser struct {
	UserID string
	Role   string
}

type stubSecurityService struct {
	advisories *AdvisoriesResponse
	calls      []string
}

func (s *stubSecurityService) GetAdvisories(context.Context) (*AdvisoriesResponse, error) {
	s.calls = append(s.calls, "advisories")
	return s.advisories, nil
}
func (s *stubSecurityService) CheckProject(_ context.Context, projectID string, _ bool) (*ProjectSecurityResult, error) {
	s.calls = append(s.calls, "check:"+projectID)
	return &ProjectSecurityResult{ProjectID: projectID}, nil
}
func (s *stubSecurityService) GetProjectSecurity(_ context.Context, projectID string) (*ProjectSecurityResult, error) {
	s.calls = append(s.calls, "get:"+projectID)
	return &ProjectSecurityResult{ProjectID: projectID}, nil
}
func (s *stubSecurityService) SetProjectPolicy(_ context.Context, projectID string, _ bool) error {
	s.calls = append(s.calls, "policy:"+projectID)
	return nil
}
func (s *stubSecurityService) ApplyRemediation(_ context.Context, projectID, advisoryID, _ string, _, _ *string) (*RefreshAttempt, error) {
	s.calls = append(s.calls, "apply:"+projectID+":"+advisoryID)
	return &RefreshAttempt{ProjectID: projectID, AdvisoryID: advisoryID, Status: "queued"}, nil
}

type stubAccessChecker struct {
	perms map[string]map[string]string // userID -> projectID -> "" | "admin"
}

func (a *stubAccessChecker) HasPermission(_ context.Context, projectID, userID, _, permission string) bool {
	level, ok := a.perms[userID][projectID]
	return ok && (permission != "admin" || level == "admin")
}

func newSecContext(method, path, body string, user any, projectID string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if user != nil {
		c.Set("user", user)
	}
	if projectID != "" {
		c.SetParamNames("projectId")
		c.SetParamValues(projectID)
	}
	return c, rec
}

func TestNewHandler(t *testing.T) {
	h := NewHandler(nil)
	if h == nil {
		t.Fatal("expected NewHandler to return non-nil instance")
	}
}

func TestHandlerUnauthorizedContext(t *testing.T) {
	e := echo.New()
	h := NewHandler(nil)

	// GetAdvisories without auth
	req := httptest.NewRequest(http.MethodGet, "/updates/advisories", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.GetAdvisories(c)
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized, got %d", rec.Code)
	}

	// GetProjectSecurity without auth
	req = httptest.NewRequest(http.MethodGet, "/updates/proj-123/security", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("projectId")
	c.SetParamValues("proj-123")

	err = h.GetProjectSecurity(c)
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized, got %d", rec.Code)
	}
}

func TestSetPolicyRequestBinding(t *testing.T) {
	body := []byte(`{"autoRefresh":true}`)
	var req SetPolicyRequest
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("failed to unmarshal SetPolicyRequest: %v", err)
	}
	if !req.AutoRefresh {
		t.Error("expected autoRefresh to be true")
	}
}

func TestApplyRemediationRequestBinding(t *testing.T) {
	body := []byte(`{
		"advisoryId": "adv-101",
		"deploymentID": "dep-202",
		"serviceId": "svc-303"
	}`)
	var req ApplyRemediationRequest
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("failed to unmarshal ApplyRemediationRequest: %v", err)
	}
	if req.AdvisoryID != "adv-101" {
		t.Errorf("expected advisoryId adv-101, got %s", req.AdvisoryID)
	}
	if req.ServiceID == nil || *req.ServiceID != "svc-303" {
		t.Errorf("expected serviceId svc-303, got %+v", req.ServiceID)
	}
}

func TestRegisterRoutes(t *testing.T) {
	e := echo.New()
	g := e.Group("/api")
	h := NewHandler(nil)

	RegisterRoutes(g, h)

	routes := e.Routes()
	if len(routes) != 5 {
		t.Fatalf("expected 5 routes registered, got %d", len(routes))
	}
}

func TestProjectSecurityAuthorization(t *testing.T) {
	access := &stubAccessChecker{
		perms: map[string]map[string]string{
			"member-a": {"proj-a": ""},
			"admin-a":  {"proj-a": "admin"},
		},
	}

	callAll := func(t *testing.T, user any, projectID string, accessChecker AccessChecker, wantGet, wantCheck, wantPolicy, wantApply int) []string {
		t.Helper()
		svc := &stubSecurityService{}
		h := NewHandler(svc)
		h.SetAccessChecker(accessChecker)

		tests := []struct {
			name string
			fn   func(echo.Context) error
			meth string
			body string
			want int
		}{
			{"get", h.GetProjectSecurity, http.MethodGet, "", wantGet},
			{"check", h.CheckProject, http.MethodPost, "", wantCheck},
			{"policy", h.SetProjectPolicy, http.MethodPut, `{"autoRefresh":true}`, wantPolicy},
			{"apply", h.ApplyRemediation, http.MethodPost, `{"advisoryId":"adv-1","deploymentId":"dep-1"}`, wantApply},
		}
		for _, tc := range tests {
			c, rec := newSecContext(tc.meth, "/updates/"+projectID+"/security", tc.body, user, projectID)
			if err := tc.fn(c); err != nil {
				t.Fatalf("%s unexpected error: %v", tc.name, err)
			}
			if rec.Code != tc.want {
				t.Fatalf("%s status = %d, want %d (body: %s)", tc.name, rec.Code, tc.want, rec.Body.String())
			}
		}
		return svc.calls
	}

	// Cross-project access denied for member and admin of proj-a hitting proj-b
	if calls := callAll(t, testUser{UserID: "member-a", Role: "member"}, "proj-b", access, 403, 403, 403, 403); len(calls) != 0 {
		t.Fatalf("expected no service calls for unauthorized cross-project member, got %v", calls)
	}
	if calls := callAll(t, testUser{UserID: "admin-a", Role: "member"}, "proj-b", access, 403, 403, 403, 403); len(calls) != 0 {
		t.Fatalf("expected no service calls for unauthorized cross-project admin, got %v", calls)
	}
	// Fail-closed when access checker is nil
	if calls := callAll(t, testUser{UserID: "member-a", Role: "member"}, "proj-a", nil, 403, 403, 403, 403); len(calls) != 0 {
		t.Fatalf("expected no service calls when access checker nil, got %v", calls)
	}
	// Project member can read/check own project, cannot mutate policy or apply remediation
	if calls := callAll(t, testUser{UserID: "member-a", Role: "member"}, "proj-a", access, 200, 200, 403, 403); len(calls) != 2 {
		t.Fatalf("expected 2 service calls for project member, got %v", calls)
	}
	// Project admin can read, check, update policy, and apply remediation on own project
	if calls := callAll(t, testUser{UserID: "admin-a", Role: "member"}, "proj-a", access, 200, 200, 200, 200); len(calls) != 4 {
		t.Fatalf("expected 4 service calls for project admin, got %v", calls)
	}
	// Global admin can access any project
	if calls := callAll(t, testUser{UserID: "root", Role: "admin"}, "proj-b", access, 200, 200, 200, 200); len(calls) != 4 {
		t.Fatalf("expected 4 service calls for global admin, got %v", calls)
	}
	// API token scoped to proj-a cannot access proj-b even if role were elevated
	c, rec := newSecContext(http.MethodGet, "/updates/proj-b/security", "", testUser{UserID: "api-token:1", Role: "admin"}, "proj-b")
	c.Set("project_id", "proj-a")
	svc := &stubSecurityService{}
	h := NewHandler(svc)
	h.SetAccessChecker(access)
	if err := h.GetProjectSecurity(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusForbidden || len(svc.calls) != 0 {
		t.Fatalf("expected 403 and no calls for mismatched token project_id, got %d %v", rec.Code, svc.calls)
	}
}

func TestGetAdvisoriesTenantScoping(t *testing.T) {
	base := &AdvisoriesResponse{
		Revision:   1,
		Advisories: []SecurityAdvisory{{ID: "adv-1", Title: "Critical CVE", Severity: "critical"}},
		AffectedProjects: []ProjectSecurityResult{
			{ProjectID: "proj-a", DeploymentID: "dep-a"},
			{ProjectID: "proj-b", DeploymentID: "dep-b"},
		},
	}
	access := &stubAccessChecker{
		perms: map[string]map[string]string{
			"user-a": {"proj-a": ""},
		},
	}

	decode := func(t *testing.T, rec *httptest.ResponseRecorder) AdvisoriesResponse {
		t.Helper()
		var env struct {
			Data AdvisoriesResponse `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("unmarshal response: %v (body: %s)", err, rec.Body.String())
		}
		return env.Data
	}

	h := NewHandler(&stubSecurityService{advisories: base})
	h.SetAccessChecker(access)

	// Member of proj-a sees only proj-a
	c, rec := newSecContext(http.MethodGet, "/updates/advisories", "", testUser{UserID: "user-a", Role: "member"}, "")
	if err := h.GetAdvisories(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode(t, rec)
	if len(got.Advisories) != 1 || len(got.AffectedProjects) != 1 || got.AffectedProjects[0].ProjectID != "proj-a" {
		t.Fatalf("unexpected scoped advisories for user-a: %+v", got)
	}
	if len(base.AffectedProjects) != 2 {
		t.Fatal("handler mutated underlying service response")
	}

	// Global admin sees all projects
	c, rec = newSecContext(http.MethodGet, "/updates/advisories", "", testUser{UserID: "root", Role: "admin"}, "")
	if err := h.GetAdvisories(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got = decode(t, rec)
	if len(got.AffectedProjects) != 2 {
		t.Fatalf("expected global admin to see 2 projects, got %+v", got.AffectedProjects)
	}

	// Nil access checker fails closed (no affected projects leaked to non-admin)
	hNoAccess := NewHandler(&stubSecurityService{advisories: base})
	c, rec = newSecContext(http.MethodGet, "/updates/advisories", "", testUser{UserID: "user-a", Role: "member"}, "")
	if err := hNoAccess.GetAdvisories(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got = decode(t, rec)
	if got.AffectedProjects == nil || len(got.AffectedProjects) != 0 {
		t.Fatalf("expected empty non-nil affectedProjects when access checker nil, got %+v", got.AffectedProjects)
	}
}
