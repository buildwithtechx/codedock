package vars

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
	"codedock/backend/internal/vault"
)

type ServiceVarRepo struct {
	q     *store.Queries
	vault *vault.Vault
	mu    sync.Mutex
}

func NewServiceVarRepo(db *sql.DB, v *vault.Vault) *ServiceVarRepo {
	return &ServiceVarRepo{q: store.New(db), vault: v}
}

func (r *ServiceVarRepo) decryptRow(row store.GetServiceEnvVarByIDRow) (*Variable, error) {
	if r.vault == nil {
		return nil, errors.New("vault is required to decrypt service variables")
	}
	val, err := r.vault.Decrypt(row.EncryptedValue)
	if err != nil {
		return nil, fmt.Errorf("decrypt service variable %q: %w", row.Key, err)
	}
	return &Variable{
		ID:            row.ID,
		ServiceID:     row.ServiceID.String,
		EnvironmentID: row.EnvironmentID,
		Key:           row.Key,
		Value:         val,
		IsSecret:      row.IsSecret,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}, nil
}

func (r *ServiceVarRepo) resolveServiceScope(ctx context.Context, serviceID string) (projectID, envID, envName string, err error) {
	row, err := r.q.ResolveServiceEnvScope(ctx, serviceID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", utils.NewNotFoundError("Service", serviceID)
	}
	if err != nil {
		return "", "", "", err
	}
	return row.ProjectID, row.EnvironmentID, row.EnvironmentName, nil
}

func (r *ServiceVarRepo) Create(ctx context.Context, v *Variable) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.vault == nil {
		return errors.New("vault is required to encrypt service variables")
	}
	if v.ID == "" {
		v.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	if v.CreatedAt.IsZero() {
		v.CreatedAt = now
	}
	v.UpdatedAt = now

	projectID, envID, envName, err := r.resolveServiceScope(ctx, v.ServiceID)
	if err != nil {
		return err
	}
	if v.EnvironmentID == "" {
		v.EnvironmentID = envID
	}
	encrypted, err := r.vault.Encrypt(v.Value)
	if err != nil {
		return fmt.Errorf("encrypt service variable %q: %w", v.Key, err)
	}

	return r.q.UpsertServiceEnvVar(ctx, store.UpsertServiceEnvVarParams{
		ID:             v.ID,
		ProjectID:      projectID,
		ServiceID:      sql.NullString{String: v.ServiceID, Valid: true},
		EnvironmentID:  v.EnvironmentID,
		Key:            v.Key,
		EncryptedValue: encrypted,
		IsSecret:       v.IsSecret,
		Target:         envName,
		CreatedAt:      v.CreatedAt,
		UpdatedAt:      v.UpdatedAt,
	})
}

func (r *ServiceVarRepo) Update(ctx context.Context, v *Variable) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.vault == nil {
		return errors.New("vault is required to encrypt service variables")
	}
	v.UpdatedAt = time.Now().UTC()
	encrypted, err := r.vault.Encrypt(v.Value)
	if err != nil {
		return fmt.Errorf("encrypt service variable %q: %w", v.Key, err)
	}
	return r.q.UpdateServiceEnvVar(ctx, store.UpdateServiceEnvVarParams{
		Key:            v.Key,
		EncryptedValue: encrypted,
		IsSecret:       v.IsSecret,
		UpdatedAt:      v.UpdatedAt,
		ID:             v.ID,
	})
}

func (r *ServiceVarRepo) GetByID(ctx context.Context, id string) (*Variable, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.q.GetServiceEnvVarByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("Variable", id)
	}
	if err != nil {
		return nil, err
	}
	return r.decryptRow(row)
}

func (r *ServiceVarRepo) ListByService(ctx context.Context, serviceID string) ([]*Variable, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.q.ListServiceEnvVarsByService(ctx, sql.NullString{String: serviceID, Valid: true})
	if err != nil {
		return nil, err
	}
	list := make([]*Variable, 0, len(rows))
	for _, row := range rows {
		v, err := r.decryptRow(store.GetServiceEnvVarByIDRow(row))
		if err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, nil
}

func (r *ServiceVarRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteServiceEnvVar(ctx, id)
}
