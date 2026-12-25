package support

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type createBlockRequest struct {
	Kind   string `json:"kind"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

func (h *SupportHandler) ListBlocks(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	blocks, err := h.repo.ListBlocks(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"blocks": blocks})
}

func (h *SupportHandler) CreateBlock(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	var req createBlockRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	value := strings.ToLower(strings.TrimSpace(req.Value))
	if (kind != "email" && kind != "ip") || value == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "kind must be 'email' or 'ip' and value is required")
	}
	block := SupportBlock{
		Key:       blockKey(kind, value),
		Kind:      kind,
		Value:     value,
		Reason:    strings.TrimSpace(req.Reason),
		CreatedAt: time.Now().UTC(),
	}
	if err := h.repo.UpsertBlock(c.Request().Context(), block); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, block)
}

func (h *SupportHandler) DeleteBlock(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	key := strings.TrimSpace(c.Param("key"))
	if key == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Block key is required")
	}
	deleted, err := h.repo.DeleteBlock(c.Request().Context(), key)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if !deleted {
		return echo.NewHTTPError(http.StatusNotFound, "Block rule not found")
	}
	return c.NoContent(http.StatusNoContent)
}
