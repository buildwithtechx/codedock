package vars

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

type mockServiceWithProject struct {
	*mockService
	projects map[string]string
}

func (m *mockServiceWithProject) GetServiceProjectID(_ context.Context, serviceID string) (string, error) {
	return m.projects[serviceID], nil
}

type projectAccessChecker struct {
	allowedRead  map[string]bool
	allowedAdmin map[string]bool
}

func (p *projectAccessChecker) HasPermission(_ context.Context, projectID, _, _, permission string) bool {
	if permission == "admin" {
		return p.allowedAdmin[projectID]
	}
	return p.allowedRead[projectID]
}

func (p *projectAccessChecker) AccessibleServiceIDs(context.Context, string, string) (map[string]bool, error) {
	// Mirror production AppAccessChecker stub returning empty map.
	return map[string]bool{}, nil
}

func TestVariableRoutes_NonAdminUsesProjectPermissionFallback(t *testing.T) {
	e := echo.New()
	svc := &mockServiceWithProject{
		mockService: newMockService(),
		projects:    map[string]string{"srv-1": "proj-1", "srv-2": "proj-2"},
	}
	ac := &projectAccessChecker{
		allowedRead:  map[string]bool{"proj-1": true},
		allowedAdmin: map[string]bool{},
	}
	h := NewVariableHandler(svc, ac)
	g := e.Group("", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("user", struct {
				UserID string
				Role   string
			}{UserID: "member-1", Role: "member"})
			return next(c)
		}
	})
	RegisterRoutes(g, h)

	// Member can list vars on proj-1 even though AccessibleServiceIDs is empty.
	req := httptest.NewRequest(http.MethodGet, "/services/srv-1/variables", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for member list on proj-1, got %d: %s", rec.Code, rec.Body.String())
	}

	// Member cannot create vars without admin permission on proj-1.
	req = httptest.NewRequest(http.MethodPost, "/services/srv-1/variables", strings.NewReader(`{"key":"K","value":"V"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin create, got %d: %s", rec.Code, rec.Body.String())
	}

	// Member cannot list vars on proj-2.
	req = httptest.NewRequest(http.MethodGet, "/services/srv-2/variables", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unauthorized project, got %d: %s", rec.Code, rec.Body.String())
	}

	// Project admin can create vars on proj-1.
	ac.allowedAdmin["proj-1"] = true
	req = httptest.NewRequest(http.MethodPost, "/services/srv-1/variables", strings.NewReader(`{"key":"K","value":"V"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for project admin create, got %d: %s", rec.Code, rec.Body.String())
	}
}
