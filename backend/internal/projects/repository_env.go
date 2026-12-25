package projects

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
	"codedock/backend/internal/vault"
)

const legacyPlainPrefix = "legacy-plain:"

type EnvRepo struct {
	q     *store.Queries
	vault *vault.Vault
}

func NewEnvRepo(db *sql.DB, v *vault.Vault) *EnvRepo {
	return &EnvRepo{q: store.New(db), vault: v}
}

func (r *EnvRepo) defaultEnvironmentID(ctx context.Context, projectID string) (string, error) {
	envID, err := r.q.GetProjectDefaultEnvironmentID(ctx, projectID)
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
	rows, err := r.q.ListProjectEnvVarsForEnvironment(ctx, store.ListProjectEnvVarsForEnvironmentParams{
		ProjectID:     projectID,
		EnvironmentID: environmentID,
	})
	if err != nil {
		return nil, err
	}
	envs := make(map[string]string, len(rows))
	for _, row := range rows {
		if r.vault == nil {
			return nil, fmt.Errorf("vault is required to decrypt env vars")
		}
		plaintext, err := r.vault.Decrypt(row.EncryptedValue)
		if err != nil {
			return nil, fmt.Errorf("decrypt env var %q: %w", row.Key, err)
		}
		envs[row.Key] = plaintext
	}
	return envs, nil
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
	return r.q.UpsertProjectEnvVarForEnvironment(ctx, store.UpsertProjectEnvVarForEnvironmentParams{
		ID:             uuid.NewString(),
		ProjectID:      projectID,
		EnvironmentID:  environmentID,
		Key:            key,
		EncryptedValue: encrypted,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
}

// MigrateLegacyPlaintext encrypts any rows copied from the dropped plaintext service_vars table.
func (r *EnvRepo) MigrateLegacyPlaintext(ctx context.Context) error {
	if r.vault == nil {
		return nil
	}
	items, err := r.q.ListLegacyPlaintextEnvVars(ctx, legacyPlainPrefix+"%")
	if err != nil {
		return err
	}
	for _, item := range items {
		encrypted, err := r.vault.Encrypt(strings.TrimPrefix(item.EncryptedValue, legacyPlainPrefix))
		if err != nil {
			return fmt.Errorf("encrypt migrated env var %s: %w", item.ID, err)
		}
		if err := r.q.UpdateEnvVarEncryptedValue(ctx, store.UpdateEnvVarEncryptedValueParams{
			EncryptedValue: encrypted,
			UpdatedAt:      time.Now().UTC(),
			ID:             item.ID,
		}); err != nil {
			return err
		}
	}
	return nil
}
