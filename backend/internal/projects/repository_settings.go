package projects

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
)

type ProjectSettingsRepo struct {
	q  *store.Queries
	mu sync.Mutex
}

func NewProjectSettingsRepo(db *sql.DB) *ProjectSettingsRepo {
	return &ProjectSettingsRepo{q: store.New(db)}
}

func (r *ProjectSettingsRepo) CreateToken(ctx context.Context, t *ProjectToken, fullToken string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var expiresAt sql.NullString
	if t.ExpiresAt != nil {
		expiresAt = sql.NullString{String: t.ExpiresAt.Format(time.RFC3339), Valid: true}
	}
	err := r.q.CreateProjectToken(ctx, store.CreateProjectTokenParams{
		ID:            t.ID,
		ProjectID:     t.ProjectID,
		EnvironmentID: t.EnvironmentID,
		Name:          t.Name,
		TokenPrefix:   t.TokenPrefix,
		TokenHash:     fullToken,
		Scopes:        strings.Join(t.Scopes, ","),
		IpAllowlist:   strings.Join(t.IPAllowlist, ","),
		ExpiresAt:     expiresAt,
		CreatedAt:     t.CreatedAt.Format(time.RFC3339),
	})
	if err != nil {
		return fmt.Errorf("create token: %w", err)
	}
	return nil
}

func toProjectToken(row store.ListProjectTokensByProjectRow, emptySlices bool) *ProjectToken {
	t := &ProjectToken{
		ID:            row.ID,
		ProjectID:     row.ProjectID,
		EnvironmentID: row.EnvironmentID,
		Name:          row.Name,
		TokenPrefix:   row.TokenPrefix,
	}
	if row.Scopes != "" {
		t.Scopes = strings.Split(row.Scopes, ",")
	} else if emptySlices {
		t.Scopes = []string{}
	}
	if row.IpAllowlist != "" {
		t.IPAllowlist = strings.Split(row.IpAllowlist, ",")
	} else if emptySlices {
		t.IPAllowlist = []string{}
	}
	if row.ExpiresAt.Valid && row.ExpiresAt.String != "" {
		parsed, _ := time.Parse(time.RFC3339, row.ExpiresAt.String)
		t.ExpiresAt = &parsed
	}
	parsedCreated, _ := time.Parse(time.RFC3339, row.CreatedAt)
	t.CreatedAt = parsedCreated
	return t
}

func (r *ProjectSettingsRepo) ListTokensByProject(ctx context.Context, projectID string) ([]*ProjectToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.q.ListProjectTokensByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list tokens: %w", err)
	}
	out := make([]*ProjectToken, 0, len(rows))
	for _, row := range rows {
		out = append(out, toProjectToken(row, true))
	}
	return out, nil
}

func (r *ProjectSettingsRepo) DeleteToken(ctx context.Context, id, projectID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, err := r.q.DeleteProjectToken(ctx, store.DeleteProjectTokenParams{
		ID:        id,
		ProjectID: projectID,
	})
	if err != nil {
		return fmt.Errorf("delete token: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("token not found")
	}
	return nil
}

func (r *ProjectSettingsRepo) GetTokenByHash(ctx context.Context, tokenHash string) (*ProjectToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.q.GetProjectTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.NewNotFoundError("Token", tokenHash)
		}
		return nil, fmt.Errorf("get token by hash: %w", err)
	}
	return toProjectToken(store.ListProjectTokensByProjectRow(row), false), nil
}

func (r *ProjectSettingsRepo) UpdateTokenLastUsed(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.UpdateProjectTokenLastUsed(ctx, store.UpdateProjectTokenLastUsedParams{
		LastUsedAt: sql.NullString{String: time.Now().Format(time.RFC3339), Valid: true},
		ID:         id,
	})
}
