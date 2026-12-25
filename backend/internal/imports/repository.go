package imports

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type postgresMigrationRepository struct {
	queries *store.Queries
	vault   Vault
}

func NewMigrationRepository(db *sql.DB, vault Vault) MigrationRepository {
	return &postgresMigrationRepository{queries: store.New(db), vault: vault}
}

func (r *postgresMigrationRepository) CreateSource(ctx context.Context, source *MigrationSource) error {
	key, err := r.encryptSecret(source.SSHKey)
	if err != nil {
		return fmt.Errorf("failed to encrypt source key: %w", err)
	}
	password, err := r.encryptSecret(source.SSHPassword)
	if err != nil {
		return fmt.Errorf("failed to encrypt source password: %w", err)
	}
	if err := r.queries.CreateMigrationSource(ctx, store.CreateMigrationSourceParams{
		ID: source.ID, OrganizationID: source.OrganizationID, Name: source.Name,
		SshHost: source.SSHHost, SshPort: int32(source.SSHPort), SshUser: source.SSHUser,
		SshAuthMethod: source.SSHAuthMethod, SshKey: key, SshPassword: password, Fingerprint: source.Fingerprint,
	}); err != nil {
		return fmt.Errorf("failed to create migration source: %w", err)
	}
	return nil
}

func mapMigrationSource(row store.MigrationSource) MigrationSource {
	return MigrationSource{
		ID: row.ID, OrganizationID: row.OrganizationID, Name: row.Name,
		SSHHost: row.SshHost, SSHPort: int(row.SshPort), SSHUser: row.SshUser,
		SSHAuthMethod: row.SshAuthMethod, SSHKey: row.SshKey, SSHPassword: row.SshPassword,
		Fingerprint: row.Fingerprint,
		CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:   row.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (r *postgresMigrationRepository) GetSource(ctx context.Context, id string) (*MigrationSource, error) {
	row, err := r.queries.GetMigrationSourceByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan migration source: %w", err)
	}
	source := mapMigrationSource(row)
	r.decryptSource(&source)
	return &source, nil
}

func (r *postgresMigrationRepository) ListSourcesByOrg(ctx context.Context, orgID string) ([]*MigrationSource, error) {
	rows, err := r.queries.ListMigrationSourcesByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to list migration sources: %w", err)
	}
	sources := make([]*MigrationSource, 0, len(rows))
	for _, row := range rows {
		source := mapMigrationSource(row)
		source.SSHKey, source.SSHPassword = "", ""
		sources = append(sources, &source)
	}
	return sources, nil
}

func (r *postgresMigrationRepository) DeleteSource(ctx context.Context, id string) error {
	affected, err := r.queries.DeleteMigrationSource(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete migration source: %w", err)
	}
	if affected == 0 {
		active, countErr := r.queries.CountActiveMigrationRunsForSource(ctx, id)
		if countErr != nil {
			return fmt.Errorf("failed to check source runs: %w", countErr)
		}
		if active > 0 {
			return fmt.Errorf("source still has %d active run(s)", active)
		}
		if _, getErr := r.queries.GetMigrationSourceByID(ctx, id); getErr == nil {
			return fmt.Errorf("migration source could not be deleted due to concurrent run state change; please retry")
		} else if !errors.Is(getErr, sql.ErrNoRows) {
			return fmt.Errorf("failed to verify migration source existence: %w", getErr)
		}
		return sql.ErrNoRows
	}
	return nil
}

func (r *postgresMigrationRepository) CreateRun(ctx context.Context, run *MigrationRun) error {
	if err := r.queries.CreateMigrationRun(ctx, store.CreateMigrationRunParams{
		ID: run.ID, OrganizationID: run.OrganizationID, UserID: run.UserID,
		SourceID: run.SourceID, SourceKind: run.SourceKind, ProjectID: run.ProjectID,
		TargetServerID: run.TargetServerID, Mode: string(run.Mode), Status: string(run.Status),
		Phase: run.Phase, Selection: run.Selection, Progress: run.Progress,
		Logs: run.Logs, Prompt: run.Prompt, TokenHash: run.TokenHash,
		Error: run.Error, CancelRequested: boolToInt32(run.CancelRequested),
	}); err != nil {
		return fmt.Errorf("failed to create migration run: %w", err)
	}
	return nil
}

func (r *postgresMigrationRepository) GetRun(ctx context.Context, id string) (*MigrationRun, error) {
	row, err := r.queries.GetMigrationRunByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan migration run: %w", err)
	}
	return mapMigrationRun(row), nil
}

func (r *postgresMigrationRepository) UpdateRun(ctx context.Context, run *MigrationRun) error {
	if err := r.queries.UpdateMigrationRun(ctx, store.UpdateMigrationRunParams{
		ID: run.ID, ProjectID: run.ProjectID, TargetServerID: run.TargetServerID,
		Mode: string(run.Mode), Status: string(run.Status), Phase: run.Phase,
		Selection: run.Selection, Progress: run.Progress, Logs: run.Logs,
		Prompt: run.Prompt, TokenHash: run.TokenHash, Error: run.Error,
		CancelRequested: boolToInt32(run.CancelRequested),
	}); err != nil {
		return fmt.Errorf("failed to update migration run: %w", err)
	}
	return nil
}

