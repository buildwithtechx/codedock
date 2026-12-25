package apps

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"codedock/backend/internal/store"
)

type RuntimeRepo struct {
	db    *sqlx.DB
	q     *store.Queries
	vault Vault
}

func NewRuntimeRepo(db *sql.DB, vault Vault) *RuntimeRepo {
	return &RuntimeRepo{db: sqlx.NewDb(db, "pgx"), q: store.New(db), vault: vault}
}

func (r *RuntimeRepo) Get(ctx context.Context, id string) (*ServiceRuntime, error) {
	row, err := r.q.GetServiceRuntime(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return &ServiceRuntime{ServiceID: id, RuntimeKind: "docker", Target: RuntimeTarget{Kind: "docker"}, Status: "CONFIGURED"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load runtime target: %w", err)
	}
	runtime := ServiceRuntime{
		RuntimeKind: row.RuntimeKind,
		ServiceID:   row.ServiceID,
		ProjectID:   row.ProjectID,
		Revision:    int(row.Revision),
		Status:      row.Status,
		Error:       row.Error,
		Journal:     row.EncryptedJournal,
		Config:      row.EncryptedConfig,
		UpdatedAt:   row.UpdatedAt,
	}
	config, err := r.vault.Decrypt(runtime.Config)
	if err != nil {
		return nil, fmt.Errorf("decrypt runtime target: %w", err)
	}
	if err := json.Unmarshal([]byte(config), &runtime.Target); err != nil {
		return nil, fmt.Errorf("decode runtime target: %w", err)
	}
	if runtime.Journal != "" {
		journal, err := r.vault.Decrypt(runtime.Journal)
		if err != nil {
			return nil, fmt.Errorf("decrypt runtime recovery journal: %w", err)
		}
		runtime.Journal = journal
	}
	return &runtime, nil
}

func (r *RuntimeRepo) Save(ctx context.Context, runtime *ServiceRuntime, revision int) error {
	if runtime.Target.Kind == "" {
		runtime.Target.Kind = "docker"
	}
	if runtime.Target.Kind != "docker" && runtime.Target.Kind != "kubernetes" && runtime.Target.Kind != "bare" {
		return fmt.Errorf("unsupported runtime destination")
	}
	config, err := json.Marshal(runtime.Target)
	if err != nil {
		return err
	}
	encrypted, err := r.vault.Encrypt(string(config))
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if revision == 0 {
		err := r.q.CreateServiceRuntime(ctx, store.CreateServiceRuntimeParams{
			ServiceID:       runtime.ServiceID,
			ProjectID:       runtime.ProjectID,
			EncryptedConfig: encrypted,
			UpdatedAt:       now,
			RuntimeKind:     runtime.Target.Kind,
		})
		if err != nil {
			return fmt.Errorf("runtime target already configured or invalid: %w", err)
		}
		return nil
	}
	count, err := r.q.UpdateServiceRuntime(ctx, store.UpdateServiceRuntimeParams{
		EncryptedConfig: encrypted,
		RuntimeKind:     runtime.Target.Kind,
		UpdatedAt:       now,
		ServiceID:       runtime.ServiceID,
		ProjectID:       runtime.ProjectID,
		Revision:        int32(revision),
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("runtime changed or recovery is pending")
	}
	return nil
}

func (r *RuntimeRepo) Begin(ctx context.Context, id string, revision int, journal string) error {
	encrypted, err := r.vault.Encrypt(journal)
	if err != nil {
		return err
	}
	count, err := r.q.BeginServiceRuntime(ctx, store.BeginServiceRuntimeParams{
		EncryptedJournal: encrypted,
		UpdatedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		ServiceID:        id,
		Revision:         int32(revision),
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("another runtime operation or recovery owns this service")
	}
	return nil
}

func (r *RuntimeRepo) Observe(ctx context.Context, id, status, message string, clearJournal bool) error {
	count, err := r.q.ObserveServiceRuntime(ctx, store.ObserveServiceRuntimeParams{
		Status:    status,
		Error:     message,
		Column3:   clearJournal,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		ServiceID: id,
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("runtime target disappeared")
	}
	return nil
}

func (r *RuntimeRepo) Pending(ctx context.Context) ([]string, error) {
	result, err := r.q.ListPendingServiceRuntimes(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return []string{}, nil
	}
	return result, nil
}
