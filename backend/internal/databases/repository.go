package databases

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
	"codedock/backend/internal/vault"
)

type sqlRepository struct {
	queries *store.Queries
	vault   *vault.Vault
}

func NewRepository(db *sql.DB, v *vault.Vault) Repository {
	if db == nil {
		return &sqlRepository{vault: v}
	}
	return &sqlRepository{queries: store.New(db), vault: v}
}

func containsLikePattern(term string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
	return "%" + escaped + "%"
}

func (r *sqlRepository) Create(ctx context.Context, d *Database) error {
	if d.Password != "" && r.vault != nil {
		enc, err := r.vault.Encrypt(d.Password)
		if err != nil {
			return fmt.Errorf("failed to encrypt database password: %w", err)
		}
		d.EncryptedPassword = enc
	}

	return r.queries.CreateDatabase(ctx, store.CreateDatabaseParams{
		ID:                 d.ID,
		ProjectID:          d.ProjectID,
		EnvironmentID:      d.EnvironmentID,
		Name:               d.Name,
		Engine:             string(d.Engine),
		Version:            d.Version,
		Username:           d.Username,
		EncryptedPassword:  d.EncryptedPassword,
		DatabaseName:       d.DatabaseName,
		InternalHost:       d.InternalHost,
		Port:               int32(d.Port),
		ExternalPort:       int32(d.ExternalPort),
		InternalDns:        d.InternalDNS,
		ExternalDns:        d.ExternalDNS,
		VolumePath:         d.VolumePath,
		ContainerID:        d.ContainerID,
		Status:             string(d.Status),
		CustomArgs:         d.CustomArgs,
		LogicalReplication: d.LogicalReplication,
		CpuLimit:           d.CPULimit,
		MemoryLimit:        int32(d.MemoryLimit),
		CreatedAt:          d.CreatedAt,
		UpdatedAt:          d.UpdatedAt,
	})
}

func (r *sqlRepository) decryptPassword(d *Database) {
	if d.EncryptedPassword != "" && r.vault != nil {
		if dec, err := r.vault.Decrypt(d.EncryptedPassword); err == nil {
			d.Password = dec
		}
	}
}

func mapDatabase(
	id, projectID, environmentID, name, engine, version string,
	username, encryptedPassword, databaseName, internalHost string,
	port, externalPort int32,
	internalDNS, externalDNS, volumePath, containerID, status string,
	customArgs string, logicalReplication bool,
	cpuLimit float64, memoryLimit int32,
	createdAt, updatedAt time.Time,
) *Database {
	return &Database{
		ID:                 id,
		ProjectID:          projectID,
		EnvironmentID:      environmentID,
		Name:               name,
		Engine:             DatabaseEngine(engine),
		Version:            version,
		Username:           username,
		EncryptedPassword:  encryptedPassword,
		DatabaseName:       databaseName,
		InternalHost:       internalHost,
		Port:               int(port),
		ExternalPort:       int(externalPort),
		InternalDNS:        internalDNS,
		ExternalDNS:        externalDNS,
		VolumePath:         volumePath,
		ContainerID:        containerID,
		Status:             DatabaseStatus(status),
		CustomArgs:         customArgs,
		LogicalReplication: logicalReplication,
		CPULimit:           cpuLimit,
		MemoryLimit:        int(memoryLimit),
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
	}
}

func (r *sqlRepository) GetByID(ctx context.Context, id string) (*Database, error) {
	row, err := r.queries.GetDatabaseByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDatabaseNotFound
		}
		return nil, err
	}
	d := mapDatabase(
		row.ID, row.ProjectID, row.EnvironmentID, row.Name, row.Engine, row.Version,
		row.Username, row.EncryptedPassword, row.DatabaseName, row.InternalHost,
		row.Port, row.ExternalPort,
		row.InternalDns, row.ExternalDns, row.VolumePath, row.ContainerID, row.Status,
		row.CustomArgs, row.LogicalReplication,
		row.CpuLimit, row.MemoryLimit,
		row.CreatedAt, row.UpdatedAt,
	)
	r.decryptPassword(d)
	return d, nil
}

func (r *sqlRepository) ListAll(ctx context.Context, search string) ([]*Database, error) {
	search = strings.TrimSpace(search)
	pattern := containsLikePattern(search)
	rows, err := r.queries.ListDatabases(ctx, store.ListDatabasesParams{
		Column1: search,
		Column2: pattern,
	})
	if err != nil {
		return nil, err
	}
	list := make([]*Database, 0, len(rows))
	for _, row := range rows {
		d := mapDatabase(
			row.ID, row.ProjectID, row.EnvironmentID, row.Name, row.Engine, row.Version,
			row.Username, row.EncryptedPassword, row.DatabaseName, row.InternalHost,
			row.Port, row.ExternalPort,
			row.InternalDns, row.ExternalDns, row.VolumePath, row.ContainerID, row.Status,
			row.CustomArgs, row.LogicalReplication,
			row.CpuLimit, row.MemoryLimit,
			row.CreatedAt, row.UpdatedAt,
		)
		r.decryptPassword(d)
		list = append(list, d)
	}
	return list, nil
}

