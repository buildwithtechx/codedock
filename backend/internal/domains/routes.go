package domains

import "github.com/labstack/echo/v4"

type RoutesConfig struct {
	Handler           *DomainHandler
	ProtectionHandler *RouteProtectionHandler
	RouteRuleHandler  *RouteRuleHandler
}

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	if cfg.Handler != nil {
		g.GET("/domains", cfg.Handler.ListAll)
		g.GET("/projects/:id/domains", cfg.Handler.ListByProject)
		g.GET("/services/:id/domains", cfg.Handler.ListByService)
		g.POST("/services/:id/domains", cfg.Handler.Create)
		g.DELETE("/domains/:id", cfg.Handler.Delete)
		g.POST("/domains/:id/verify", cfg.Handler.Verify)
		g.GET("/domains/:id/verify", cfg.Handler.Verify)
	}

	if cfg.ProtectionHandler != nil {
		g.GET("/projects/:id/route-protection", cfg.ProtectionHandler.List)
		g.POST("/projects/:id/route-protection", cfg.ProtectionHandler.Change)
	}

	if cfg.RouteRuleHandler != nil {
		g.GET("/services/:serviceId/route-rules", cfg.RouteRuleHandler.List)
		g.POST("/services/:serviceId/route-rules", cfg.RouteRuleHandler.Create)
		g.PATCH("/services/:serviceId/route-rules/:ruleId", cfg.RouteRuleHandler.Update)
		g.DELETE("/services/:serviceId/route-rules/:ruleId", cfg.RouteRuleHandler.Delete)
	}
}

func RegisterEdgeAuthRoutes(e *echo.Echo, handler *EdgeAuthHandler) {
	if handler != nil {
		e.GET("/api/v1/edge/auth", handler.Verify)
		e.GET("/_codedock/access", handler.LoginForm)
		e.POST("/_codedock/access", handler.Login)
	}
}
