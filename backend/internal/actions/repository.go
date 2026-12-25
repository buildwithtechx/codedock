package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

type Repository interface {
	ListWorkflows(ctx context.Context) ([]*ActionWorkflow, error)
	GetWorkflow(ctx context.Context, id string) (*ActionWorkflow, error)
	CreateWorkflow(ctx context.Context, wf *ActionWorkflow) error
	DeleteWorkflow(ctx context.Context, id string) (bool, error)

	ListRuns(ctx context.Context) ([]*ActionRun, error)
	GetRun(ctx context.Context, id string) (*ActionRun, error)
	CreateRun(ctx context.Context, run *ActionRun) error
	CancelRun(ctx context.Context, id, finishedAt, logSuffix string) (*ActionRun, error)
	DeleteRun(ctx context.Context, id string) (bool, error)
	NextRunNumber(ctx context.Context) (int, error)

	ListRunners(ctx context.Context) ([]*ActionRunner, error)
	RunnerExistsForServer(ctx context.Context, serverID string) (bool, error)
	CreateRunner(ctx context.Context, runner *ActionRunner) error
	DeleteRunner(ctx context.Context, id string) (bool, error)
}

type PostgresRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sql.DB) *PostgresRepository {
	if db == nil {
		return nil
	}
	return &PostgresRepository{db: sqlx.NewDb(db, "pgx")}
}

func (r *PostgresRepository) ListWorkflows(ctx context.Context) ([]*ActionWorkflow, error) {
	list := make([]*ActionWorkflow, 0)
	err := r.db.SelectContext(ctx, &list, `
		SELECT id, COALESCE(project_id, '') AS project_id, name, COALESCE(description, '') AS description,
		       trigger, COALESCE(yaml, '') AS yaml, enabled, created_at, updated_at
		FROM action_workflows ORDER BY created_at DESC`)
	return list, err
}

func (r *PostgresRepository) GetWorkflow(ctx context.Context, id string) (*ActionWorkflow, error) {
	var wf ActionWorkflow
	err := r.db.GetContext(ctx, &wf, `
		SELECT id, COALESCE(project_id, '') AS project_id, name, COALESCE(description, '') AS description,
		       trigger, COALESCE(yaml, '') AS yaml, enabled, created_at, updated_at
		FROM action_workflows WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &wf, err
}

func (r *PostgresRepository) CreateWorkflow(ctx context.Context, wf *ActionWorkflow) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO action_workflows (id, project_id, name, description, trigger, yaml, enabled, created_at, updated_at)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7, $8, $9)`,
		wf.ID, wf.ProjectID, wf.Name, wf.Description, wf.Trigger, wf.YAML, wf.Enabled, wf.CreatedAt, wf.UpdatedAt)
	return err
}

func (r *PostgresRepository) DeleteWorkflow(ctx context.Context, id string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM action_workflows WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *PostgresRepository) ListRuns(ctx context.Context) ([]*ActionRun, error) {
	list := make([]*ActionRun, 0)
	err := r.db.SelectContext(ctx, &list, `
		SELECT id, workflow_id, name, number, status, triggered_by, COALESCE(runner_id, '') AS runner_id,
		       COALESCE(logs, '') AS logs, COALESCE(started_at, '') AS started_at,
		       COALESCE(finished_at, '') AS finished_at, duration_seconds, created_at, updated_at
		FROM action_runs ORDER BY number DESC`)
	return list, err
}

func (r *PostgresRepository) GetRun(ctx context.Context, id string) (*ActionRun, error) {
	var run ActionRun
	err := r.db.GetContext(ctx, &run, `
		SELECT id, workflow_id, name, number, status, triggered_by, COALESCE(runner_id, '') AS runner_id,
		       COALESCE(logs, '') AS logs, COALESCE(started_at, '') AS started_at,
		       COALESCE(finished_at, '') AS finished_at, duration_seconds, created_at, updated_at
		FROM action_runs WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &run, err
}

func (r *PostgresRepository) NextRunNumber(ctx context.Context) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COALESCE(MAX(number), 0) + 1 FROM action_runs`)
	return n, err
}

func (r *PostgresRepository) CreateRun(ctx context.Context, run *ActionRun) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO action_runs (id, workflow_id, name, number, status, triggered_by, runner_id, logs, started_at, finished_at, duration_seconds, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10, $11, $12, $13)`,
		run.ID, run.WorkflowID, run.Name, run.Number, run.Status, run.TriggeredBy, run.RunnerID,
		run.Logs, run.StartedAt, run.FinishedAt, run.DurationS, run.CreatedAt, run.UpdatedAt)
	return err
}

func (r *PostgresRepository) CancelRun(ctx context.Context, id, finishedAt, logSuffix string) (*ActionRun, error) {
	_, err := r.db.ExecContext(ctx, `
		UPDATE action_runs SET status = 'cancelled', finished_at = $2, updated_at = $2, logs = logs || $3
		WHERE id = $1`, id, finishedAt, logSuffix)
	if err != nil {
		return nil, err
	}
	return r.GetRun(ctx, id)
}

func (r *PostgresRepository) DeleteRun(ctx context.Context, id string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM action_runs WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *PostgresRepository) ListRunners(ctx context.Context) ([]*ActionRunner, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, server_id, cloud_pool_id, kind, mode, COALESCE(image, ''), status,
		       labels_json, config_json, enabled, error, COALESCE(last_heartbeat, ''), created_at, updated_at
		FROM action_runners ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*ActionRunner, 0)
	for rows.Next() {
		var item ActionRunner
		var labelsRaw, configRaw string
		if err := rows.Scan(&item.ID, &item.Name, &item.ServerID, &item.CloudPoolID, &item.Kind, &item.Mode,
			&item.Image, &item.Status, &labelsRaw, &configRaw, &item.Enabled, &item.Error,
			&item.LastHeartbeat, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(labelsRaw), &item.Labels)
		_ = json.Unmarshal([]byte(configRaw), &item.Config)
		list = append(list, &item)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) RunnerExistsForServer(ctx context.Context, serverID string) (bool, error) {
	var count int
	err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM action_runners WHERE server_id = $1`, serverID)
	return count > 0, err
}

func (r *PostgresRepository) CreateRunner(ctx context.Context, runner *ActionRunner) error {
	labelsJSON, _ := json.Marshal(runner.Labels)
	configJSON, _ := json.Marshal(runner.Config)
	if runner.CreatedAt == "" {
		runner.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		runner.UpdatedAt = runner.CreatedAt
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO action_runners (id, name, server_id, cloud_pool_id, kind, mode, image, status, labels_json, config_json, enabled, error, last_heartbeat, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		runner.ID, runner.Name, runner.ServerID, runner.CloudPoolID, runner.Kind, runner.Mode, runner.Image,
		runner.Status, string(labelsJSON), string(configJSON), runner.Enabled, runner.Error,
		runner.LastHeartbeat, runner.CreatedAt, runner.UpdatedAt)
	return err
}

func (r *PostgresRepository) DeleteRunner(ctx context.Context, id string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM action_runners WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
