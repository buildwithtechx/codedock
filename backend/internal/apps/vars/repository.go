package vars

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"codedock/backend/internal/utils"
	"codedock/backend/internal/vault"
)

type envVarRow struct {
	ID             string    `db:"id"`
	ServiceID      string    `db:"service_id"`
	EnvironmentID  string    `db:"environment_id"`
	Key            string    `db:"key"`
	EncryptedValue string    `db:"encrypted_value"`
	IsSecret       bool      `db:"is_secret"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type ServiceVarRepo struct {
	db    *sqlx.DB
	vault *vault.Vault
	mu    sync.Mutex
}

func NewServiceVarRepo(db *sql.DB, v *vault.Vault) *ServiceVarRepo {
	return &ServiceVarRepo{db: sqlx.NewDb(db, "pgx"), vault: v}
}

func (r *ServiceVarRepo) decryptRow(row envVarRow) (*Variable, error) {
	if r.vault == nil {
		return nil, errors.New("vault is required to decrypt service variables")
	}
	val, err := r.vault.Decrypt(row.EncryptedValue)
	if err != nil {
		return nil, fmt.Errorf("decrypt service variable %q: %w", row.Key, err)
	}
	return &Variable{
		ID:            row.ID,
		ServiceID:     row.ServiceID,
		EnvironmentID: row.EnvironmentID,
		Key:           row.Key,
		Value:         val,
		IsSecret:      row.IsSecret,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}, nil
}

func (r *ServiceVarRepo) resolveServiceScope(ctx context.Context, serviceID string) (projectID, envID, envName string, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT s.project_id, s.environment_id, COALESCE(e.name, 'production')
		FROM app_services s
		LEFT JOIN environments e ON e.id = s.environment_id
		WHERE s.id = $1`, serviceID).Scan(&projectID, &envID, &envName)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", utils.NewNotFoundError("Service", serviceID)
	}
	if err != nil {
		return "", "", "", err
	}
	return projectID, envID, envName, nil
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

	_, err = r.db.ExecContext(ctx,
		`INSERT INTO env_vars (id, project_id, service_id, environment_id, key, encrypted_value, is_secret, target, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (project_id, environment_id, service_id, key) WHERE service_id IS NOT NULL
		DO UPDATE SET encrypted_value = excluded.encrypted_value, is_secret = excluded.is_secret, updated_at = excluded.updated_at`,
		v.ID, projectID, v.ServiceID, v.EnvironmentID, v.Key, encrypted, v.IsSecret, envName, v.CreatedAt, v.UpdatedAt)
	return err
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
	_, err = r.db.ExecContext(ctx,
		`UPDATE env_vars SET key = $1, encrypted_value = $2, is_secret = $3, updated_at = $4 WHERE id = $5 AND service_id IS NOT NULL`,
		v.Key, encrypted, v.IsSecret, v.UpdatedAt, v.ID)
	return err
}

func (r *ServiceVarRepo) GetByID(ctx context.Context, id string) (*Variable, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var row envVarRow
	err := r.db.GetContext(ctx, &row,
		`SELECT id, service_id, COALESCE(environment_id, '') AS environment_id, key, encrypted_value, is_secret, created_at, updated_at
		FROM env_vars WHERE id = $1 AND service_id IS NOT NULL`, id)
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
	var rows []envVarRow
	err := r.db.SelectContext(ctx, &rows,
		`SELECT id, service_id, COALESCE(environment_id, '') AS environment_id, key, encrypted_value, is_secret, created_at, updated_at
		FROM env_vars WHERE service_id = $1 ORDER BY key ASC`, serviceID)
	if err != nil {
		return nil, err
	}
	list := make([]*Variable, 0, len(rows))
	for _, row := range rows {
		v, err := r.decryptRow(row)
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
	_, err := r.db.ExecContext(ctx, `DELETE FROM env_vars WHERE id = $1 AND service_id IS NOT NULL`, id)
	return err
}
