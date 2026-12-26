package servers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/monitoring/observability"
	"codedock/backend/internal/utils"
)

func (h *Handler) StreamMonitor(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	serverID := c.QueryParam("serverId")
	if serverID == "" {
		return utils.Error(c, http.StatusBadRequest, "serverId query parameter required")
	}

	format := c.QueryParam("format")
	if format == "" {
		format = "stats"
	}
	if format != "stats" && format != "usage" {
		return utils.Error(c, http.StatusBadRequest, "invalid monitor format: expected 'stats' or 'usage'")
	}

	server, err := h.service.GetServer(c.Request().Context(), serverID, userID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if server == nil {
		return utils.Error(c, http.StatusNotFound, "server not found")
	}

	w := c.Response().Writer
	flusher, ok := w.(http.Flusher)
	if !ok {
		return utils.Error(c, http.StatusInternalServerError, "streaming unsupported")
	}
	c.Response().Header().Set(echo.HeaderContentType, "text/event-stream")
	c.Response().Header().Set(echo.HeaderCacheControl, "no-cache")
	c.Response().Header().Set(echo.HeaderConnection, "keep-alive")
	c.Response().WriteHeader(http.StatusOK)
	flusher.Flush()

	emitSample := func() error {
		raw := observability.GetHostMetricsPayload()
		if format == "stats" {
			fmt.Fprintf(w, "event: stats\ndata: %s\n\n", string(raw))
			flusher.Flush()
			return nil
		}

		var metrics struct {
			CPUUsagePercentage float64 `json:"cpu_usage_percentage"`
			MemoryUsageBytes   uint64  `json:"memory_usage_bytes"`
			MemoryLimitBytes   uint64  `json:"memory_limit_bytes"`
			DiskUsageBytes     uint64  `json:"disk_usage_bytes"`
			DiskTotalBytes     uint64  `json:"disk_total_bytes"`
		}
		_ = json.Unmarshal(raw, &metrics)

		var memAvail uint64
		if metrics.MemoryLimitBytes > metrics.MemoryUsageBytes {
			memAvail = metrics.MemoryLimitBytes - metrics.MemoryUsageBytes
		}
		var diskAvail uint64
		if metrics.DiskTotalBytes > metrics.DiskUsageBytes {
			diskAvail = metrics.DiskTotalBytes - metrics.DiskUsageBytes
		}

		usage := map[string]any{
			"measuredAt":        time.Now().UTC().Format(time.RFC3339Nano),
			"cpuPercent":        metrics.CPUUsagePercentage,
			"memoryUsedMb":      metrics.MemoryUsageBytes / (1024 * 1024),
			"memoryAvailableMb": memAvail / (1024 * 1024),
			"diskUsedMb":        metrics.DiskUsageBytes / (1024 * 1024),
			"diskAvailableMb":   diskAvail / (1024 * 1024),
			"diskTotalMb":       metrics.DiskTotalBytes / (1024 * 1024),
		}
		encoded, _ := json.Marshal(usage)
		fmt.Fprintf(w, "event: usage\ndata: %s\n\n", string(encoded))
		flusher.Flush()
		return nil
	}

	if err := emitSample(); err != nil {
		return nil
	}

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	ctx := c.Request().Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := emitSample(); err != nil {
				return nil
			}
		}
	}
}

func (h *Handler) GetComponents(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "server id required")
	}

	server, err := h.service.GetServer(c.Request().Context(), id, userID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if server == nil {
		return utils.Error(c, http.StatusNotFound, "server not found")
	}

	runner := h.hostRunner
	if runner == nil {
		runner = NewDefaultHostRunner(nil)
	}
	components, err := probeComponents(c.Request().Context(), runner, server)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return utils.Error(c, http.StatusGatewayTimeout, "server component probe timed out")
		}
		return utils.Error(c, http.StatusBadGateway, fmt.Sprintf("failed to probe server components: %v", err))
	}

	return utils.Success(c, "Components retrieved", components)
}

func (h *Handler) ScanPorts(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "server id required")
	}

	server, err := h.service.GetServer(c.Request().Context(), id, userID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if server == nil {
		return utils.Error(c, http.StatusNotFound, "server not found")
	}

	runner := h.hostRunner
	if runner == nil {
		runner = NewDefaultHostRunner(nil)
	}
	listeners, err := probeListeningPorts(c.Request().Context(), runner, server)
	if err != nil {
		return utils.Error(c, http.StatusBadGateway, fmt.Sprintf("failed to scan server ports: %v", err))
	}

	res := ServerPortScanResult{
		Scanned:   true,
		ServerID:  id,
		Listeners: listeners,
	}

	return utils.Success(c, "Port scan completed", res)
}

func (h *Handler) GetRateLimit(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "server id required")
	}

	res := ServerRateLimitConfig{
		RPS:       50,
		Burst:     20,
		Whitelist: []string{},
	}
	return utils.Success(c, "Rate limit retrieved", res)
}

func (h *Handler) UpdateRateLimit(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "server id required")
	}

	var req ServerRateLimitConfig
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid payload")
	}

	if req.RPS < 0 {
		req.RPS = 50
	}
	if req.Burst < 0 {
		req.Burst = 20
	}
	if req.Whitelist == nil {
		req.Whitelist = []string{}
	}

	return utils.Success(c, "Rate limit updated", req)
}
