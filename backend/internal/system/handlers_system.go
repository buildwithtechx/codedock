package system

import (
	"crypto/subtle"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/config"
	"codedock/backend/internal/utils"
)

type SystemHandler struct {
	service     SystemOperations
	adminFinder FoundingAdminFinder
	tokenGen    TokenGenerator
}

func NewSystemHandler(s SystemOperations, adminFinder FoundingAdminFinder, tokenGen TokenGenerator) *SystemHandler {
	return &SystemHandler{
		service:     s,
		adminFinder: adminFinder,
		tokenGen:    tokenGen,
	}
}

func (h *SystemHandler) GetStats(c echo.Context) error {
	stats, err := h.service.GetStats(c.Request().Context())
	if err != nil {
		return utils.Error(c, 500, "failed to get system stats")
	}
	return utils.Success(c, "System stats", stats)
}

func (h *SystemHandler) Restart(c echo.Context) error {
	go func() {
		if _, err := exec.LookPath("docker"); err == nil {
			exec.Command("docker", "restart", "codedock-control-plane").Start()
		} else {
			if p, err := os.FindProcess(os.Getpid()); err == nil {
				_ = p.Signal(syscall.SIGTERM)
			}
		}
	}()
	return utils.Success(c, "Restart initiated", map[string]string{"status": "restarting"})
}

func (h *SystemHandler) Cleanup(c echo.Context) error {
	if err := h.service.Cleanup(c.Request().Context()); err != nil {
		return utils.Error(c, 500, "Cleanup failed")
	}
	return utils.Success(c, "System cleanup completed successfully", nil)
}

func (h *SystemHandler) CreateLocalCLISession(c echo.Context) error {
	if config.Get().Cloud.Enabled {
		return echo.NewHTTPError(http.StatusNotFound, "Not available in cloud mode")
	}

	internalToken := os.Getenv("CODEDOCK_INTERNAL_TOKEN")
	if internalToken == "" {
		internalToken = config.Get().Security.JWTSecret
	}
	reqToken := c.Request().Header.Get("X-Internal-Token")
	if reqToken == "" {
		reqToken = c.Request().Header.Get("X-Codedock-Internal-Token")
	}
	if internalToken == "" || reqToken == "" || subtle.ConstantTimeCompare([]byte(reqToken), []byte(internalToken)) != 1 {
		return echo.NewHTTPError(http.StatusUnauthorized, "The installation's operator credential is required")
	}

	if c.Request().Header.Get("Origin") != "" || c.Request().Header.Get("Sec-Fetch-Site") != "" {
		return echo.NewHTTPError(http.StatusForbidden, "Local CLI authentication is not available to browsers")
	}

	if h.adminFinder == nil || h.tokenGen == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "authentication service unavailable")
	}

	id, email, role, verified, totp, err := h.adminFinder.FindFoundingAdmin(c.Request().Context())
	if err != nil || id == "" || role != "admin" {
		return echo.NewHTTPError(http.StatusConflict, "No local administrator is available. Complete Codedock setup first.")
	}

	token, err := h.tokenGen.GenerateCLIToken(id, email, role, verified, totp)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to mint CLI session token")
	}

	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, map[string]string{
		"token":     token,
		"expiresAt": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
	})
}
