package security

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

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

	// Project API token sees only its own project in advisories
	c, rec = newSecContext(http.MethodGet, "/updates/advisories", "", testUser{UserID: "api-token:1", Role: "token"}, "")
	c.Set("project_id", "proj-a")
	if err := hNoAccess.GetAdvisories(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got = decode(t, rec)
	if len(got.AffectedProjects) != 1 || got.AffectedProjects[0].ProjectID != "proj-a" {
		t.Fatalf("expected token to see only proj-a, got %+v", got.AffectedProjects)
	}
}
