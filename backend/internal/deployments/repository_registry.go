package deployments

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type postgresRegistryRepository struct {
	queries *store.Queries
}

func NewRegistryRepository(db *sql.DB) RegistryRepository {
	return &postgresRegistryRepository{queries: store.New(db)}
}

func (r *postgresRegistryRepository) Create(ctx context.Context, registry *Registry) error {
	if registry.ID == "" {
		registry.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	registry.CreatedAt = now
	registry.UpdatedAt = now

	return r.queries.CreateRegistry(ctx, store.CreateRegistryParams{
		ID:            registry.ID,
		ProjectID:     sql.NullString{String: registry.ProjectID, Valid: true},
		Name:          registry.Name,
		RegistryUrl:   registry.RegistryURL,
		Username:      registry.Username,
		PasswordToken: registry.PasswordToken,
		CreatedAt:     registry.CreatedAt,
		UpdatedAt:     registry.UpdatedAt,
	})
}

func (r *postgresRegistryRepository) ListByProject(ctx context.Context, projectID string) ([]*Registry, error) {
	rows, err := r.queries.ListRegistriesByProject(ctx, sql.NullString{String: projectID, Valid: true})
	if err != nil {
		return nil, err
	}
	registries := make([]*Registry, 0, len(rows))
	for _, row := range rows {
		registries = append(registries, &Registry{
			ID:            row.ID,
			ProjectID:     row.ProjectID.String,
			Name:          row.Name,
			RegistryURL:   row.RegistryUrl,
			Username:      row.Username,
			PasswordToken: row.PasswordToken,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		})
	}
	return registries, nil
}

func (r *postgresRegistryRepository) Get(ctx context.Context, id string) (*Registry, error) {
	row, err := r.queries.GetRegistryByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRegistryNotFound
	}
	if err != nil {
		return nil, err
	}
	return &Registry{
		ID:            row.ID,
		ProjectID:     row.ProjectID.String,
		Name:          row.Name,
		RegistryURL:   row.RegistryUrl,
		Username:      row.Username,
		PasswordToken: row.PasswordToken,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}, nil
}

func (r *postgresRegistryRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteRegistry(ctx, id)
}
