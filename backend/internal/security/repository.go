package security

import (
	"context"
	"database/sql"
	"errors"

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
	if p.queries == nil {
		return nil, nil
	}
	projID, err := p.queries.GetSecurityProjectID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	proj := &SecurityProject{ID: projID}
	latestDepID, err := p.queries.GetSecurityProjectLatestReadyDeploymentID(ctx, id)
	if err == nil && latestDepID != "" {
		proj.ProductionDeploymentID = &latestDepID
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	return proj, nil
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
	if p.queries == nil {
		return nil, nil
	}
	depID, err := p.queries.GetSecurityDeploymentID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &SecurityDeployment{ID: depID}, nil
}

var ErrDeploymentTriggerNotConfigured = errors.New("security remediation deployment trigger is not configured; wire DeploymentService.TriggerDeployment")

func (p *sqlProvider) TriggerRemediation(_ context.Context, _ string) error {
	return ErrDeploymentTriggerNotConfigured
}
