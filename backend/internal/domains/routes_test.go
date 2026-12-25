package domains

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestRegisterRoutesAppliesRoleMiddleware(t *testing.T) {
	e := echo.New()
	g := e.Group("/api")

	var recorded []string
	recordRole := func(kind string) func(string) echo.MiddlewareFunc {
		return func(role string) echo.MiddlewareFunc {
			return func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c echo.Context) error {
					recorded = append(recorded, kind+":"+role)
					return c.NoContent(http.StatusForbidden)
				}
			}
		}
	}

	RegisterRoutes(g, RoutesConfig{
		ProtectionHandler: NewRouteProtectionHandler(nil),
		RouteRuleHandler:  NewRouteRuleHandler(nil, nil),
		Middleware: RouteMiddleware{
			RequireProjectRole: recordRole("project"),
			RequireServiceRole: recordRole("service"),
		},
	})

	cases := []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodGet, "/api/projects/p-1/route-protection", "project:member"},
		{http.MethodPost, "/api/projects/p-1/route-protection", "project:admin"},
		{http.MethodGet, "/api/services/s-1/route-rules", "service:"},
		{http.MethodPost, "/api/services/s-1/route-rules", "service:admin"},
		{http.MethodPatch, "/api/services/s-1/route-rules/r-1", "service:admin"},
		{http.MethodDelete, "/api/services/s-1/route-rules/r-1", "service:admin"},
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
			t.Fatalf("%s %s: expected middleware %q, got %v", tc.method, tc.path, tc.want, recorded)
		}
	}
}

func TestRegisterRoutesAppliesDomainScopeMiddleware(t *testing.T) {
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

	RegisterRoutes(g, RoutesConfig{
		Handler:           NewDomainHandler(nil, nil, nil, nil, nil),
		ProtectionHandler: NewRouteProtectionHandler(nil),
		RouteRuleHandler:  NewRouteRuleHandler(nil, nil),
		Middleware: RouteMiddleware{
			RequireScope: recordScope,
		},
	})

	cases := []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodGet, "/api/domains", "domains:read"},
		{http.MethodGet, "/api/projects/p-1/domains", "domains:read"},
		{http.MethodGet, "/api/services/s-1/domains", "domains:read"},
		{http.MethodPost, "/api/services/s-1/domains", "domains:write"},
		{http.MethodDelete, "/api/domains/d-1", "domains:delete"},
		{http.MethodPost, "/api/domains/d-1/verify", "domains:write"},
		{http.MethodGet, "/api/domains/d-1/verify", "domains:read"},
		{http.MethodGet, "/api/projects/p-1/route-protection", "domains:read"},
		{http.MethodPost, "/api/projects/p-1/route-protection", "domains:write"},
		{http.MethodGet, "/api/services/s-1/route-rules", "domains:read"},
		{http.MethodPost, "/api/services/s-1/route-rules", "domains:write"},
		{http.MethodPatch, "/api/services/s-1/route-rules/r-1", "domains:write"},
		{http.MethodDelete, "/api/services/s-1/route-rules/r-1", "domains:delete"},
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
