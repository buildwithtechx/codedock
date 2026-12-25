package security

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type SecurityAppService struct {
	ID             string
	Name           string
	RuntimeVersion string
	BuildImage     string
	RuntimeImage   string
}

type SecurityProject struct {
	ID                     string
	ProductionDeploymentID *string
}

type SecurityDeployment struct {
	ID          string
	RawManifest string
}

type sqlProvider struct {
	db      *sql.DB
	queries *store.Queries
}

func newSQLProvider(db *sql.DB) *sqlProvider {
	if db == nil {
		return &sqlProvider{}
	}
	return &sqlProvider{db: db, queries: store.New(db)}
}

func (p *sqlProvider) GetProject(ctx context.Context, id string) (*SecurityProject, error) {
	if p.db == nil {
		return nil, nil
	}
	// Pre-existing schema mismatch: projects table has no production_deployment_id column in sqlc schema.
	var proj SecurityProject
	var prodDep sql.NullString
	err := p.db.QueryRowContext(ctx, `SELECT id, production_deployment_id FROM projects WHERE id = $1`, id).Scan(&proj.ID, &prodDep)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if prodDep.Valid && prodDep.String != "" {
		proj.ProductionDeploymentID = &prodDep.String
	}
	return &proj, nil
}

func (p *sqlProvider) ListAppServices(ctx context.Context, projectID string) ([]*SecurityAppService, error) {
	if p.queries == nil {
		return nil, nil
	}
	rows, err := p.queries.ListSecurityAppServicesByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	list := make([]*SecurityAppService, 0, len(rows))
	for _, row := range rows {
		list = append(list, &SecurityAppService{
			ID:             row.ID,
			Name:           row.Name,
			RuntimeVersion: row.RuntimeVersion,
			BuildImage:     row.BuildImage,
			RuntimeImage:   row.RuntimeImage,
		})
	}
	return list, nil
}

func (p *sqlProvider) UpdateAppService(ctx context.Context, svc *SecurityAppService) error {
	if p.queries == nil || svc == nil {
		return nil
	}
	return p.queries.UpdateSecurityAppService(ctx, store.UpdateSecurityAppServiceParams{
		ID:             svc.ID,
		RuntimeVersion: svc.RuntimeVersion,
		BuildImage:     svc.BuildImage,
		RuntimeImage:   svc.RuntimeImage,
	})
}

func (p *sqlProvider) GetDeployment(ctx context.Context, id string) (*SecurityDeployment, error) {
	if p.db == nil {
		return nil, nil
	}
	// Pre-existing schema mismatch: deployments table has no raw_manifest column in sqlc schema.
	var dep SecurityDeployment
	err := p.db.QueryRowContext(ctx, `SELECT id, COALESCE(raw_manifest, '') FROM deployments WHERE id = $1`, id).Scan(&dep.ID, &dep.RawManifest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &dep, nil
}

func (p *sqlProvider) TriggerRemediation(ctx context.Context, serviceID string) error {
	if p.db == nil {
		return nil
	}
	_, err := p.db.ExecContext(ctx, `INSERT INTO deployments (id, service_id, status) VALUES ($1, $2, 'PENDING')`, uuid.NewString(), serviceID)
	return err
}
