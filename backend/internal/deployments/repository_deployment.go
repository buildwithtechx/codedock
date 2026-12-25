package deployments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type deploymentRepo struct {
	db      *sqlx.DB
	queries *store.Queries
	mu      sync.Mutex
}

func NewDeploymentRepository(db *sql.DB) DeploymentRepository {
	return &deploymentRepo{
		db:      sqlx.NewDb(db, "pgx"),
		queries: store.New(db),
	}
}

func nullTimeFromPtr(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func ptrTimeFromNull(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func mapDeployment(
	id, serviceID, orgID, envID, projectID, status, commitHash, commitMsg, branch, trigger,
	imageRef, buildLogs, containerID, resourceIssue, restartLoop string,
	artifactRetainedAt sql.NullTime,
	pinned bool,
	createdAt, updatedAt time.Time,
	finishedAt sql.NullTime,
) *Deployment {
	return &Deployment{
		ID:                 id,
		ServiceID:          serviceID,
		OrganizationID:     orgID,
		EnvironmentID:      envID,
		ProjectID:          projectID,
		Status:             DeploymentStatus(status),
		CommitHash:         commitHash,
		CommitMessage:      commitMsg,
		Branch:             branch,
		Trigger:            trigger,
		ImageRef:           imageRef,
		BuildLogs:          buildLogs,
		ContainerID:        containerID,
		ResourceIssue:      resourceIssue,
		RestartLoop:        restartLoop,
		ArtifactRetainedAt: ptrTimeFromNull(artifactRetainedAt),
		Pinned:             pinned,
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
		FinishedAt:         ptrTimeFromNull(finishedAt),
	}
}

func (r *deploymentRepo) Create(ctx context.Context, d *Deployment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	d.CreatedAt = now
	d.UpdatedAt = now
	if d.Status == "" {
		d.Status = DeploymentStatusBuilding
	}
	if d.OrganizationID == "" && d.ProjectID != "" {
		if orgID, err := r.queries.GetProjectOrganizationIDForDeployment(ctx, d.ProjectID); err == nil && orgID.Valid && orgID.String != "" {
			d.OrganizationID = orgID.String
		}
	}
	err := r.queries.CreateDeployment(ctx, store.CreateDeploymentParams{
		ID:             d.ID,
		Column2:        d.ServiceID,
		OrganizationID: d.OrganizationID,
		ProjectID:      d.ProjectID,
		Status:         string(d.Status),
		CommitHash:     d.CommitHash,
		CommitMessage:  d.CommitMessage,
		Branch:         d.Branch,
		ImageRef:       d.ImageRef,
		Trigger:        d.Trigger,
		BuildLogs:      d.BuildLogs,
		ContainerID:    d.ContainerID,
		ResourceIssue:  sql.NullString{String: d.ResourceIssue, Valid: true},
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
		FinishedAt:     nullTimeFromPtr(d.FinishedAt),
	})
	if err != nil {
		return fmt.Errorf("failed to create deployment: %w", err)
	}
	return nil
}

func (r *deploymentRepo) GetByID(ctx context.Context, id string) (*Deployment, error) {
	row, err := r.queries.GetDeploymentByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDeploymentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan deployment: %w", err)
	}
	return mapDeployment(
		row.ID, row.ServiceID, row.OrganizationID, row.EnvironmentID, row.ProjectID,
		row.Status, row.CommitHash, row.CommitMessage, row.Branch, row.Trigger,
		row.ImageRef, row.BuildLogs, row.ContainerID, row.ResourceIssue, row.RestartLoop,
		row.ArtifactRetainedAt, row.Pinned, row.CreatedAt, row.UpdatedAt, row.FinishedAt,
	), nil
}

func (r *deploymentRepo) GetByIDForUser(ctx context.Context, id, userID string, isAdmin bool) (*Deployment, error) {
	row, err := r.queries.GetDeploymentByIDForUser(ctx, store.GetDeploymentByIDForUserParams{
		ID:      id,
		UserID:  sql.NullString{String: userID, Valid: userID != ""},
		IsAdmin: isAdmin,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDeploymentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan deployment: %w", err)
	}
	return mapDeployment(
		row.ID, row.ServiceID, row.OrganizationID, row.EnvironmentID, row.ProjectID,
		row.Status, row.CommitHash, row.CommitMessage, row.Branch, row.Trigger,
		row.ImageRef, row.BuildLogs, row.ContainerID, row.ResourceIssue, row.RestartLoop,
		row.ArtifactRetainedAt, row.Pinned, row.CreatedAt, row.UpdatedAt, row.FinishedAt,
	), nil
}

func (r *deploymentRepo) ListByService(ctx context.Context, serviceID string, limit, offset int) ([]*Deployment, int, error) {
	svcID := sql.NullString{String: serviceID, Valid: true}
	total, err := r.queries.CountDeploymentsByService(ctx, svcID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListDeploymentsByService(ctx, store.ListDeploymentsByServiceParams{
		ServiceID: svcID,
		Limit:     int32(limit),
		Offset:    int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	deps := make([]*Deployment, 0, len(rows))
	for _, row := range rows {
		deps = append(deps, mapDeployment(
			row.ID, row.ServiceID, row.OrganizationID, row.EnvironmentID, row.ProjectID,
			row.Status, row.CommitHash, row.CommitMessage, row.Branch, row.Trigger,
			row.ImageRef, row.BuildLogs, row.ContainerID, row.ResourceIssue, row.RestartLoop,
			row.ArtifactRetainedAt, row.Pinned, row.CreatedAt, row.UpdatedAt, row.FinishedAt,
		))
	}
	return deps, int(total), nil
}

func (r *deploymentRepo) ListByOrganization(ctx context.Context, filter DeploymentListFilter) ([]DeploymentListItem, int, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.OrganizationID != "" {
		conditions = append(conditions, fmt.Sprintf("d.organization_id = $%d", argIdx))
		args = append(args, filter.OrganizationID)
		argIdx++
	}
	if filter.ProjectID != "" {
		conditions = append(conditions, fmt.Sprintf("d.project_id = $%d", argIdx))
		args = append(args, filter.ProjectID)
		argIdx++
	}
	if len(conditions) == 0 {
		return nil, 0, errors.New("organization or project id required")
	}
	if filter.ServiceID != "" {
		conditions = append(conditions, fmt.Sprintf("d.service_id = $%d", argIdx))
		args = append(args, filter.ServiceID)
		argIdx++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("UPPER(d.status) = UPPER($%d)", argIdx))
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.Days > 0 {
		conditions = append(conditions, fmt.Sprintf("d.created_at >= NOW() - INTERVAL '%d days'", filter.Days))
	}
	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(d.commit_message ILIKE $%d OR d.branch ILIKE $%d OR s.name ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	whereClause := strings.Join(conditions, " AND ")
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM deployments d LEFT JOIN app_services s ON s.id = d.service_id WHERE %s`, whereClause)
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := fmt.Sprintf(`SELECT d.id, COALESCE(d.service_id, '') AS service_id, COALESCE(s.name, '') AS service_name,
		COALESCE(s.environment_id, '') AS environment_id, d.project_id, COALESCE(p.name, '') AS project_name,
		d.status, d.branch, d.commit_hash, d.commit_message, d."trigger", d.container_id,
		d.artifact_retained_at, COALESCE(d.pinned, FALSE) AS pinned, COALESCE(d.resource_issue, '') AS resource_issue,
		COALESCE(d.restart_loop, '') AS restart_loop, d.created_at, d.updated_at, d.finished_at
		FROM deployments d
		LEFT JOIN app_services s ON s.id = d.service_id
		LEFT JOIN projects p ON p.id = d.project_id
		WHERE %s ORDER BY d.created_at DESC LIMIT $%d OFFSET $%d`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit, filter.Offset)
	var items []DeploymentListItem
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, err
	}
	if items == nil {
		items = make([]DeploymentListItem, 0)
	}
	return items, total, nil
}

func (r *deploymentRepo) Update(ctx context.Context, d *Deployment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	d.UpdatedAt = time.Now().UTC()
	return r.queries.UpdateDeployment(ctx, store.UpdateDeploymentParams{
		Status:        string(d.Status),
		CommitHash:    d.CommitHash,
		CommitMessage: d.CommitMessage,
		Branch:        d.Branch,
		ImageRef:      d.ImageRef,
		Trigger:       d.Trigger,
		BuildLogs:     d.BuildLogs,
		ContainerID:   d.ContainerID,
		ResourceIssue: sql.NullString{String: d.ResourceIssue, Valid: true},
		UpdatedAt:     d.UpdatedAt,
		FinishedAt:    nullTimeFromPtr(d.FinishedAt),
		ID:            d.ID,
	})
}

func (r *deploymentRepo) UpdateStatus(ctx context.Context, id string, status DeploymentStatus, buildLogs, containerID, resourceIssue string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	var finishedAt sql.NullTime
	if status == DeploymentStatusReady || status == DeploymentStatusActive || status == DeploymentStatusFailed || status == DeploymentStatusCancelled {
		finishedAt = sql.NullTime{Time: now, Valid: true}
	}
	return r.queries.UpdateDeploymentStatus(ctx, store.UpdateDeploymentStatusParams{
		Status:        string(status),
		BuildLogs:     buildLogs,
		ContainerID:   containerID,
		ResourceIssue: sql.NullString{String: resourceIssue, Valid: true},
		UpdatedAt:     now,
		FinishedAt:    finishedAt,
		ID:            id,
	})
}

func (r *deploymentRepo) SetPinned(ctx context.Context, id string, pinned bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.queries.SetDeploymentPinned(ctx, store.SetDeploymentPinnedParams{
		Pinned: pinned,
		ID:     id,
	})
}

func (r *deploymentRepo) TogglePinned(ctx context.Context, id string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.queries.ToggleDeploymentPinned(ctx, id)
}
