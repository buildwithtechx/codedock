package auth

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

func isSecureRequest(c echo.Context) bool {
	if c == nil || c.Request() == nil {
		return true
	}
	return c.Request().TLS != nil || strings.HasPrefix(strings.ToLower(c.Request().Header.Get("X-Forwarded-Proto")), "https")
}

func setAuthCookie(c echo.Context, token string) {
	c.SetCookie(&http.Cookie{
		Name:     "codedock_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(c),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   72 * 3600,
	})
}

func clearAuthCookie(c echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     "codedock_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(c),
		MaxAge:   -1,
	})
}

func setRefreshCookie(c echo.Context, refreshToken string) {
	c.SetCookie(&http.Cookie{
		Name:     "codedock_refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(c),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   30 * 24 * 3600,
	})
}

func clearRefreshCookie(c echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     "codedock_refresh_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(c),
		MaxAge:   -1,
	})
}

func HashAPIToken(token string) string {
	return token
}
