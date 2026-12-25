package servers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"codedock/backend/internal/store"
)

type postgresRepository struct {
	queries *store.Queries
	vault   Vault
}

func NewRepository(db *sql.DB, vault Vault) Repository {
	return &postgresRepository{queries: store.New(db), vault: vault}
}

func nullTimeFromPtr(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func nullInt64FromPtr(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

func (r *postgresRepository) encryptSSHSecrets(server *Server) (string, string, string, error) {
	sshKey, err := r.encryptSecret(server.SSHKey)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to encrypt SSH key: %w", err)
	}
	sshPrivateKey, err := r.encryptSecret(server.SSHPrivateKey)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to encrypt SSH private key: %w", err)
	}
	sshPassword, err := r.encryptSecret(server.SSHPassword)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to encrypt SSH password: %w", err)
	}
	return sshKey, sshPrivateKey, sshPassword, nil
}

func (r *postgresRepository) Create(ctx context.Context, server *Server) error {
	sshKey, sshPrivateKey, sshPassword, err := r.encryptSSHSecrets(server)
	if err != nil {
		return err
	}
	err = r.queries.CreateServer(ctx, store.CreateServerParams{
		ID:                    server.ID,
		UserID:                server.UserID,
		Name:                  server.Name,
		IpAddress:             server.IPAddress,
		IsLocal:               server.IsLocal,
		SshHost:               server.SSHHost,
		SshPort:               int32(server.SSHPort),
		SshUser:               server.SSHUser,
		SshAuthMethod:         server.SSHAuthMethod,
		SshKey:                sshKey,
		SshPrivateKey:         sshPrivateKey,
		SshPassword:           sshPassword,
		SshTransport:          server.SSHTransport,
		SshJumpHost:           server.SSHJumpHost,
		Status:                string(server.Status),
		Provider:              server.Provider,
		ExternalID:            server.ExternalID,
		Region:                server.Region,
		ServerType:            server.ServerType,
		WorkerToken:           server.WorkerToken,
		LastSeenAt:            nullTimeFromPtr(server.LastSeenAt),
		Metrics:               string(server.Metrics),
		BuildCacheBudgetBytes: nullInt64FromPtr(server.BuildCacheBudgetBytes),
		CreatedAt:             server.CreatedAt,
		UpdatedAt:             server.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to create server: %w", err)
	}
	return nil
}

func (r *postgresRepository) Update(ctx context.Context, server *Server) error {
	sshKey, sshPrivateKey, sshPassword, err := r.encryptSSHSecrets(server)
	if err != nil {
		return err
	}
	err = r.queries.UpdateServer(ctx, store.UpdateServerParams{
		Name:                  server.Name,
		IpAddress:             server.IPAddress,
		IsLocal:               server.IsLocal,
		SshHost:               server.SSHHost,
		SshPort:               int32(server.SSHPort),
		SshUser:               server.SSHUser,
		SshAuthMethod:         server.SSHAuthMethod,
		SshKey:                sshKey,
		SshPrivateKey:         sshPrivateKey,
		SshPassword:           sshPassword,
		SshTransport:          server.SSHTransport,
		SshJumpHost:           server.SSHJumpHost,
		Status:                string(server.Status),
		Provider:              server.Provider,
		ExternalID:            server.ExternalID,
		Region:                server.Region,
		ServerType:            server.ServerType,
		BuildCacheBudgetBytes: nullInt64FromPtr(server.BuildCacheBudgetBytes),
		UpdatedAt:             server.UpdatedAt,
		ID:                    server.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to update server: %w", err)
	}
	return nil
}

func (r *postgresRepository) mapServer(
	id, userID, name, ipAddress string,
	isLocal bool,
	sshHost string,
	sshPort int32,
	sshUser, sshAuthMethod, sshKey, sshPrivateKey, sshPassword, sshTransport, sshJumpHost string,
	status, provider, externalID, region, serverType, workerToken string,
	lastSeenAt sql.NullTime,
	metrics string,
	buildCacheBudget sql.NullInt64,
	createdAt, updatedAt time.Time,
) (*Server, error) {
	s := &Server{
		ID:            id,
		UserID:        userID,
		Name:          name,
		IPAddress:     ipAddress,
		IsLocal:       isLocal,
		SSHHost:       sshHost,
		SSHPort:       int(sshPort),
		SSHUser:       sshUser,
		SSHAuthMethod: sshAuthMethod,
		SSHKey:        sshKey,
		SSHPrivateKey: sshPrivateKey,
		SSHPassword:   sshPassword,
		SSHTransport:  sshTransport,
		SSHJumpHost:   sshJumpHost,
		Status:        ServerStatus(status),
		Provider:      provider,
		ExternalID:    externalID,
		Region:        region,
		ServerType:    serverType,
		WorkerToken:   workerToken,
		CreatedAt:     createdAt,
		UpdatedAt:     updatedAt,
	}
	if lastSeenAt.Valid {
		t := lastSeenAt.Time
		s.LastSeenAt = &t
	}
	if buildCacheBudget.Valid {
		b := buildCacheBudget.Int64
		s.BuildCacheBudgetBytes = &b
	}
	if metrics != "" {
		s.Metrics = json.RawMessage(metrics)
	} else {
		s.Metrics = json.RawMessage("{}")
	}
	if err := r.decryptSecrets(s); err != nil {
		return nil, err
	}
	return s, nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (*Server, error) {
	row, err := r.queries.GetServerByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan server: %w", err)
	}
	return r.mapServer(
		row.ID, row.UserID, row.Name, row.IpAddress, row.IsLocal,
		row.SshHost, row.SshPort, row.SshUser, row.SshAuthMethod,
		row.SshKey, row.SshPrivateKey, row.SshPassword, row.SshTransport, row.SshJumpHost,
		row.Status, row.Provider, row.ExternalID, row.Region, row.ServerType, row.WorkerToken,
		row.LastSeenAt, row.Metrics, row.BuildCacheBudgetBytes, row.CreatedAt, row.UpdatedAt,
	)
}

func (r *postgresRepository) GetByToken(ctx context.Context, token string) (*Server, error) {
	row, err := r.queries.GetServerByWorkerToken(ctx, token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan server: %w", err)
	}
	return r.mapServer(
		row.ID, row.UserID, row.Name, row.IpAddress, row.IsLocal,
		row.SshHost, row.SshPort, row.SshUser, row.SshAuthMethod,
		row.SshKey, row.SshPrivateKey, row.SshPassword, row.SshTransport, row.SshJumpHost,
		row.Status, row.Provider, row.ExternalID, row.Region, row.ServerType, row.WorkerToken,
		row.LastSeenAt, row.Metrics, row.BuildCacheBudgetBytes, row.CreatedAt, row.UpdatedAt,
	)
}

func (r *postgresRepository) ListByUser(ctx context.Context, userID string, search string) ([]*Server, error) {
	search = strings.TrimSpace(search)
	pattern := "%" + search + "%"
	rows, err := r.queries.ListServersByUser(ctx, store.ListServersByUserParams{
		UserID:  userID,
		Column2: search,
		Name:    pattern,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list servers: %w", err)
	}
	servers := make([]*Server, 0, len(rows))
	for _, row := range rows {
		s, err := r.mapServer(
			row.ID, row.UserID, row.Name, row.IpAddress, row.IsLocal,
			row.SshHost, row.SshPort, row.SshUser, row.SshAuthMethod,
			row.SshKey, row.SshPrivateKey, row.SshPassword, row.SshTransport, row.SshJumpHost,
			row.Status, row.Provider, row.ExternalID, row.Region, row.ServerType, row.WorkerToken,
			row.LastSeenAt, row.Metrics, row.BuildCacheBudgetBytes, row.CreatedAt, row.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		servers = append(servers, s)
	}
	return servers, nil
}

func (r *postgresRepository) SearchIDsByName(ctx context.Context, term string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 200
	}
	pattern := "%" + strings.TrimSpace(term) + "%"
	ids, err := r.queries.SearchServerIDsByName(ctx, store.SearchServerIDsByNameParams{
		Name:  pattern,
		Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("search server ids by name: %w", err)
	}
	return ids, nil
}

func (r *postgresRepository) UpdateStatus(ctx context.Context, id string, status ServerStatus) error {
	return r.queries.UpdateServerStatus(ctx, store.UpdateServerStatusParams{
		Status: string(status),
		ID:     id,
	})
}

func (r *postgresRepository) UpdateMetrics(ctx context.Context, id string, metricsJSON []byte) error {
	return r.queries.UpdateServerMetrics(ctx, store.UpdateServerMetricsParams{
		Metrics: string(metricsJSON),
		ID:      id,
	})
}

func (r *postgresRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteServer(ctx, id)
}

func (r *postgresRepository) encryptSecret(value string) (string, error) {
	if value == "" || r.vault == nil {
		return value, nil
	}
	if _, err := r.vault.Decrypt(value); err == nil {
		return value, nil
	}
	return r.vault.Encrypt(value)
}

func (r *postgresRepository) decryptSecrets(server *Server) error {
	if r.vault == nil {
		return nil
	}
	for _, field := range []*string{&server.SSHKey, &server.SSHPrivateKey, &server.SSHPassword} {
		if *field == "" {
			continue
		}
		if value, err := r.vault.Decrypt(*field); err == nil {
			*field = value
		}
	}
	return nil
}
