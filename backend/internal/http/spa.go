package http

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"

	"codedock/apps/dashboard"
	"codedock/backend/internal/config"
)

const (
	errDashboardNotBuilt = "Dashboard not built. Please run 'npm run build' in the dashboard."
	headerCacheControl   = "Cache-Control"
	cacheNoStore         = "no-cache, no-store, must-revalidate"
	cacheImmutable       = "public, max-age=31536000, immutable"
	cacheStandard        = "public, max-age=3600"
)

func init() {
	mime.AddExtensionType(".js", "application/javascript")
	mime.AddExtensionType(".css", "text/css")
	mime.AddExtensionType(".svg", "image/svg+xml")
}

// SetupSPAFallback sets up static dashboard serving or embedded dashboard handlers.
func SetupSPAFallback(e *echo.Echo) {
	staticDir := config.Get().Server.StaticDir

	if staticDir != "" {
		if stat, err := os.Stat(staticDir); err == nil && stat.IsDir() {
			e.GET("/*", func(c echo.Context) error {
				path := filepath.Join(staticDir, filepath.Clean(c.Request().URL.Path))
				if _, err := os.Stat(path); os.IsNotExist(err) {
					return c.File(filepath.Join(staticDir, "index.html"))
				}
				return c.File(path)
			})
			return
		}
	}

	e.GET("/*", handleEmbeddedDashboard)
}

func handleEmbeddedDashboard(c echo.Context) error {
	reqPath := filepath.Clean(c.Request().URL.Path)
	reqPath = strings.TrimPrefix(reqPath, "/")
	if reqPath == "" || reqPath == "." {
		reqPath = "index.html"
	}

	content, err := dashboard.DistFS.ReadFile("dist/" + reqPath)
	if err != nil {
		indexContent, err := dashboard.DistFS.ReadFile("dist/index.html")
		if err != nil {
			return c.String(http.StatusNotFound, errDashboardNotBuilt)
		}
		c.Response().Header().Set(headerCacheControl, cacheNoStore)
		return c.HTMLBlob(http.StatusOK, indexContent)
	}

	contentType := mime.TypeByExtension(filepath.Ext(reqPath))
	if contentType == "" {
		contentType = http.DetectContentType(content)
	}

	if strings.HasPrefix(reqPath, "assets/") {
		c.Response().Header().Set(headerCacheControl, cacheImmutable)
	} else {
		c.Response().Header().Set(headerCacheControl, cacheStandard)
	}

	return c.Blob(http.StatusOK, contentType, content)
}
