package volumes

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *VolumeHandler) {
	if h == nil {
		return
	}
	g.GET("/services/:id/volumes", h.List)
	g.POST("/services/:id/volumes", h.Create)
	g.DELETE("/services/:id/volumes/:volumeId", h.Delete)
	g.POST("/services/:id/volumes/:volumeId/empty", h.EmptyVolume)
}
