package projects

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

const (
	defaultRollbackWindow   = 5
	maxRollbackWindow       = 20
	defaultRollbackStrategy = "snapshot"
	defaultDiskBudgetFrac   = 0.25
)

type ProjectSettingsHandler struct {
	settingsService *ProjectSettingsService
	projectRepo     ProjectRepository
}

func NewProjectSettingsHandler(s *ProjectSettingsService) *ProjectSettingsHandler {
	return &ProjectSettingsHandler{settingsService: s}
}

func (h *ProjectSettingsHandler) SetProjectRepo(r ProjectRepository) {
	h.projectRepo = r
}

func (h *ProjectSettingsHandler) ListTokens(c echo.Context) error {
	projectID := c.Param("projectId")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing projectId")
	}
	list, err := h.settingsService.ListTokens(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Operation successful", list)
}

func (h *ProjectSettingsHandler) CreateToken(c echo.Context) error {
	projectID := c.Param("projectId")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing projectId")
	}
	var req CreateTokenRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid payload")
	}
	t := &ProjectToken{
		ProjectID:     projectID,
		Name:          req.Name,
		EnvironmentID: req.EnvironmentID,
		Scopes:        req.Scopes,
		IPAllowlist:   req.IPAllowlist,
		ExpiresAt:     req.ExpiresAt,
	}
	token, raw, err := h.settingsService.CreateToken(c.Request().Context(), t)
	if err != nil {
		if errors.Is(err, ErrTokenInvalid) || errors.Is(err, ErrInvalidTokenScope) {
			return utils.Error(c, http.StatusBadRequest, err.Error())
		}
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Created(c, "Token created successfully", TokenCreatedPayload{
		ID:          token.ID,
		Name:        token.Name,
		Token:       raw,
		Scopes:      token.Scopes,
		IPAllowlist: token.IPAllowlist,
		ExpiresAt:   token.ExpiresAt,
		CreatedAt:   token.CreatedAt,
	})
}

func (h *ProjectSettingsHandler) DeleteToken(c echo.Context) error {
	projectID := c.Param("projectId")
	id := c.Param("id")
	if projectID == "" || id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing projectId or id")
	}
	if err := h.settingsService.DeleteToken(c.Request().Context(), id, projectID); err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *ProjectSettingsHandler) ListMembers(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id")
	}
	list, err := h.settingsService.ListMembers(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Members fetched successfully", list)
}

func (h *ProjectSettingsHandler) AddMember(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id")
	}
	var req AddMemberRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request")
	}
	perm := req.Permission
	if perm == "" {
		perm = req.Role
	}
	member, err := h.settingsService.AddMember(c.Request().Context(), projectID, req.Email, perm)
	if err != nil {
		if errors.Is(err, ErrInvalidMemberEmail) || errors.Is(err, ErrInvalidMemberPermission) || errors.Is(err, ErrProjectIDRequired) {
			return utils.Error(c, http.StatusBadRequest, err.Error())
		}
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Created(c, "Member added successfully", member)
}

func (h *ProjectSettingsHandler) RemoveMember(c echo.Context) error {
	projectID := c.Param("id")
	memberID := c.Param("memberId")
	if projectID == "" || memberID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id or memberId")
	}
	if err := h.settingsService.RemoveMember(c.Request().Context(), projectID, memberID); err != nil {
		if errors.Is(err, ErrMemberNotFound) {
			return utils.Error(c, http.StatusNotFound, err.Error())
		}
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

func buildRollbackCapacity(p *ProjectConfig) RollbackCapacityUI {
	strategy := defaultRollbackStrategy
	if p != nil && (p.DefaultRollbackStrategy == "snapshot" || p.DefaultRollbackStrategy == "git") {
		strategy = p.DefaultRollbackStrategy
	}
	window := defaultRollbackWindow
	source := "instance-default"
	var explicit *int
	if p != nil && p.RollbackWindow != nil {
		w := *p.RollbackWindow
		explicit = &w
		window = w
		source = "explicit"
	}
	var measuredAt *string
	var snapshotBytes *int64
	if p != nil {
		snapshotBytes = p.SnapshotSizeBytes
		if p.CapacityMeasuredAt != nil {
			formatted := p.CapacityMeasuredAt.UTC().Format(time.RFC3339)
			measuredAt = &formatted
		}
	}
	return RollbackCapacityUI{
		Window:             window,
		Source:             source,
		Explicit:           explicit,
		SnapshotSizeBytes:  snapshotBytes,
		MeasuredAt:         measuredAt,
		MaxWindow:          maxRollbackWindow,
		DiskBudgetFraction: defaultDiskBudgetFrac,
		Strategy:           strategy,
	}
}

func (h *ProjectSettingsHandler) GetRollbackCapacity(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id")
	}
	if h.projectRepo == nil {
		return utils.Error(c, http.StatusInternalServerError, "project repository not initialized")
	}
	p, err := h.projectRepo.Get(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if p == nil {
		return utils.Error(c, http.StatusNotFound, ErrProjectNotFound.Error())
	}
	return utils.Success(c, "Rollback capacity retrieved", buildRollbackCapacity(p))
}

func (h *ProjectSettingsHandler) UpdateRollbackSettings(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id")
	}
	if h.projectRepo == nil {
		return utils.Error(c, http.StatusInternalServerError, "project repository not initialized")
	}
	var req UpdateRollbackSettingsRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request payload")
	}
	if req.DefaultRollbackStrategy != nil && *req.DefaultRollbackStrategy != "snapshot" && *req.DefaultRollbackStrategy != "git" {
		return utils.Error(c, http.StatusBadRequest, ErrInvalidRollbackSettings.Error())
	}
	if req.RollbackWindow != nil && (*req.RollbackWindow < 1 || *req.RollbackWindow > maxRollbackWindow) {
		return utils.Error(c, http.StatusBadRequest, ErrInvalidRollbackSettings.Error())
	}
	p, err := h.projectRepo.Get(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if p == nil {
		return utils.Error(c, http.StatusNotFound, ErrProjectNotFound.Error())
	}
	if err := h.projectRepo.UpdateRollbackSettings(c.Request().Context(), projectID, req.DefaultRollbackStrategy, req.RollbackWindow); err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	updated, err := h.projectRepo.Get(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Rollback settings updated", buildRollbackCapacity(updated))
}
