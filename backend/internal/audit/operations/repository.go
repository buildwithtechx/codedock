package operations

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type OperationRepo struct {
	queries *store.Queries
	vault   Vault
}

func NewOperationRepo(db *sql.DB, vault Vault) *OperationRepo {
	return &OperationRepo{queries: store.New(db), vault: vault}
}

func (r *OperationRepo) Create(ctx context.Context, op *Operation) error {
	encrypted, err := r.vault.Encrypt(op.Payload)
	if err != nil {
		return fmt.Errorf("encrypt operation: %w", err)
	}
	return r.queries.CreateOperation(ctx, store.CreateOperationParams{
		ID:               op.ID,
		UserID:           op.UserID,
		ProjectID:        op.ProjectID,
		Kind:             op.Kind,
		Target:           op.Target,
		Status:           op.Status,
		Effects:          op.Effects,
		EncryptedPayload: encrypted,
		Snapshot:         op.Snapshot,
		TokenHash:        op.TokenHash,
		ExpiresAt:        int32(op.ExpiresAt),
		UpdatedAt:        time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (r *OperationRepo) Get(ctx context.Context, id string) (*Operation, error) {
	row, err := r.queries.GetOperationByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load operation: %w", err)
	}
	payload, err := r.vault.Decrypt(row.EncryptedPayload)
	if err != nil {
		return nil, fmt.Errorf("decrypt operation: %w", err)
	}
	return &Operation{
		ID:        row.ID,
		UserID:    row.UserID,
		ProjectID: row.ProjectID,
		Kind:      row.Kind,
		Target:    row.Target,
		Status:    row.Status,
		Phase:     row.Phase,
		Effects:   row.Effects,
		Payload:   payload,
		Snapshot:  row.Snapshot,
		TokenHash: row.TokenHash,
		Error:     row.Error,
		Logs:      row.Logs,
		ExpiresAt: int64(row.ExpiresAt),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *OperationRepo) List(ctx context.Context, project, user string) ([]Operation, error) {
	rows, err := r.queries.ListOperationsByProjectAndUser(ctx, store.ListOperationsByProjectAndUserParams{
		Column1: project,
		UserID:  user,
	})
	if err != nil {
		return nil, err
	}
	result := make([]Operation, 0, len(rows))
	for _, row := range rows {
		result = append(result, Operation{
			ID:        row.ID,
			UserID:    row.UserID,
			ProjectID: row.ProjectID,
			Kind:      row.Kind,
			Target:    row.Target,
			Status:    row.Status,
			Phase:     row.Phase,
			Effects:   row.Effects,
			Error:     row.Error,
			Logs:      row.Logs,
			ExpiresAt: int64(row.ExpiresAt),
			UpdatedAt: row.UpdatedAt,
		})
	}
	return result, nil
}

func (r *OperationRepo) Claim(ctx context.Context, id, snapshot string) error {
	count, err := r.queries.ClaimOperation(ctx, store.ClaimOperationParams{
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ID:        id,
		Snapshot:  snapshot,
		ExpiresAt: int32(time.Now().Unix()),
	})
	if err != nil {
		return fmt.Errorf("claim operation; another operation may own this target: %w", err)
	}
	if count != 1 {
		return fmt.Errorf("review expired or target changed; prepare again")
	}
	return nil
}

func (r *OperationRepo) Observe(ctx context.Context, id, status, phase, message, logs string) error {
	count, err := r.queries.ObserveOperation(ctx, store.ObserveOperationParams{
		Status:    status,
		Phase:     phase,
		Error:     message,
		Column4:   logs,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ID:        id,
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("operation is no longer active")
	}
	return nil
}

func (r *OperationRepo) CancelReviewed(ctx context.Context, id, logs string) error {
	count, err := r.queries.CancelReviewedOperation(ctx, store.CancelReviewedOperationParams{
		Column1:   logs,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ID:        id,
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("operation is no longer in reviewed state")
	}
	return nil
}

func (r *OperationRepo) Recover(ctx context.Context) error {
	return r.queries.RecoverActiveOperations(ctx, time.Now().UTC().Format(time.RFC3339Nano))
}