func (r *sqlRepository) ListByProject(ctx context.Context, projectID string) ([]*Database, error) {
	rows, err := r.queries.ListDatabasesByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	list := make([]*Database, 0, len(rows))
	for _, row := range rows {
		d := mapDatabase(
			row.ID, row.ProjectID, row.EnvironmentID, row.Name, row.Engine, row.Version,
			row.Username, row.EncryptedPassword, row.DatabaseName, row.InternalHost,
			row.Port, row.ExternalPort,
			row.InternalDns, row.ExternalDns, row.VolumePath, row.ContainerID, row.Status,
			row.CustomArgs, row.LogicalReplication,
			row.CpuLimit, row.MemoryLimit,
			row.CreatedAt, row.UpdatedAt,
		)
		r.decryptPassword(d)
		list = append(list, d)
	}
	return list, nil
}

func (r *sqlRepository) Update(ctx context.Context, d *Database) error {
	if d.Password != "" && r.vault != nil {
		enc, err := r.vault.Encrypt(d.Password)
		if err != nil {
			return fmt.Errorf("failed to encrypt database password: %w", err)
		}
		d.EncryptedPassword = enc
	}

	return r.queries.UpdateDatabase(ctx, store.UpdateDatabaseParams{
		ID:                 d.ID,
		Name:               d.Name,
		Version:            d.Version,
		Username:           d.Username,
		EncryptedPassword:  d.EncryptedPassword,
		DatabaseName:       d.DatabaseName,
		InternalHost:       d.InternalHost,
		Port:               int32(d.Port),
		ExternalPort:       int32(d.ExternalPort),
		InternalDns:        d.InternalDNS,
		ExternalDns:        d.ExternalDNS,
		VolumePath:         d.VolumePath,
		ContainerID:        d.ContainerID,
		Status:             string(d.Status),
		CustomArgs:         d.CustomArgs,
		LogicalReplication: d.LogicalReplication,
		CpuLimit:           d.CPULimit,
		MemoryLimit:        int32(d.MemoryLimit),
		UpdatedAt:          d.UpdatedAt,
	})
}

func (r *sqlRepository) UpdateStatus(ctx context.Context, id string, status DatabaseStatus, containerID string) error {
	return r.queries.UpdateDatabaseStatus(ctx, store.UpdateDatabaseStatusParams{
		ID:          id,
		Status:      string(status),
		ContainerID: containerID,
		UpdatedAt:   time.Now(),
	})
}

func (r *sqlRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteDatabase(ctx, id)
}

func (r *sqlRepository) GetNextAvailablePort(ctx context.Context) (int, error) {
	maxPort, err := r.queries.GetMaxDatabasePort(ctx)
	if err != nil {
		return 0, err
	}
	if maxPort < 5432 {
		return 5432, nil
	}
	return int(maxPort) + 1, nil
}

func (r *sqlRepository) ProjectExists(ctx context.Context, projectID string) (bool, error) {
	if r.queries == nil || projectID == "" {
		return false, nil
	}
	count, err := r.queries.CountDatabaseProjectByID(ctx, projectID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *sqlRepository) IsProjectMemberOrOwner(ctx context.Context, projectID, userID, userRole string) bool {
	if userRole == "owner" || userRole == "admin" {
		return true
	}
	if r.queries == nil || projectID == "" || userID == "" {
		return false
	}
	count, err := r.queries.CountAcceptedProjectMember(ctx, store.CountAcceptedProjectMemberParams{
		ID:     projectID,
		UserID: sql.NullString{String: userID, Valid: true},
	})
	if err != nil {
		return false
	}
	return count > 0
}

func (r *sqlRepository) GetCustomDNSResolvers(ctx context.Context) string {
	if r.queries == nil {
		return ""
	}
	dns, err := r.queries.GetDatabaseCustomDNSResolvers(ctx)
	if err != nil {
		return ""
	}
	return dns
}

func (r *sqlRepository) LogAction(ctx context.Context, entry AuditLogEntry) {
	if r.queries == nil {
		return
	}
	detailsJSON, _ := json.Marshal(entry.Details)
	_ = r.queries.InsertDatabaseAuditLog(ctx, store.InsertDatabaseAuditLogParams{
		ID:        uuid.NewString(),
		UserID:    entry.UserID,
		Action:    entry.Action,
		Resource:  entry.Resource,
		IpAddress: entry.IPAddress,
		Details:   string(detailsJSON),
		CreatedAt: time.Now(),
	})
}
