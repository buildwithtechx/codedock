package networks

import (
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(authGroup *echo.Group, h *ServerNetworksHandler, adminMw echo.MiddlewareFunc, readMw ...echo.MiddlewareFunc) {
	if h == nil {
		return
	}
	var admin []echo.MiddlewareFunc
	if adminMw != nil {
		admin = append(admin, adminMw)
	}
	var read []echo.MiddlewareFunc
	for _, m := range readMw {
		if m != nil {
			read = append(read, m)
		}
	}
	authGroup.GET("/system/networks", h.List, read...)
	authGroup.GET("/system/networks/:id", h.Get, read...)
	authGroup.POST("/system/networks", h.Create, admin...)
	authGroup.PUT("/system/networks/:id/access", h.ReviseAccess, admin...)
	authGroup.DELETE("/system/networks/:id", h.Delete, admin...)
	authGroup.GET("/system/networks/operations/:operationId/watchdog", h.GetWatchdog, read...)
	authGroup.POST("/system/networks/operations/:operationId/watchdog/commit", h.CommitWatchdog, admin...)
	authGroup.POST("/system/networks/operations/:operationId/watchdog/rollback", h.RollbackWatchdog, admin...)
}
