package domains

import "github.com/labstack/echo/v4"

type RouteMiddleware struct {
	RequireProjectRole func(role string) echo.MiddlewareFunc
	RequireServiceRole func(role string) echo.MiddlewareFunc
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

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	if cfg.Handler != nil {
		g.GET("/domains", cfg.Handler.ListAll)
		g.GET("/projects/:id/domains", cfg.Handler.ListByProject, withRoleMw(cfg.Middleware.RequireProjectRole, "member")...)
		g.GET("/services/:id/domains", cfg.Handler.ListByService)
		g.POST("/services/:id/domains", cfg.Handler.Create)
		g.DELETE("/domains/:id", cfg.Handler.Delete)
		g.POST("/domains/:id/verify", cfg.Handler.Verify)
		g.GET("/domains/:id/verify", cfg.Handler.Verify)
	}

	if cfg.ProtectionHandler != nil {
		g.GET("/projects/:id/route-protection", cfg.ProtectionHandler.List, withRoleMw(cfg.Middleware.RequireProjectRole, "member")...)
		g.POST("/projects/:id/route-protection", cfg.ProtectionHandler.Change, withRoleMw(cfg.Middleware.RequireProjectRole, "admin")...)
	}

	if cfg.RouteRuleHandler != nil {
		g.GET("/services/:serviceId/route-rules", cfg.RouteRuleHandler.List, withRoleMw(cfg.Middleware.RequireServiceRole, "")...)
		g.POST("/services/:serviceId/route-rules", cfg.RouteRuleHandler.Create, withRoleMw(cfg.Middleware.RequireServiceRole, "admin")...)
		g.PATCH("/services/:serviceId/route-rules/:ruleId", cfg.RouteRuleHandler.Update, withRoleMw(cfg.Middleware.RequireServiceRole, "admin")...)
		g.DELETE("/services/:serviceId/route-rules/:ruleId", cfg.RouteRuleHandler.Delete, withRoleMw(cfg.Middleware.RequireServiceRole, "admin")...)
	}
}

func RegisterEdgeAuthRoutes(e *echo.Echo, handler *EdgeAuthHandler) {
	if handler != nil {
		e.GET("/api/v1/edge/auth", handler.Verify)
		e.GET("/_codedock/access", handler.LoginForm)
		e.POST("/_codedock/access", handler.Login)
	}
}
