package clusters

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type RedisSnapshotRepo struct {
	queries *store.Queries
}

func NewRedisSnapshotRepo(db *sql.DB) *RedisSnapshotRepo {
	return &RedisSnapshotRepo{queries: store.New(db)}
}

func nullableID(id string) sql.NullString {
	return sql.NullString{String: id, Valid: id != ""}
}

func (r *RedisSnapshotRepo) Create(ctx context.Context, snapshot *RedisSnapshot) error {
	if snapshot.ID == "" {
		snapshot.ID = uuid.NewString()
	}
	if snapshot.CreatedAt == "" {
		snapshot.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	return r.queries.CreateRedisSnapshot(ctx, store.CreateRedisSnapshotParams{
		ID:              snapshot.ID,
		DatabaseID:      snapshot.DatabaseID,
		ProjectID:       snapshot.ProjectID,
		ClusterID:       snapshot.ClusterID,
		S3DestinationID: nullableID(snapshot.S3DestinationID),
		S3Key:           snapshot.S3Key,
		SizeBytes:       int32(snapshot.SizeBytes),
		Status:          snapshot.Status,
		Error:           snapshot.Error,
		CreatedAt:       snapshot.CreatedAt,
	})
}

func (r *RedisSnapshotRepo) List(ctx context.Context, databaseID string) ([]RedisSnapshot, error) {
	rows, err := r.queries.ListRedisSnapshotsByDatabase(ctx, databaseID)
	if err != nil {
		return nil, fmt.Errorf("list redis snapshots: %w", err)
	}
	result := make([]RedisSnapshot, 0, len(rows))
	for _, row := range rows {
		result = append(result, RedisSnapshot{
			ID:              row.ID,
			DatabaseID:      row.DatabaseID,
			ProjectID:       row.ProjectID,
			ClusterID:       row.ClusterID,
			S3DestinationID: row.S3DestinationID,
			S3Key:           row.S3Key,
			SizeBytes:       int64(row.SizeBytes),
			Status:          row.Status,
			Error:           row.Error,
			CreatedAt:       row.CreatedAt,
		})
	}
	return result, nil
}

func (r *RedisSnapshotRepo) Get(ctx context.Context, id string) (*RedisSnapshot, error) {
	row, err := r.queries.GetRedisSnapshotByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &RedisSnapshot{
		ID:              row.ID,
		DatabaseID:      row.DatabaseID,
		ProjectID:       row.ProjectID,
		ClusterID:       row.ClusterID,
		S3DestinationID: row.S3DestinationID,
		S3Key:           row.S3Key,
		SizeBytes:       int64(row.SizeBytes),
		Status:          row.Status,
		Error:           row.Error,
		CreatedAt:       row.CreatedAt,
	}, nil
}
