package managed

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"codedock/backend/internal/store"
)

// WorkloadRecord stores persisted metadata and encrypted secrets for a managed workload.
type WorkloadRecord struct {
	ID               string
	ServerID         string
	OrganizationID   string
	Name             string
	UnitName         string
	Kind             string
	EncryptedCommand string
	WorkingDir       string
	EncryptedEnv     string
	RestartPolicy    string
	Status           string
	IdempotencyKey   string
	LastError        string
	CreatedBy        string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// WorkloadRepository defines sqlc-backed persistence for managed_workloads.
type WorkloadRepository interface {
	ListByServer(ctx context.Context, serverID string) ([]*WorkloadRecord, error)
	Get(ctx context.Context, serverID, id string) (*WorkloadRecord, error)
	GetByIdempotencyKey(ctx context.Context, serverID, key string) (*WorkloadRecord, error)
	Create(ctx context.Context, rec *WorkloadRecord) error
	UpdateStatus(ctx context.Context, serverID, id, status, lastError string, updatedAt time.Time) (bool, error)
	Delete(ctx context.Context, serverID, id string) (bool, error)
}

type PostgresWorkloadRepository struct {
	queries *store.Queries
}

func NewWorkloadRepository(db *sql.DB) *PostgresWorkloadRepository {
	if db == nil {
		return nil
	}
	return &PostgresWorkloadRepository{queries: store.New(db)}
}

func mapWorkload(row store.ManagedWorkload) *WorkloadRecord {
	return &WorkloadRecord{
		ID:               row.ID,
		ServerID:         row.ServerID,
		OrganizationID:   row.OrganizationID.String,
		Name:             row.Name,
		UnitName:         row.UnitName,
		Kind:             row.Kind,
		EncryptedCommand: row.EncryptedCommand,
		WorkingDir:       row.WorkingDir,
		EncryptedEnv:     row.EncryptedEnv,
		RestartPolicy:    row.RestartPolicy,
		Status:           row.Status,
		IdempotencyKey:   row.IdempotencyKey,
		LastError:        row.LastError,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func (r *PostgresWorkloadRepository) ListByServer(ctx context.Context, serverID string) ([]*WorkloadRecord, error) {
	rows, err := r.queries.ListManagedWorkloadsByServer(ctx, serverID)
	if err != nil {
		return nil, err
	}
	out := make([]*WorkloadRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapWorkload(row))
	}
	return out, nil
}

func (r *PostgresWorkloadRepository) Get(ctx context.Context, serverID, id string) (*WorkloadRecord, error) {
	row, err := r.queries.GetManagedWorkload(ctx, store.GetManagedWorkloadParams{
		ServerID: serverID,
		ID:       id,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return mapWorkload(row), nil
}

func (r *PostgresWorkloadRepository) GetByIdempotencyKey(ctx context.Context, serverID, key string) (*WorkloadRecord, error) {
	if key == "" {
		return nil, nil
	}
	row, err := r.queries.GetManagedWorkloadByIdempotencyKey(ctx, store.GetManagedWorkloadByIdempotencyKeyParams{
		ServerID:       serverID,
		IdempotencyKey: key,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return mapWorkload(row), nil
}

func (r *PostgresWorkloadRepository) Create(ctx context.Context, rec *WorkloadRecord) error {
	var orgID sql.NullString
	if rec.OrganizationID != "" {
		orgID = sql.NullString{String: rec.OrganizationID, Valid: true}
	}
	return r.queries.CreateManagedWorkload(ctx, store.CreateManagedWorkloadParams{
		ID:               rec.ID,
		ServerID:         rec.ServerID,
		OrganizationID:   orgID,
		Name:             rec.Name,
		UnitName:         rec.UnitName,
		Kind:             rec.Kind,
		EncryptedCommand: rec.EncryptedCommand,
		WorkingDir:       rec.WorkingDir,
		EncryptedEnv:     rec.EncryptedEnv,
		RestartPolicy:    rec.RestartPolicy,
		Status:           rec.Status,
		IdempotencyKey:   rec.IdempotencyKey,
		LastError:        rec.LastError,
		CreatedBy:        rec.CreatedBy,
		CreatedAt:        rec.CreatedAt,
		UpdatedAt:        rec.UpdatedAt,
	})
}

func (r *PostgresWorkloadRepository) UpdateStatus(ctx context.Context, serverID, id, status, lastError string, updatedAt time.Time) (bool, error) {
	n, err := r.queries.UpdateManagedWorkloadStatus(ctx, store.UpdateManagedWorkloadStatusParams{
		ServerID:  serverID,
		ID:        id,
		Status:    status,
		LastError: lastError,
		UpdatedAt: updatedAt,
	})
	return n > 0, err
}

func (r *PostgresWorkloadRepository) Delete(ctx context.Context, serverID, id string) (bool, error) {
	n, err := r.queries.DeleteManagedWorkload(ctx, store.DeleteManagedWorkloadParams{
		ServerID: serverID,
		ID:       id,
	})
	return n > 0, err
}
