package domains

import (
	"codedock/backend/internal/utils"
	"github.com/labstack/echo/v4"
)

type RouteMiddleware struct {
	RequireProjectRole func(role string) echo.MiddlewareFunc
	RequireServiceRole func(role string) echo.MiddlewareFunc
	RequireScope       func(scope string) echo.MiddlewareFunc
}

type RoutesConfig struct {
	Handler           *DomainHandler
	ProtectionHandler *RouteProtectionHandler
	RouteRuleHandler  *RouteRuleHandler
	Middleware        RouteMiddleware
}

func withRoleMw(fn func(string) echo.MiddlewareFunc, role string) []echo.MiddlewareFunc {
	if fn == nil {
		return nil
	}
	if mw := fn(role); mw != nil {
		return []echo.MiddlewareFunc{mw}
	}
	return nil
}

func combineMw(mws ...[]echo.MiddlewareFunc) []echo.MiddlewareFunc {
	var out []echo.MiddlewareFunc
	for _, list := range mws {
		out = append(out, list...)
	}
	return out
}

func roleOrTokenMember(fn func(string) echo.MiddlewareFunc, adminRole, tokenRole string) []echo.MiddlewareFunc {
	if fn == nil {
		return nil
	}
	adminMw := fn(adminRole)
	memberMw := fn(tokenRole)
	if adminMw == nil && memberMw == nil {
		return nil
	}
	return []echo.MiddlewareFunc{func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if _, role, ok := utils.ExtractUser(c); ok && (role == "token" || role == "api") {
				if memberMw != nil {
					return memberMw(next)(c)
				}
				return next(c)
			}
			if adminMw != nil {
				return adminMw(next)(c)
			}
			return next(c)
		}
	}}
}

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	readScope := withRoleMw(cfg.Middleware.RequireScope, "domains:read")
	writeScope := withRoleMw(cfg.Middleware.RequireScope, "domains:write")
	deleteScope := withRoleMw(cfg.Middleware.RequireScope, "domains:delete")
	projectMember := withRoleMw(cfg.Middleware.RequireProjectRole, "member")
	projectMutate := roleOrTokenMember(cfg.Middleware.RequireProjectRole, "admin", "member")
	serviceMutate := roleOrTokenMember(cfg.Middleware.RequireServiceRole, "admin", "")

	if cfg.Handler != nil {
		g.GET("/domains", cfg.Handler.ListAll, readScope...)
		g.GET("/projects/:id/domains", cfg.Handler.ListByProject, combineMw(readScope, projectMember)...)
		g.GET("/services/:id/domains", cfg.Handler.ListByService, readScope...)
		g.POST("/services/:id/domains", cfg.Handler.Create, writeScope...)
		g.DELETE("/domains/:id", cfg.Handler.Delete, deleteScope...)
		g.POST("/domains/:id/verify", cfg.Handler.Verify, writeScope...)
		g.GET("/domains/:id/verify", cfg.Handler.Verify, readScope...)
	}

	if cfg.ProtectionHandler != nil {
		g.GET("/projects/:id/route-protection", cfg.ProtectionHandler.List, combineMw(readScope, projectMember)...)
		g.POST("/projects/:id/route-protection", cfg.ProtectionHandler.Change, combineMw(writeScope, projectMutate)...)
	}

	if cfg.RouteRuleHandler != nil {
		g.GET("/services/:serviceId/route-rules", cfg.RouteRuleHandler.List, combineMw(readScope, withRoleMw(cfg.Middleware.RequireServiceRole, ""))...)
		g.POST("/services/:serviceId/route-rules", cfg.RouteRuleHandler.Create, combineMw(writeScope, serviceMutate)...)
		g.PATCH("/services/:serviceId/route-rules/:ruleId", cfg.RouteRuleHandler.Update, combineMw(writeScope, serviceMutate)...)
		g.DELETE("/services/:serviceId/route-rules/:ruleId", cfg.RouteRuleHandler.Delete, combineMw(deleteScope, serviceMutate)...)
	}
}

func RegisterEdgeAuthRoutes(e *echo.Echo, handler *EdgeAuthHandler) {
	if handler != nil {
		e.GET("/api/v1/edge/auth", handler.Verify)
		e.GET("/_codedock/access", handler.LoginForm)
		e.POST("/_codedock/access", handler.Login)
	}
}
