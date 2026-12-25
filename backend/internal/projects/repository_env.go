package projects

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"codedock/backend/internal/vault"
)

const legacyPlainPrefix = "legacy-plain:"

type EnvRepo struct {
	db    *sqlx.DB
	vault *vault.Vault
}

func NewEnvRepo(db *sql.DB, v *vault.Vault) *EnvRepo {
	return &EnvRepo{db: sqlx.NewDb(db, "pgx"), vault: v}
}

func (r *EnvRepo) defaultEnvironmentID(ctx context.Context, projectID string) (string, error) {
	var envID string
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM environments WHERE project_id = $1 ORDER BY is_default DESC, created_at ASC LIMIT 1`,
		projectID,
	).Scan(&envID)
	if err != nil {
		return "", fmt.Errorf("resolve default environment for project %s: %w", projectID, err)
	}
	return envID, nil
}

func (r *EnvRepo) GetVars(ctx context.Context, projectID string) (map[string]string, error) {
	envID, err := r.defaultEnvironmentID(ctx, projectID)
	if err != nil {
		return map[string]string{}, nil
	}
	return r.GetVarsForEnvironment(ctx, projectID, envID)
}

func (r *EnvRepo) GetVarsForEnvironment(ctx context.Context, projectID, environmentID string) (map[string]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT key, encrypted_value FROM env_vars WHERE project_id = $1 AND environment_id = $2 AND service_id IS NULL`,
		projectID, environmentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	envs := make(map[string]string)
	for rows.Next() {
		var key, encrypted string
		if err := rows.Scan(&key, &encrypted); err != nil {
			return nil, err
		}
		if r.vault == nil {
			return nil, fmt.Errorf("vault is required to decrypt env vars")
		}
		plaintext, err := r.vault.Decrypt(encrypted)
		if err != nil {
			return nil, fmt.Errorf("decrypt env var %q: %w", key, err)
		}
		envs[key] = plaintext
	}
	return envs, rows.Err()
}

func (r *EnvRepo) SetVar(ctx context.Context, projectID, key, plaintextValue string) error {
	envID, err := r.defaultEnvironmentID(ctx, projectID)
	if err != nil {
		return err
	}
	return r.SetVarForEnvironment(ctx, projectID, envID, key, plaintextValue)
}

func (r *EnvRepo) SetVarForEnvironment(ctx context.Context, projectID, environmentID, key, plaintextValue string) error {
	if r.vault == nil {
		return fmt.Errorf("vault is required to encrypt env vars")
	}
	encrypted, err := r.vault.Encrypt(plaintextValue)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO env_vars (id, project_id, environment_id, service_id, key, encrypted_value, created_at, updated_at)
		 VALUES ($1, $2, $3, NULL, $4, $5, $6, $7)
		 ON CONFLICT (project_id, environment_id, key) WHERE service_id IS NULL
		 DO UPDATE SET encrypted_value = excluded.encrypted_value, updated_at = excluded.updated_at`,
		uuid.NewString(), projectID, environmentID, key, encrypted, now, now,
	)
	return err
}

// MigrateLegacyPlaintext encrypts any rows copied from the dropped plaintext service_vars table.
func (r *EnvRepo) MigrateLegacyPlaintext(ctx context.Context) error {
	if r.vault == nil {
		return nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, encrypted_value FROM env_vars WHERE encrypted_value LIKE $1`,
		legacyPlainPrefix+"%",
	)
	if err != nil {
		return err
	}
	type pending struct {
		id  string
		val string
	}
	var items []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.val); err != nil {
			rows.Close()
			return err
		}
		items = append(items, p)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, item := range items {
		encrypted, err := r.vault.Encrypt(strings.TrimPrefix(item.val, legacyPlainPrefix))
		if err != nil {
			return fmt.Errorf("encrypt migrated env var %s: %w", item.id, err)
		}
		if _, err := r.db.ExecContext(ctx,
			`UPDATE env_vars SET encrypted_value = $1, updated_at = $2 WHERE id = $3`,
			encrypted, time.Now().UTC(), item.id,
		); err != nil {
			return err
		}
	}
	return nil
}
