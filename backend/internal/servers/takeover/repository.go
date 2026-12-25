package takeover

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type postgresTakeoverRepository struct {
	queries *store.Queries
	vault   Vault
}

func NewTakeoverRepository(db *sql.DB, vault Vault) TakeoverRepository {
	return &postgresTakeoverRepository{queries: store.New(db), vault: vault}
}

func (r *postgresTakeoverRepository) encryptDiscovered(value string) (string, error) {
	if value == "" || r.vault == nil {
		return value, nil
	}
	if _, err := r.vault.Decrypt(value); err == nil {
		return value, nil
	}
	return r.vault.Encrypt(value)
}

func (r *postgresTakeoverRepository) decryptDiscovered(value string) string {
	if value == "" || r.vault == nil {
		return value
	}
	if decrypted, err := r.vault.Decrypt(value); err == nil {
		return decrypted
	}
	return value
}

func (r *postgresTakeoverRepository) mapRun(row store.TakeoverRun) *TakeoverRun {
	return &TakeoverRun{
		ID:                row.ID,
		UserID:            row.UserID,
		SourceHost:        row.SourceHost,
		SourcePlatform:    TakeoverPlatform(row.SourcePlatform),
		Status:            TakeoverStatus(row.Status),
		DiscoveredJSON:    r.decryptDiscovered(row.DiscoveredJson),
		AdoptedProjectIDs: row.AdoptedProjectIds,
		Error:             row.Error,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func (r *postgresTakeoverRepository) Create(ctx context.Context, run *TakeoverRun) error {
	if run.ID == "" {
		run.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	run.CreatedAt = now
	run.UpdatedAt = now
	discoveredJSON, err := r.encryptDiscovered(run.DiscoveredJSON)
	if err != nil {
		return fmt.Errorf("encrypt discovered stack: %w", err)
	}
	err = r.queries.CreateTakeoverRun(ctx, store.CreateTakeoverRunParams{
		ID:                run.ID,
		UserID:            run.UserID,
		SourceHost:        run.SourceHost,
		SourcePlatform:    string(run.SourcePlatform),
		Status:            string(run.Status),
		DiscoveredJson:    discoveredJSON,
		AdoptedProjectIds: run.AdoptedProjectIDs,
		Error:             run.Error,
		CreatedAt:         run.CreatedAt,
		UpdatedAt:         run.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("create takeover run: %w", err)
	}
	return nil
}

func (r *postgresTakeoverRepository) GetByID(ctx context.Context, id string) (*TakeoverRun, error) {
	row, err := r.queries.GetTakeoverRunByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan takeover run: %w", err)
	}
	return r.mapRun(row), nil
}

func (r *postgresTakeoverRepository) UpdateStatus(ctx context.Context, id string, status TakeoverStatus, errMsg string) error {
	return r.queries.UpdateTakeoverRunStatus(ctx, store.UpdateTakeoverRunStatusParams{
		Status:    string(status),
		Error:     errMsg,
		UpdatedAt: time.Now().UTC(),
		ID:        id,
	})
}

func (r *postgresTakeoverRepository) UpdateDiscovered(ctx context.Context, id string, discoveredJSON string) error {
	encrypted, err := r.encryptDiscovered(discoveredJSON)
	if err != nil {
		return fmt.Errorf("encrypt discovered stack: %w", err)
	}
	return r.queries.UpdateTakeoverRunDiscovered(ctx, store.UpdateTakeoverRunDiscoveredParams{
		DiscoveredJson: encrypted,
		UpdatedAt:      time.Now().UTC(),
		ID:             id,
	})
}

func (r *postgresTakeoverRepository) UpdateAdopted(ctx context.Context, id string, projectIDs []string) error {
	return r.queries.UpdateTakeoverRunAdopted(ctx, store.UpdateTakeoverRunAdoptedParams{
		AdoptedProjectIds: strings.Join(projectIDs, ","),
		UpdatedAt:         time.Now().UTC(),
		ID:                id,
	})
}

func (r *postgresTakeoverRepository) ListByUser(ctx context.Context, userID string) ([]*TakeoverRun, error) {
	rows, err := r.queries.ListTakeoverRunsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list takeover runs: %w", err)
	}
	runs := make([]*TakeoverRun, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, r.mapRun(row))
	}
	return runs, nil
}
