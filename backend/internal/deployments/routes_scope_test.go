package deployments

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestRegisterRoutesAppliesDeploymentScopeMiddleware(t *testing.T) {
	e := echo.New()
	g := e.Group("/api")

	var recorded []string
	recordScope := func(scope string) echo.MiddlewareFunc {
		return func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				recorded = append(recorded, scope)
				return c.NoContent(http.StatusForbidden)
			}
		}
	}

	RegisterRoutes(
		nil,
		g,
		&DeploymentHandler{},
		&LifecycleHandler{},
		&ArchiveHandler{},
		nil,
		nil,
		RouteMiddleware{RequireScope: recordScope},
	)

	cases := []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodGet, "/api/deployments", "deployments:read"},
		{http.MethodGet, "/api/deployments/d-1", "deployments:read"},
		{http.MethodGet, "/api/projects/p-1/deployments", "deployments:read"},
		{http.MethodGet, "/api/services/s-1/deployments", "deployments:read"},
		{http.MethodGet, "/api/services/s-1/previews", "deployments:read"},
		{http.MethodGet, "/api/services/s-1/metrics", "deployments:read"},
		{http.MethodGet, "/api/deployments/d-1/logs", "logs:read"},
		{http.MethodGet, "/api/deployments/d-1/explain", "deployments:read"},
		{http.MethodGet, "/api/projects/p-1/deployments/admission", "deployments:read"},
		{http.MethodPost, "/api/services/s-1/deploy", "deployments:trigger"},
		{http.MethodPost, "/api/projects/p-1/deploy", "deployments:trigger"},
		{http.MethodPost, "/api/deployments/d-1/rollback", "deployments:trigger"},
		{http.MethodPost, "/api/deployments/d-1/retry", "deployments:trigger"},
		{http.MethodPost, "/api/deployments/d-1/pin", "deployments:trigger"},
		{http.MethodPost, "/api/deployments/d-1/cancel", "deployments:trigger"},
		{http.MethodPost, "/api/deploy/archive", "deployments:trigger"},
	}

	for _, tc := range cases {
		recorded = nil
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s: expected 403 from middleware, got %d", tc.method, tc.path, rec.Code)
		}
		if len(recorded) != 1 || recorded[0] != tc.want {
			t.Fatalf("%s %s: expected scope %q, got %v", tc.method, tc.path, tc.want, recorded)
		}
	}
}
