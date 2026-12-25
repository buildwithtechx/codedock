package clusters

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"codedock/backend/internal/store"
)

type ClusterRepo struct {
	db      *sqlx.DB
	queries *store.Queries
	vault   Vault
}

func NewClusterRepo(db *sql.DB, vault Vault) *ClusterRepo {
	return &ClusterRepo{db: sqlx.NewDb(db, "pgx"), queries: store.New(db), vault: vault}
}

func (r *ClusterRepo) Get(ctx context.Context, id string) (*Cluster, error) {
	row, err := r.queries.GetClusterByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load cluster: %w", err)
	}
	token, err := r.vault.Decrypt(row.EncryptedToken)
	if err != nil {
		return nil, fmt.Errorf("decrypt cluster token: %w", err)
	}
	cluster := Cluster{
		ID:             row.ID,
		ProjectID:      row.ProjectID,
		OrganizationID: row.OrganizationID,
		Name:           row.Name,
		Version:        row.Version,
		Controls:       int(row.Controls),
		NodesJSON:      row.NodesJson,
		JoinToken:      string(token),
		Revision:       int(row.Revision),
		Status:         row.Status,
		Error:          row.Error,
		UpdatedAt:      row.UpdatedAt,
	}
	if err := json.Unmarshal([]byte(cluster.NodesJSON), &cluster.Nodes); err != nil {
		return nil, err
	}
	return &cluster, nil
}

func (r *ClusterRepo) List(ctx context.Context, project string) ([]Cluster, error) {
	rows, err := r.queries.ListClustersByProject(ctx, project)
	if err != nil {
		return nil, err
	}
	result := make([]Cluster, 0, len(rows))
	for _, row := range rows {
		c := Cluster{
			ID:             row.ID,
			ProjectID:      row.ProjectID,
			OrganizationID: row.OrganizationID,
			Name:           row.Name,
			Version:        row.Version,
			Controls:       int(row.Controls),
			NodesJSON:      row.NodesJson,
			Revision:       int(row.Revision),
			Status:         row.Status,
			Error:          row.Error,
			UpdatedAt:      row.UpdatedAt,
		}
		if err := json.Unmarshal([]byte(c.NodesJSON), &c.Nodes); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, nil
}

func (r *ClusterRepo) Save(ctx context.Context, cluster *Cluster, previous int) error {
	nodes, err := json.Marshal(cluster.Nodes)
	if err != nil {
		return err
	}
	token, err := r.vault.Encrypt(cluster.JoinToken)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if cluster.Controls != 1 && cluster.Controls != 3 {
		cluster.Controls = 1
	}
	if previous == 0 {
		return r.queries.CreateCluster(ctx, store.CreateClusterParams{
			ID:             cluster.ID,
			ProjectID:      cluster.ProjectID,
			OrganizationID: cluster.OrganizationID,
			Name:           cluster.Name,
			Version:        cluster.Version,
			Controls:       int32(cluster.Controls),
			NodesJson:      string(nodes),
			EncryptedToken: token,
			UpdatedAt:      now,
		})
	}
	count, err := r.queries.UpdateClusterReviewed(ctx, store.UpdateClusterReviewedParams{
		Name:      cluster.Name,
		Version:   cluster.Version,
		Controls:  int32(cluster.Controls),
		NodesJson: string(nodes),
		UpdatedAt: now,
		ID:        cluster.ID,
		ProjectID: cluster.ProjectID,
		Revision:  int32(previous),
		Target:    "cluster:" + cluster.ID,
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("cluster changed or an operation is active")
	}
	return nil
}

func (r *ClusterRepo) Observe(ctx context.Context, id, status, message string) error {
	return r.queries.ObserveCluster(ctx, store.ObserveClusterParams{
		ID:        id,
		Status:    status,
		Error:     message,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (r *ClusterRepo) Recover(ctx context.Context) error {
	return r.queries.RecoverApplyingClusters(ctx)
}
