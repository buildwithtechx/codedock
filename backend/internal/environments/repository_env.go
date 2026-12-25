package environments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type EnvironmentRepo struct {
	mu sync.RWMutex
	q  *store.Queries
}

func NewEnvironmentRepo(db *sql.DB) *EnvironmentRepo {
	return &EnvironmentRepo{q: store.New(db)}
}

func toEnvironmentConfig(row store.Environment) EnvironmentConfig {
	return EnvironmentConfig{
		ID:        row.ID,
		ProjectID: row.ProjectID,
		Name:      row.Name,
		IsDefault: row.IsDefault,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *EnvironmentRepo) Get(ctx context.Context, id string) (*EnvironmentConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	row, err := r.q.GetEnvironment(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnvironmentNotFound
	}
	if err != nil {
		return nil, err
	}
	env := toEnvironmentConfig(row)
	return &env, nil
}

func (r *EnvironmentRepo) ListByProject(ctx context.Context, projectID string) ([]EnvironmentConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListEnvironmentsByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list environments: %w", err)
	}
	envs := make([]EnvironmentConfig, 0, len(rows))
	for _, row := range rows {
		envs = append(envs, toEnvironmentConfig(row))
	}
	return envs, nil
}

func (r *EnvironmentRepo) Create(ctx context.Context, env *EnvironmentConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if env.ID == "" {
		env.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	env.CreatedAt = now
	env.UpdatedAt = now
	err := r.q.CreateEnvironment(ctx, store.CreateEnvironmentParams{
		ID:        env.ID,
		ProjectID: env.ProjectID,
		Name:      env.Name,
		IsDefault: env.IsDefault,
		CreatedAt: env.CreatedAt,
		UpdatedAt: env.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to create environment: %w", err)
	}
	return nil
}

func (r *EnvironmentRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteEnvironment(ctx, id)
}