func (r *postgresMigrationRepository) UpdateRunStatus(ctx context.Context, id string, status MigrationStatus, phase, errMsg string) error {
	if err := r.queries.UpdateMigrationRunStatus(ctx, store.UpdateMigrationRunStatusParams{
		ID: id, Status: string(status), Phase: phase, Error: errMsg,
	}); err != nil {
		return fmt.Errorf("failed to update migration run status: %w", err)
	}
	return nil
}

func (r *postgresMigrationRepository) AppendRunLogs(ctx context.Context, id, logs string) error {
	if err := r.queries.AppendMigrationRunLogs(ctx, store.AppendMigrationRunLogsParams{ID: id, Column2: logs}); err != nil {
		return fmt.Errorf("failed to append migration logs: %w", err)
	}
	return nil
}

func (r *postgresMigrationRepository) SetRunPrompt(ctx context.Context, id, prompt string) error {
	if err := r.queries.SetMigrationRunPrompt(ctx, store.SetMigrationRunPromptParams{ID: id, Prompt: prompt}); err != nil {
		return fmt.Errorf("failed to set migration prompt: %w", err)
	}
	return nil
}

func (r *postgresMigrationRepository) RequestCancel(ctx context.Context, id string) error {
	affected, err := r.queries.RequestMigrationRunCancel(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to request migration cancel: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("migration cannot be cancelled in its current state")
	}
	return nil
}

func (r *postgresMigrationRepository) ListRunsByOrg(ctx context.Context, orgID string, limit int) ([]*MigrationRun, error) {
	rows, err := r.queries.ListMigrationRunsByOrg(ctx, store.ListMigrationRunsByOrgParams{OrganizationID: orgID, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("failed to list migration runs: %w", err)
	}
	return mapMigrationRuns(rows), nil
}

func (r *postgresMigrationRepository) ListRunsBySource(ctx context.Context, sourceID string, limit int) ([]*MigrationRun, error) {
	rows, err := r.queries.ListMigrationRunsBySource(ctx, store.ListMigrationRunsBySourceParams{SourceID: sourceID, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("failed to list migration runs: %w", err)
	}
	return mapMigrationRuns(rows), nil
}

func (r *postgresMigrationRepository) ActiveRunForSource(ctx context.Context, sourceID string) (*MigrationRun, error) {
	row, err := r.queries.GetActiveMigrationRunForSource(ctx, sourceID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to list migration runs: %w", err)
	}
	return mapMigrationRun(row), nil
}

func (r *postgresMigrationRepository) ListActive(ctx context.Context) ([]*MigrationRun, error) {
	rows, err := r.queries.ListActiveMigrationRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list migration runs: %w", err)
	}
	return mapMigrationRuns(rows), nil
}

func (r *postgresMigrationRepository) DeleteRun(ctx context.Context, id string) error {
	affected, err := r.queries.DeleteTerminalMigrationRun(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete migration run: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("only terminal migration runs can be deleted")
	}
	return nil
}

func mapMigrationRun(row store.MigrationRun) *MigrationRun {
	return &MigrationRun{
		ID: row.ID, OrganizationID: row.OrganizationID, UserID: row.UserID,
		SourceID: row.SourceID, SourceKind: row.SourceKind, ProjectID: row.ProjectID,
		TargetServerID: row.TargetServerID, Mode: MigrationMode(row.Mode),
		Status: MigrationStatus(row.Status), Phase: row.Phase, Selection: row.Selection,
		Progress: row.Progress, Logs: row.Logs, Prompt: row.Prompt, TokenHash: row.TokenHash,
		Error: row.Error, CancelRequested: row.CancelRequested != 0,
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func mapMigrationRuns(rows []store.MigrationRun) []*MigrationRun {
	runs := make([]*MigrationRun, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, mapMigrationRun(row))
	}
	return runs
}

func (r *postgresMigrationRepository) encryptSecret(value string) (string, error) {
	if value == "" || r.vault == nil {
		return value, nil
	}
	if _, err := r.vault.Decrypt(value); err == nil {
		return value, nil
	}
	return r.vault.Encrypt(value)
}

func (r *postgresMigrationRepository) decryptSource(source *MigrationSource) {
	if r.vault == nil {
		return
	}
	if source.SSHKey != "" {
		if plain, err := r.vault.Decrypt(source.SSHKey); err == nil {
			source.SSHKey = plain
		}
	}
	if source.SSHPassword != "" {
		if plain, err := r.vault.Decrypt(source.SSHPassword); err == nil {
			source.SSHPassword = plain
		}
	}
}

func boolToInt32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}
