package compose

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type ComposeStackRepo struct {
	q     *store.Queries
	vault Vault
}

func NewComposeStackRepo(db *sql.DB, vault Vault) *ComposeStackRepo {
	return &ComposeStackRepo{q: store.New(db), vault: vault}
}

func (r *ComposeStackRepo) List(ctx context.Context, projectID string) ([]ComposeStack, error) {
	rows, err := r.q.ListComposeStacks(ctx, projectID)
	if err != nil {
		return nil, err
	}
	stacks := make([]ComposeStack, 0, len(rows))
	for _, row := range rows {
		stacks = append(stacks, ComposeStack{
			ID:            row.ID,
			ProjectID:     row.ProjectID,
			EnvironmentID: row.EnvironmentID,
			Name:          row.Name,
			Revision:      int(row.Revision),
			Status:        row.Status,
			Error:         row.Error,
			Results:       row.Results,
			UpdatedAt:     row.UpdatedAt,
		})
	}
	return stacks, nil
}

func (r *ComposeStackRepo) Get(ctx context.Context, projectID, id string) (*ComposeStack, error) {
	row, err := r.q.GetComposeStack(ctx, store.GetComposeStackParams{
		ProjectID: projectID,
		ID:        id,
	})
	if err != nil {
		return nil, fmt.Errorf("load stack: %w", err)
	}
	config, err := r.vault.Decrypt(row.EncryptedConfig)
	if err != nil {
		return nil, fmt.Errorf("decrypt stack: %w", err)
	}
	return &ComposeStack{
		ID:            row.ID,
		ProjectID:     row.ProjectID,
		EnvironmentID: row.EnvironmentID,
		Name:          row.Name,
		Revision:      int(row.Revision),
		Status:        row.Status,
		Error:         row.Error,
		Results:       row.Results,
		UpdatedAt:     row.UpdatedAt,
		Config:        config,
	}, nil
}

func (r *ComposeStackRepo) Save(ctx context.Context, stack *ComposeStack, previousRevision int) error {
	encrypted, err := r.vault.Encrypt(stack.Config)
	if err != nil {
		return fmt.Errorf("encrypt stack: %w", err)
	}
	stack.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	stack.Revision = previousRevision + 1
	var affected int64
	if previousRevision == 0 {
		affected, err = r.q.CreateComposeStack(ctx, store.CreateComposeStackParams{
			ID:              stack.ID,
			ProjectID:       stack.ProjectID,
			EnvironmentID:   stack.EnvironmentID,
			Name:            stack.Name,
			EncryptedConfig: encrypted,
			UpdatedAt:       stack.UpdatedAt,
		})
	} else {
		affected, err = r.q.UpdateComposeStack(ctx, store.UpdateComposeStackParams{
			Name:            stack.Name,
			EncryptedConfig: encrypted,
			UpdatedAt:       stack.UpdatedAt,
			ID:              stack.ID,
			ProjectID:       stack.ProjectID,
			EnvironmentID:   stack.EnvironmentID,
			Revision:        int32(previousRevision),
		})
	}
	if err != nil {
		return fmt.Errorf("save stack: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("stack changed or is deploying; reload and review again")
	}
	return nil
}

func (r *ComposeStackRepo) Claim(ctx context.Context, projectID, id string, revision int) error {
	affected, err := r.q.ClaimComposeStack(ctx, store.ClaimComposeStackParams{
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ProjectID: projectID,
		ID:        id,
		Revision:  int32(revision),
	})
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("stack already deploying or unavailable")
	}
	return nil
}

func (r *ComposeStackRepo) Observe(ctx context.Context, id, status, message, results string) error {
	return r.q.ObserveComposeStack(ctx, store.ObserveComposeStackParams{
		Status:    status,
		Error:     message,
		Results:   results,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ID:        id,
	})
}

func (r *ComposeStackRepo) ObserveRevision(ctx context.Context, id string, revision int, status, message, results string) error {
	affected, err := r.q.ObserveComposeStackAtRevision(ctx, store.ObserveComposeStackAtRevisionParams{
		Status:    status,
		Error:     message,
		Results:   results,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ID:        id,
		Revision:  int32(revision),
	})
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("stack observation rejected: stale revision or terminal state")
	}
	return nil
}

func (r *ComposeStackRepo) Recover(ctx context.Context) error {
	return r.q.RecoverInterruptedComposeStacks(ctx, time.Now().UTC().Format(time.RFC3339Nano))
}
