package backups

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (r *repo) CreateS3Destination(ctx context.Context, dest *S3Destination) error {
	if dest.ID == "" {
		dest.ID = uuid.New().String()
	}
	if dest.CreatedAt == "" {
		dest.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	secret := dest.SecretAccessKey
	if secret != "" && r.vault != nil {
		enc, err := r.vault.Encrypt(secret)
		if err != nil {
			return fmt.Errorf("failed to encrypt secret access key: %w", err)
		}
		secret = enc
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if dest.IsDefault {
		_, _ = r.db.ExecContext(ctx, `UPDATE s3_destinations SET is_default = FALSE`)
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO s3_destinations (id, organization_id, name, description, provider, endpoint, bucket, region, path_prefix, is_default, last_verified_at, last_verify_error, access_key_id, secret_access_key, created_at)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		dest.ID, dest.OrganizationID, dest.Name, dest.Description, dest.Provider, dest.Endpoint, dest.Bucket, dest.Region, dest.PathPrefix, dest.IsDefault, dest.LastVerifiedAt, dest.LastVerifyError, dest.AccessKeyID, secret, dest.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create s3 destination: %w", err)
	}
	return nil
}

func (r *repo) UpdateS3Destination(ctx context.Context, dest *S3Destination) error {
	secret := dest.SecretAccessKey
	if secret != "" && r.vault != nil {
		enc, err := r.vault.Encrypt(secret)
		if err != nil {
			return fmt.Errorf("failed to encrypt secret access key: %w", err)
		}
		secret = enc
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if dest.IsDefault {
		_, _ = r.db.ExecContext(ctx, `UPDATE s3_destinations SET is_default = FALSE WHERE id != $1`, dest.ID)
	}
	res, err := r.db.ExecContext(ctx, `UPDATE s3_destinations SET organization_id = COALESCE(NULLIF($1, ''), organization_id), name = $2, description = $3, provider = $4, endpoint = $5, bucket = $6, region = $7, path_prefix = $8, is_default = $9, access_key_id = $10, secret_access_key = $11 WHERE id = $12`,
		dest.OrganizationID, dest.Name, dest.Description, dest.Provider, dest.Endpoint, dest.Bucket, dest.Region, dest.PathPrefix, dest.IsDefault, dest.AccessKeyID, secret, dest.ID)
	if err != nil {
		return fmt.Errorf("failed to update s3 destination: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrS3DestinationNotFound
	}
	return nil
}

func (r *repo) SetDefaultDestination(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin default destination update: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE s3_destinations SET is_default = TRUE WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("set default destination: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check default destination update: %w", err)
	}
	if affected == 0 {
		return ErrS3DestinationNotFound
	}
	if _, err := tx.ExecContext(ctx, `UPDATE s3_destinations SET is_default = FALSE WHERE id != $1`, id); err != nil {
		return fmt.Errorf("clear previous default destination: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit default destination update: %w", err)
	}
	return nil
}

func (r *repo) RecordVerificationResult(ctx context.Context, id string, verified bool, errMsg string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if verified {
		now := time.Now().UTC().Format(time.RFC3339)
		_, err := r.db.ExecContext(ctx, `UPDATE s3_destinations SET last_verified_at = $1, last_verify_error = '' WHERE id = $2`, now, id)
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE s3_destinations SET last_verify_error = $1 WHERE id = $2`, errMsg, id)
	return err
}

func (r *repo) ListS3Destinations(ctx context.Context) ([]*S3Destination, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var list []*S3Destination
	err := r.db.SelectContext(ctx, &list, `SELECT id, COALESCE(organization_id, '') as organization_id, name, COALESCE(description, '') as description, COALESCE(provider, '') as provider, endpoint, bucket, COALESCE(region, '') as region, COALESCE(path_prefix, '') as path_prefix, is_default, last_verified_at, COALESCE(last_verify_error, '') as last_verify_error, COALESCE(access_key_id, '') as access_key_id, COALESCE(secret_access_key, '') as secret_access_key, created_at
		FROM s3_destinations ORDER BY is_default DESC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to list s3 destinations: %w", err)
	}
	if list == nil {
		list = make([]*S3Destination, 0)
	}
	if r.vault != nil {
		for _, dest := range list {
			if dest.SecretAccessKey != "" {
				dec, err := r.vault.Decrypt(dest.SecretAccessKey)
				if err != nil {
					return nil, fmt.Errorf("failed to decrypt secret access key for destination %s: %w", dest.ID, err)
				}
				dest.SecretAccessKey = dec
			}
		}
	}
	return list, nil
}

func (r *repo) GetS3Destination(ctx context.Context, id string) (*S3Destination, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var dest S3Destination
	err := r.db.GetContext(ctx, &dest, `SELECT id, COALESCE(organization_id, '') as organization_id, name, COALESCE(description, '') as description, COALESCE(provider, '') as provider, endpoint, bucket, COALESCE(region, '') as region, COALESCE(path_prefix, '') as path_prefix, is_default, last_verified_at, COALESCE(last_verify_error, '') as last_verify_error, COALESCE(access_key_id, '') as access_key_id, COALESCE(secret_access_key, '') as secret_access_key, created_at
		FROM s3_destinations WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrS3DestinationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get s3 destination %s: %w", id, err)
	}
	if dest.SecretAccessKey != "" && r.vault != nil {
		dec, err := r.vault.Decrypt(dest.SecretAccessKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt secret access key for destination %s: %w", id, err)
		}
		dest.SecretAccessKey = dec
	}
	return &dest, nil
}

func (r *repo) DeleteS3Destination(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	res, err := r.db.ExecContext(ctx, "DELETE FROM s3_destinations WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete s3 destination: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrS3DestinationNotFound
	}
	return nil
}
