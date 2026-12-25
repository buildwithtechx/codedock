package projects

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type ProjectRepo struct {
	q *store.Queries
}

func NewProjectRepo(db *sql.DB, _ ...any) *ProjectRepo {
	return &ProjectRepo{q: store.New(db)}
}

func containsLikePattern(term string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(term))
	return "%" + escaped + "%"
}

func toProjectConfig(row store.GetProjectRow) ProjectConfig {
	p := ProjectConfig{
		ID: row.ID, OrganizationID: row.OrganizationID, ServerID: row.ServerID,
		Name: row.Name, Slug: row.Slug, Description: row.Description,
		IsApp: row.IsApp, AppTemplateID: row.AppTemplateID, LocalPath: row.LocalPath,
		GitProvider: row.GitProvider, GitOwner: row.GitOwner, GitRepo: row.GitRepo,
		GitBranch: row.GitBranch, GitURL: row.GitUrl, Status: row.Status,
		DefaultRollbackStrategy: row.DefaultRollbackStrategy,
		CreatedAt:               row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if row.RollbackWindow.Valid {
		w := int(row.RollbackWindow.Int32)
		p.RollbackWindow = &w
	}
	if row.SnapshotSizeBytes.Valid {
		s := row.SnapshotSizeBytes.Int64
		p.SnapshotSizeBytes = &s
	}
	if row.CapacityMeasuredAt.Valid {
		t := row.CapacityMeasuredAt.Time
		p.CapacityMeasuredAt = &t
	}
	return p
}

func (r *ProjectRepo) ListByOrganization(ctx context.Context, organizationID string, search string, limit, offset int) ([]ProjectConfig, int, error) {
	search = strings.TrimSpace(search)
	pattern := containsLikePattern(search)
	projects := make([]ProjectConfig, 0)
	if organizationID == "none" {
		total, err := r.q.CountProjectsWithoutOrganization(ctx, store.CountProjectsWithoutOrganizationParams{Column1: search, Column2: pattern})
		if err != nil {
			return nil, 0, err
		}
		rows, err := r.q.ListProjectsWithoutOrganization(ctx, store.ListProjectsWithoutOrganizationParams{Column1: search, Column2: pattern, Limit: int32(limit), Offset: int32(offset)})
		if err != nil {
			return nil, 0, err
		}
		for _, row := range rows {
			projects = append(projects, toProjectConfig(store.GetProjectRow(row)))
		}
		return projects, int(total), nil
	}
	total, err := r.q.CountProjectsByOrganization(ctx, store.CountProjectsByOrganizationParams{OrganizationID: sql.NullString{String: organizationID, Valid: organizationID != ""}, Column2: search, Column3: pattern})
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListProjectsByOrganization(ctx, store.ListProjectsByOrganizationParams{OrganizationID: sql.NullString{String: organizationID, Valid: organizationID != ""}, Column2: search, Column3: pattern, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	for _, row := range rows {
		projects = append(projects, toProjectConfig(store.GetProjectRow(row)))
	}
	return projects, int(total), nil
}

func (r *ProjectRepo) ListAll(ctx context.Context, search string, limit, offset int) ([]ProjectConfig, int, error) {
	search = strings.TrimSpace(search)
	pattern := containsLikePattern(search)

	total, err := r.q.CountAllProjects(ctx, store.CountAllProjectsParams{
		Column1: search,
		Column2: pattern,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListAllProjects(ctx, store.ListAllProjectsParams{
		Column1: search,
		Column2: pattern,
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	projects := make([]ProjectConfig, 0, len(rows))
	for _, row := range rows {
		projects = append(projects, toProjectConfig(store.GetProjectRow(row)))
	}
	return projects, int(total), nil
}

func (r *ProjectRepo) CountByUser(ctx context.Context, userID string) (int, error) {
	total, err := r.q.CountProjectsByUser(ctx, sql.NullString{String: userID, Valid: true})
	return int(total), err
}

func (r *ProjectRepo) SearchIDsByName(ctx context.Context, term string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 200
	}
	ids, err := r.q.SearchProjectIDsByName(ctx, store.SearchProjectIDsByNameParams{
		Column1: containsLikePattern(term),
		Limit:   int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("search project ids by name: %w", err)
	}
	if ids == nil {
		return make([]string, 0), nil
	}
	return ids, nil
}

func (r *ProjectRepo) Get(ctx context.Context, id string) (*ProjectConfig, error) {
	row, err := r.q.GetProject(ctx, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p := toProjectConfig(row)
	return &p, nil
}

func (r *ProjectRepo) GetByOrganization(ctx context.Context, id, organizationID string) (*ProjectConfig, error) {
	var row store.GetProjectRow
	var err error
	if organizationID == "none" {
		r2, e := r.q.GetProjectWithoutOrganization(ctx, id)
		row, err = store.GetProjectRow(r2), e
	} else {
		r2, e := r.q.GetProjectByOrganization(ctx, store.GetProjectByOrganizationParams{
			ID:             id,
			OrganizationID: sql.NullString{String: organizationID, Valid: organizationID != ""},
		})
		row, err = store.GetProjectRow(r2), e
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p := toProjectConfig(row)
	return &p, nil
}

func (r *ProjectRepo) Create(ctx context.Context, p *ProjectConfig) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.Slug == "" {
		p.Slug = strings.ToLower(strings.ReplaceAll(p.Name, " ", "-"))
	}
	if p.Status == "" {
		p.Status = DefaultProjectStatus
	}
	if p.GitProvider == "" {
		p.GitProvider = DefaultGitProvider
	}
	if p.GitBranch == "" {
		p.GitBranch = DefaultGitBranch
	}

	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now

	orgID := p.OrganizationID
	if orgID == "none" {
		orgID = ""
		p.OrganizationID = ""
	} else if orgID == "" {
		if fallbackOrg, err := r.q.GetFallbackOrganizationID(ctx); err == nil && fallbackOrg != "" {
			orgID = fallbackOrg
			p.OrganizationID = fallbackOrg
		}
	}

	err := r.q.CreateProject(ctx, store.CreateProjectParams{
		ID: p.ID, OrganizationID: sql.NullString{String: orgID, Valid: orgID != ""}, ServerID: sql.NullString{String: p.ServerID, Valid: p.ServerID != ""},
		Name: p.Name, Slug: p.Slug, Description: p.Description,
		IsApp: p.IsApp, AppTemplateID: p.AppTemplateID, LocalPath: p.LocalPath,
		GitProvider: p.GitProvider, GitOwner: p.GitOwner, GitRepo: p.GitRepo,
		GitBranch: p.GitBranch, GitUrl: p.GitURL, Status: p.Status,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	})
	if err != nil {
		return err
	}
	return r.q.CreateProjectDefaultEnvironment(ctx, store.CreateProjectDefaultEnvironmentParams{
		ID: uuid.NewString(), ProjectID: p.ID, Name: "production", IsDefault: true, CreatedAt: now, UpdatedAt: now,
	})
}

func (r *ProjectRepo) SetServer(ctx context.Context, projectID, serverID string) error {
	return r.q.SetProjectServer(ctx, store.SetProjectServerParams{
		ServerID: sql.NullString{String: serverID, Valid: serverID != ""},
		ID:       projectID,
	})
}

func (r *ProjectRepo) Delete(ctx context.Context, id string) error {
	return r.q.DeleteProject(ctx, id)
}

func (r *ProjectRepo) UpdateRollbackSettings(ctx context.Context, projectID string, strategy *string, window *int) error {
	now := time.Now().UTC()
	if strategy != nil && window != nil {
		return r.q.UpdateProjectRollbackSettings(ctx, store.UpdateProjectRollbackSettingsParams{
			DefaultRollbackStrategy: *strategy,
			RollbackWindow:          sql.NullInt32{Int32: int32(*window), Valid: true},
			UpdatedAt:               now,
			ID:                      projectID,
		})
	} else if strategy != nil && window == nil {
		return r.q.UpdateProjectRollbackStrategyClearWindow(ctx, store.UpdateProjectRollbackStrategyClearWindowParams{
			DefaultRollbackStrategy: *strategy,
			UpdatedAt:               now,
			ID:                      projectID,
		})
	} else if strategy == nil && window != nil {
		return r.q.UpdateProjectRollbackWindow(ctx, store.UpdateProjectRollbackWindowParams{
			RollbackWindow: sql.NullInt32{Int32: int32(*window), Valid: true},
			UpdatedAt:      now,
			ID:             projectID,
		})
	}
	return r.q.ClearProjectRollbackWindow(ctx, store.ClearProjectRollbackWindowParams{
		UpdatedAt: now,
		ID:        projectID,
	})
}

func (r *ProjectRepo) UpdateCapacityMeasurement(ctx context.Context, projectID string, snapshotSizeBytes int64) error {
	now := time.Now().UTC()
	return r.q.UpdateProjectCapacityMeasurement(ctx, store.UpdateProjectCapacityMeasurementParams{
		SnapshotSizeBytes:  sql.NullInt64{Int64: snapshotSizeBytes, Valid: true},
		CapacityMeasuredAt: sql.NullTime{Time: now, Valid: true},
		UpdatedAt:          now,
		ID:                 projectID,
	})
}
