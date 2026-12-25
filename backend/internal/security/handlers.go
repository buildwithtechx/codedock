package security

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

// Handler handles HTTP requests for platform and project security advisories
type Handler struct {
	service SecurityService
	access  AccessChecker
}

// NewHandler creates a new security HTTP handler
func NewHandler(service SecurityService) *Handler {
	return &Handler{service: service}
}

// SetAccessChecker configures project authorization checks for security endpoints.
func (h *Handler) SetAccessChecker(access AccessChecker) {
	h.access = access
}

func (h *Handler) hasAccess(c echo.Context, projectID string, adminOnly bool) bool {
	userID, role, ok := utils.ExtractUser(c)
	if !ok || userID == "" {
		return false
	}
	if selected, ok := c.Get("project_id").(string); ok && selected != "" {
		if selected != projectID {
			return false
		}
		if role == "token" {
			return !adminOnly
		}
	}
	if role == "admin" || role == "owner" {
		return true
	}
	if projectID == "" || h.access == nil {
		return false
	}
	perm := ""
	if adminOnly {
		perm = "admin"
	}
	return h.access.HasPermission(c.Request().Context(), projectID, userID, role, perm)
}

// GetAdvisories returns all platform security advisories and affected projects
func (h *Handler) GetAdvisories(c echo.Context) error {
	userID, role, ok := utils.ExtractUser(c)
	if !ok || userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	resp, err := h.service.GetAdvisories(c.Request().Context())
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if resp == nil {
		return utils.Success(c, "Advisories retrieved", nil)
	}

	scoped := *resp
	selected, hasSelected := c.Get("project_id").(string)
	hasSelected = hasSelected && selected != ""

	if (role == "admin" || role == "owner") && !hasSelected {
		filtered := make([]ProjectSecurityResult, len(resp.AffectedProjects))
		copy(filtered, resp.AffectedProjects)
		scoped.AffectedProjects = filtered
		return utils.Success(c, "Advisories retrieved", &scoped)
	}

	if hasSelected && role == "token" {
		filtered := make([]ProjectSecurityResult, 0, len(resp.AffectedProjects))
		for _, proj := range resp.AffectedProjects {
			if proj.ProjectID == selected {
				filtered = append(filtered, proj)
			}
		}
		scoped.AffectedProjects = filtered
		return utils.Success(c, "Advisories retrieved", &scoped)
	}

	filtered := make([]ProjectSecurityResult, 0, len(resp.AffectedProjects))
	allowed := make(map[string]bool, len(resp.AffectedProjects))
	for _, proj := range resp.AffectedProjects {
		if hasSelected && proj.ProjectID != selected {
			continue
		}
		canAccess, checked := allowed[proj.ProjectID]
		if !checked {
			canAccess = proj.ProjectID != "" && h.access != nil &&
				h.access.HasPermission(c.Request().Context(), proj.ProjectID, userID, role, "")
			allowed[proj.ProjectID] = canAccess
		}
		if canAccess {
			filtered = append(filtered, proj)
		}
	}
	scoped.AffectedProjects = filtered

	return utils.Success(c, "Advisories retrieved", &scoped)
}

// GetProjectSecurity returns findings and remediation options for a project
func (h *Handler) GetProjectSecurity(c echo.Context) error {
	userID, _, ok := utils.ExtractUser(c)
	if !ok || userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Param("projectId")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "project id is required")
	}
	if !h.hasAccess(c, projectID, false) {
		return utils.Error(c, http.StatusForbidden, "insufficient project permissions")
	}

	resp, err := h.service.GetProjectSecurity(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Project security retrieved", resp)
}

// CheckProject triggers an on-demand security scan for a project
func (h *Handler) CheckProject(c echo.Context) error {
	userID, _, ok := utils.ExtractUser(c)
	if !ok || userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Param("projectId")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "project id is required")
	}
	if !h.hasAccess(c, projectID, false) {
		return utils.Error(c, http.StatusForbidden, "insufficient project permissions")
	}

	resp, err := h.service.CheckProject(c.Request().Context(), projectID, true)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Project security checked", resp)
}

// SetProjectPolicy updates automatic advisory remediation policy for a project
func (h *Handler) SetProjectPolicy(c echo.Context) error {
	userID, _, ok := utils.ExtractUser(c)
	if !ok || userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Param("projectId")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "project id is required")
	}
	if !h.hasAccess(c, projectID, true) {
		return utils.Error(c, http.StatusForbidden, "insufficient project permissions")
	}

	var req SetPolicyRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request payload")
	}

	if err := h.service.SetProjectPolicy(c.Request().Context(), projectID, req.AutoRefresh); err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Security policy updated", nil)
}

// ApplyRemediation queues an automated image rebuild or runtime patch for an advisory
func (h *Handler) ApplyRemediation(c echo.Context) error {
	userID, _, ok := utils.ExtractUser(c)
	if !ok || userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Param("projectId")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "project id is required")
	}
	if !h.hasAccess(c, projectID, true) {
		return utils.Error(c, http.StatusForbidden, "insufficient project permissions")
	}

	var req ApplyRemediationRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request payload")
	}
	if req.AdvisoryID == "" {
		return utils.Error(c, http.StatusBadRequest, "advisoryId is required")
	}

	resp, err := h.service.ApplyRemediation(c.Request().Context(), projectID, req.AdvisoryID, req.DeploymentID, req.ServiceID, req.RuntimePatchID)
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, err.Error())
	}

	return utils.Success(c, "Security remediation queued", resp)
}
