package deployments

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

type DeploymentHandler struct {
	service       *DeploymentService
	appLookup     AppServiceLookup
	projectLookup ProjectLookup
	aiExplainer   AIExplainer
	prLookup      PRPreviewLookup
}

func NewDeploymentHandler(
	service *DeploymentService,
	appLookup AppServiceLookup,
	projectLookup ProjectLookup,
	aiExplainer AIExplainer,
	prLookup PRPreviewLookup,
) *DeploymentHandler {
	return &DeploymentHandler{
		service:       service,
		appLookup:     appLookup,
		projectLookup: projectLookup,
		aiExplainer:   aiExplainer,
		prLookup:      prLookup,
	}
}

func (h *DeploymentHandler) ListOrganizationDeployments(c echo.Context) error {
	orgID := c.QueryParam("organizationId")
	if orgID == "" {
		orgID = c.Param("id")
	}
	if orgID == "" {
		return utils.Error(c, http.StatusBadRequest, "organizationId is required")
	}
	projectID := c.QueryParam("projectId")
	if projectID != "" && h.projectLookup != nil {
		userID, role, ok := utils.ExtractUser(c)
		if !ok {
			return utils.Error(c, http.StatusUnauthorized, "unauthorized")
		}
		if role == "token" {
			boundProjectID, _ := c.Get("project_id").(string)
			if boundProjectID != projectID {
				return utils.Error(c, http.StatusForbidden, "insufficient permissions")
			}
		} else if role != "admin" && role != "owner" && !h.projectLookup.HasPermission(c.Request().Context(), projectID, userID, role, "") {
			return utils.Error(c, http.StatusForbidden, "insufficient permissions")
		}
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	days, _ := strconv.Atoi(c.QueryParam("days"))

	filter := DeploymentListFilter{
		OrganizationID: orgID,
		ProjectID:      projectID,
		ServiceID:      c.QueryParam("serviceId"),
		Status:         c.QueryParam("status"),
		Search:         c.QueryParam("search"),
		Days:           days,
		Limit:          limit,
		Offset:         offset,
	}

	items, total, err := h.service.ListByOrganization(c.Request().Context(), filter)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Deployments retrieved", map[string]any{
		"items": items,
		"total": total,
	})
}

func (h *DeploymentHandler) authorizeDeployment(c echo.Context, id string) (*Deployment, error) {
	userID, role, ok := utils.ExtractUser(c)
	if !ok {
		return nil, utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	if role == "token" {
		boundProjectID, _ := c.Get("project_id").(string)
		if boundProjectID == "" {
			return nil, utils.Error(c, http.StatusForbidden, "insufficient permissions")
		}
		dep, err := h.service.GetDeployment(c.Request().Context(), id)
		if err != nil || dep == nil {
			return nil, utils.Error(c, http.StatusNotFound, "deployment not found")
		}
		if dep.ProjectID != boundProjectID {
			return nil, utils.Error(c, http.StatusForbidden, "insufficient permissions")
		}
		return dep, nil
	}
	isAdmin := role == "admin" || role == "owner"
	dep, err := h.service.GetDeploymentForUser(c.Request().Context(), id, userID, isAdmin)
	if err != nil || dep == nil {
		return nil, utils.Error(c, http.StatusNotFound, "deployment not found")
	}
	if !isAdmin && h.projectLookup != nil && !h.projectLookup.HasPermission(c.Request().Context(), dep.ProjectID, userID, role, "") {
		return nil, utils.Error(c, http.StatusForbidden, "insufficient permissions")
	}
	return dep, nil
}

func (h *DeploymentHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing id parameter")
	}

	dep, err := h.authorizeDeployment(c, id)
	if err != nil || dep == nil {
		return err
	}

	return utils.Success(c, "Deployment retrieved", dep)
}

func (h *DeploymentHandler) ListProjectDeployments(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id")
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 {
		limit = 50
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	filter := DeploymentListFilter{
		ProjectID: projectID,
		Limit:     limit,
		Offset:    offset,
	}
	items, total, err := h.service.ListByOrganization(c.Request().Context(), filter)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Project deployments retrieved", map[string]any{
		"items": items,
		"total": total,
	})
}

func (h *DeploymentHandler) ListServiceDeployments(c echo.Context) error {
	serviceID := c.Param("serviceId")
	if serviceID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing serviceId parameter")
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 {
		limit = 50
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	deps, total, err := h.service.ListByService(c.Request().Context(), serviceID, limit, offset)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Service deployments retrieved", map[string]any{
		"items": deps,
		"total": total,
	})
}

func (h *DeploymentHandler) GetLogs(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing id parameter")
	}

	dep, err := h.authorizeDeployment(c, id)
	if err != nil || dep == nil {
		return err
	}

	return utils.Success(c, "Logs retrieved", LogsResponse{
		DeploymentID: dep.ID,
		BuildLogs:    dep.BuildLogs,
	})
}

func (h *DeploymentHandler) ExplainFailure(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing id parameter")
	}

	dep, err := h.authorizeDeployment(c, id)
	if err != nil || dep == nil {
		return err
	}

	if h.aiExplainer != nil {
		explanation, err := h.aiExplainer.ExplainDeploymentFailure(c.Request().Context(), id)
		if err == nil && explanation != nil {
			return utils.Success(c, "AI Analysis completed", explanation)
		}
	}

	explanation := "Deployment failed during execution. Inspect build logs for detailed error stack."
	if dep.Status == DeploymentStatusReady || dep.Status == DeploymentStatusActive || dep.Status == DeploymentStatusSuccess {
		explanation = "Deployment succeeded; no failure to diagnose."
	}
	return utils.Success(c, "Analysis completed", FailureExplanation{
		DeploymentID: dep.ID,
		RootCause:    dep.ResourceIssue,
		Explanation:  explanation,
	})
}

func (h *DeploymentHandler) GetMetrics(c echo.Context) error {
	serviceID := c.Param("serviceId")
	if serviceID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing serviceId parameter")
	}

	health, err := h.service.GetMetrics(c.Request().Context(), serviceID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, "Metrics retrieved", health)
}

func (h *DeploymentHandler) ListPRPreviews(c echo.Context) error {
	serviceID := c.Param("serviceId")
	if serviceID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing serviceId parameter")
	}

	if h.prLookup != nil {
		previews, err := h.prLookup.ListByApp(c.Request().Context(), serviceID)
		if err != nil {
			return utils.Error(c, http.StatusInternalServerError, err.Error())
		}
		return utils.Success(c, "PR previews retrieved", previews)
	}

	return utils.Success(c, "PR previews retrieved", []any{})
}
