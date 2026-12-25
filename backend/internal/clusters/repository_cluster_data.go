package clusters

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"codedock/backend/internal/store"
)

type ClusterDataRepo struct {
	queries *store.Queries
	vault   Vault
}

func NewClusterDataRepo(db *sql.DB, vault Vault) *ClusterDataRepo {
	return &ClusterDataRepo{queries: store.New(db), vault: vault}
}

func (r *ClusterDataRepo) Create(ctx context.Context, plan *ClusterDataPlan) error {
	data, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	encrypted, err := r.vault.Encrypt(string(data))
	if err != nil {
		return err
	}
	organization, err := r.queries.GetClusterOrganizationID(ctx, store.GetClusterOrganizationIDParams{
		ID:        plan.Record.ClusterID,
		ProjectID: plan.Record.ProjectID,
	})
	if err != nil {
		return fmt.Errorf("validate database cluster ownership: %w", err)
	}
	secret, err := r.vault.Encrypt(plan.Password)
	if err != nil {
		return err
	}
	port, username, database := int32(6379), "default", "0"
	if plan.Record.Spec.Engine == "postgres" {
		port, username, database = 5432, "app", "app"
	}
	_, version, _ := strings.Cut(plan.Record.Spec.Image, ":")
	return r.queries.CreateClusterDatabase(ctx, store.CreateClusterDatabaseParams{
		ID:              plan.Record.ID,
		OrganizationID:  organization,
		ClusterID:       sql.NullString{String: plan.Record.ClusterID, Valid: plan.Record.ClusterID != ""},
		ProjectID:       plan.Record.ProjectID,
		Name:            plan.Record.Spec.Name,
		Engine:          plan.Record.Spec.Engine,
		Version:         version,
		Port:            port,
		Username:        username,
		DatabaseName:    database,
		SecretEncrypted: secret,
		EncryptedConfig: encrypted,
		UpdatedAt:       time.Now().UTC(),
	})
}

func (r *ClusterDataRepo) Get(ctx context.Context, id string) (*ClusterDataPlan, error) {
	row, err := r.queries.GetClusterDatabaseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	record := ClusterData{
		ID:        row.ID,
		ClusterID: row.ClusterID.String,
		ProjectID: row.ProjectID,
		Config:    row.EncryptedConfig,
		Status:    row.Status,
		Error:     row.Error,
		UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	data, err := r.vault.Decrypt(record.Config)
	if err != nil {
		return nil, err
	}
	var plan ClusterDataPlan
	if err := json.Unmarshal([]byte(data), &plan); err != nil {
		return nil, err
	}
	record.Spec = plan.Record.Spec
	plan.Record = record
	return &plan, nil
}

func (r *ClusterDataRepo) List(ctx context.Context, cluster string) ([]ClusterData, error) {
	ids, err := r.queries.ListClusterDatabaseIDsByCluster(ctx, sql.NullString{String: cluster, Valid: cluster != ""})
	if err != nil {
		return nil, err
	}
	result := make([]ClusterData, 0, len(ids))
	for _, id := range ids {
		plan, err := r.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		result = append(result, plan.Record)
	}
	return result, nil
}

func (r *ClusterDataRepo) ListByProject(ctx context.Context, project string) ([]ClusterData, error) {
	ids, err := r.queries.ListClusterDatabaseIDsByProject(ctx, project)
	if err != nil {
		return nil, err
	}
	result := make([]ClusterData, 0, len(ids))
	for _, id := range ids {
		plan, err := r.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		result = append(result, plan.Record)
	}
	return result, nil
}

func (r *ClusterDataRepo) Observe(ctx context.Context, id, status, message string) error {
	count, err := r.queries.ObserveClusterDatabase(ctx, store.ObserveClusterDatabaseParams{
		ID:        id,
		Status:    status,
		Error:     message,
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("cluster database disappeared")
	}
	return nil
}

func (r *ClusterDataRepo) Delete(ctx context.Context, id string) error {
	count, err := r.queries.DeleteClusterDatabase(ctx, id)
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("cluster database disappeared")
	}
	return nil
}

func (r *ClusterDataRepo) Recover(ctx context.Context) error {
	return r.queries.RecoverApplyingClusterDatabases(ctx)
}
