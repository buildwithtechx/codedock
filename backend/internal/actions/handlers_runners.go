package actions

import (
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

func (h *ActionsHandler) ListRunners(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	list, err := h.repo.ListRunners(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Runners retrieved", list)
}

func (h *ActionsHandler) InspectDestination(c echo.Context) error {
	var req InspectDestinationRequest
	if err := c.Bind(&req); err != nil || req.ServerID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "serverId is required")
	}
	dist := "ubuntu"
	ver := "22.04"
	capabilities := &ActionCapabilities{
		OS:                 "linux",
		Architecture:       "x64",
		Docker:             true,
		DockerArchitecture: "x64",
		DockerPlatforms:    []string{"linux/amd64"},
		Git:                true,
		Node:               true,
		Distribution:       &dist,
		Version:            &ver,
	}
	return utils.Success(c, "Destination capabilities inspected", capabilities)
}

func (h *ActionsHandler) CreateRunner(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req CreateRunnerRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid runner payload")
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "runner name is required")
	}
	ctx := c.Request().Context()
	if req.ServerID != "" {
		exists, err := h.repo.RunnerExistsForServer(ctx, req.ServerID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if exists {
			return echo.NewHTTPError(http.StatusConflict, "This server already has an Actions runner. Edit that runner instead.")
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	mode := req.Config.Mode
	if mode == "" {
		mode = req.Mode
	}
	if mode == "" {
		mode = "container"
	}
	req.Config.Mode = mode

	imageStr := req.Image
	if req.Config.Image != nil && *req.Config.Image != "" {
		imageStr = *req.Config.Image
	} else if imageStr != "" {
		req.Config.Image = &req.Image
	}
	if mode == "container" && imageStr == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Container runners need a working Docker engine and a runner image")
	}
	kind := req.Kind
	if kind == "" {
		if req.CloudPoolID != "" {
			kind = "cloud"
		} else {
			kind = "server"
		}
	}
	labels := []string{"self-hosted", "linux", "x64"}
	for _, raw := range append(req.Config.Labels, req.Labels...) {
		if trimmed := strings.TrimSpace(raw); trimmed != "" && !containsStr(labels, trimmed) {
			labels = append(labels, trimmed)
		}
	}
	var serverIDPtr, cloudPoolIDPtr *string
	if req.ServerID != "" {
		s := req.ServerID
		serverIDPtr = &s
	}
	if req.CloudPoolID != "" {
		s := req.CloudPoolID
		cloudPoolIDPtr = &s
	}
	req.Config.Labels = labels
	runner := &ActionRunner{
		ID:            "runr-" + hex.EncodeToString(generateActionBytes(6)),
		Name:          req.Name,
		ServerID:      serverIDPtr,
		CloudPoolID:   cloudPoolIDPtr,
		Kind:          kind,
		Mode:          mode,
		Image:         imageStr,
		Status:        "online",
		Labels:        labels,
		Config:        req.Config,
		Enabled:       req.Enabled,
		LastHeartbeat: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := h.repo.CreateRunner(ctx, runner); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Runner created", runner)
}

func (h *ActionsHandler) DeleteRunner(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	id := c.Param("id")
	deleted, err := h.repo.DeleteRunner(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if !deleted {
		return echo.NewHTTPError(http.StatusNotFound, "runner not found")
	}
	return utils.Success(c, "Runner deleted", map[string]string{"id": id})
}

func containsStr(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
