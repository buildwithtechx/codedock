package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"codedock/backend/internal/store"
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

	ListJobsByRun(ctx context.Context, runID string) ([]*ActionJobRecord, error)
	CreateJob(ctx context.Context, job *ActionJobRecord) error
	ListEventsByRun(ctx context.Context, runID string) ([]*ActionEventRecord, error)
	CreateEvent(ctx context.Context, evt *ActionEventRecord) error
	CreateRunnerSession(ctx context.Context, s *ActionRunnerSession) error
	GetRunnerSession(ctx context.Context, id string) (*ActionRunnerSession, error)
	HeartbeatRunnerSession(ctx context.Context, sessionID, runnerID, status string, capabilities json.RawMessage, now, expiresAt time.Time) (bool, error)
	CreateCommand(ctx context.Context, cmd *ActionCommandRecord) error
	LeasePendingCommands(ctx context.Context, runnerID, sessionID string, limit int32, now time.Time) ([]*ActionCommandRecord, error)
	CompleteCommand(ctx context.Context, id, runnerID, sessionID, status string, result json.RawMessage, now time.Time) (bool, error)
}

type PostgresRepository struct {
	db      *sql.DB
	queries *store.Queries
}

func NewRepository(db *sql.DB) *PostgresRepository {
	if db == nil {
		return nil
	}
	return &PostgresRepository{db: db, queries: store.New(db)}
}

func nullStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func nullStrPtr(s *string) sql.NullString {
	if s == nil || *s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func strPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func (r *PostgresRepository) ListWorkflows(ctx context.Context) ([]*ActionWorkflow, error) {
	rows, err := r.queries.ListActionWorkflows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*ActionWorkflow, 0, len(rows))
	for _, w := range rows {
		out = append(out, &ActionWorkflow{
			ID:          w.ID,
			ProjectID:   w.ProjectID.String,
			Name:        w.Name,
			Description: w.Description,
			Trigger:     w.Trigger,
			YAML:        w.Yaml,
			Enabled:     w.Enabled,
			CreatedAt:   w.CreatedAt,
			UpdatedAt:   w.UpdatedAt,
		})
	}
	return out, nil
}

func (r *PostgresRepository) GetWorkflow(ctx context.Context, id string) (*ActionWorkflow, error) {
	w, err := r.queries.GetActionWorkflow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ActionWorkflow{
		ID:          w.ID,
		ProjectID:   w.ProjectID.String,
		Name:        w.Name,
		Description: w.Description,
		Trigger:     w.Trigger,
		YAML:        w.Yaml,
		Enabled:     w.Enabled,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}, nil
}

func (r *PostgresRepository) CreateWorkflow(ctx context.Context, wf *ActionWorkflow) error {
	return r.queries.CreateActionWorkflow(ctx, store.CreateActionWorkflowParams{
		ID:          wf.ID,
		ProjectID:   nullStr(wf.ProjectID),
		Name:        wf.Name,
		Description: wf.Description,
		Trigger:     wf.Trigger,
		Yaml:        wf.YAML,
		Enabled:     wf.Enabled,
		CreatedAt:   wf.CreatedAt,
		UpdatedAt:   wf.UpdatedAt,
	})
}

func (r *PostgresRepository) DeleteWorkflow(ctx context.Context, id string) (bool, error) {
	n, err := r.queries.DeleteActionWorkflow(ctx, id)
	return n > 0, err
}

func mapRun(run store.ActionRun) *ActionRun {
	return &ActionRun{
		ID:          run.ID,
		WorkflowID:  run.WorkflowID,
		Name:        run.Name,
		Number:      int(run.Number),
		Status:      run.Status,
		TriggeredBy: run.TriggeredBy,
		RunnerID:    run.RunnerID.String,
		Logs:        run.Logs,
		StartedAt:   run.StartedAt,
		FinishedAt:  run.FinishedAt,
		DurationS:   int(run.DurationSeconds),
		CreatedAt:   run.CreatedAt,
		UpdatedAt:   run.UpdatedAt,
	}
}

func (r *PostgresRepository) ListRuns(ctx context.Context) ([]*ActionRun, error) {
	rows, err := r.queries.ListActionRuns(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*ActionRun, 0, len(rows))
	for _, run := range rows {
		out = append(out, mapRun(run))
	}
	return out, nil
}

func (r *PostgresRepository) GetRun(ctx context.Context, id string) (*ActionRun, error) {
	run, err := r.queries.GetActionRun(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return mapRun(run), nil
}

func (r *PostgresRepository) NextRunNumber(ctx context.Context) (int, error) {
	rows, err := r.queries.ListActionRuns(ctx)
	if err != nil {
		return 0, err
	}
	maxNum := 0
	for _, row := range rows {
		if int(row.Number) > maxNum {
			maxNum = int(row.Number)
		}
	}
	return maxNum + 1, nil
}

func isWorkflowRunNumberConflict(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName == "action_runs_workflow_id_number_key"
	}
	return err != nil && strings.Contains(err.Error(), "action_runs_workflow_id_number_key")
}

func (r *PostgresRepository) CreateRun(ctx context.Context, run *ActionRun) error {
	if run.Number > 0 {
		err := r.queries.CreateActionRun(ctx, store.CreateActionRunParams{
			ID:              run.ID,
			WorkflowID:      run.WorkflowID,
			Name:            run.Name,
			Number:          int32(run.Number),
			Status:          run.Status,
			TriggeredBy:     run.TriggeredBy,
			RunnerID:        nullStr(run.RunnerID),
			Logs:            run.Logs,
			StartedAt:       run.StartedAt,
			FinishedAt:      run.FinishedAt,
			DurationSeconds: int32(run.DurationS),
			CreatedAt:       run.CreatedAt,
			UpdatedAt:       run.UpdatedAt,
		})
		if err == nil || !isWorkflowRunNumberConflict(err) {
			return err
		}
	}
	var lastErr error
	for range 5 {
		num, err := r.queries.CreateActionRunAutoNumber(ctx, store.CreateActionRunAutoNumberParams{
			ID:              run.ID,
			WorkflowID:      run.WorkflowID,
			Name:            run.Name,
			Status:          run.Status,
			TriggeredBy:     run.TriggeredBy,
			RunnerID:        nullStr(run.RunnerID),
			Logs:            run.Logs,
			StartedAt:       run.StartedAt,
			FinishedAt:      run.FinishedAt,
			DurationSeconds: int32(run.DurationS),
			CreatedAt:       run.CreatedAt,
			UpdatedAt:       run.UpdatedAt,
		})
		if err == nil {
			run.Number = int(num)
			return nil
		}
		if !isWorkflowRunNumberConflict(err) {
			return err
		}
		lastErr = err
	}
	return lastErr
}

func (r *PostgresRepository) CancelRun(ctx context.Context, id, finishedAt, logSuffix string) (*ActionRun, error) {
	if _, err := r.queries.UpdateActionRunStatus(ctx, store.UpdateActionRunStatusParams{
		ID:         id,
		Status:     "cancelled",
		FinishedAt: finishedAt,
		UpdatedAt:  finishedAt,
	}); err != nil {
		return nil, err
	}
	if logSuffix != "" {
		_, _ = r.db.ExecContext(ctx, `UPDATE action_runs SET logs = logs || $2 WHERE id = $1`, id, logSuffix)
	}
	return r.GetRun(ctx, id)
}

func (r *PostgresRepository) DeleteRun(ctx context.Context, id string) (bool, error) {
	n, err := r.queries.DeleteActionRun(ctx, id)
	return n > 0, err
}

func (r *PostgresRepository) ListRunners(ctx context.Context) ([]*ActionRunner, error) {
	rows, err := r.queries.ListActionRunners(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*ActionRunner, 0, len(rows))
	for _, row := range rows {
		item := &ActionRunner{
			ID:            row.ID,
			Name:          row.Name,
			ServerID:      strPtr(row.ServerID),
			CloudPoolID:   strPtr(row.CloudPoolID),
			Kind:          row.Kind,
			Mode:          row.Mode,
			Image:         row.Image,
			Status:        row.Status,
			Enabled:       row.Enabled,
			Error:         strPtr(row.Error),
			LastHeartbeat: row.LastHeartbeat,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		}
		_ = json.Unmarshal([]byte(row.LabelsJson), &item.Labels)
		_ = json.Unmarshal([]byte(row.ConfigJson), &item.Config)
		out = append(out, item)
	}
	return out, nil
}

func (r *PostgresRepository) RunnerExistsForServer(ctx context.Context, serverID string) (bool, error) {
	rows, err := r.queries.ListActionRunners(ctx)
	if err != nil {
		return false, err
	}
	for _, row := range rows {
		if row.ServerID.Valid && row.ServerID.String == serverID {
			return true, nil
		}
	}
	return false, nil
}

func (r *PostgresRepository) CreateRunner(ctx context.Context, runner *ActionRunner) error {
	labelsJSON, _ := json.Marshal(runner.Labels)
	configJSON, _ := json.Marshal(runner.Config)
	if runner.CreatedAt == "" {
		runner.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		runner.UpdatedAt = runner.CreatedAt
	}
	return r.queries.CreateActionRunner(ctx, store.CreateActionRunnerParams{
		ID:            runner.ID,
		Name:          runner.Name,
		ServerID:      nullStrPtr(runner.ServerID),
		CloudPoolID:   nullStrPtr(runner.CloudPoolID),
		Kind:          runner.Kind,
		Mode:          runner.Mode,
		Image:         runner.Image,
		Status:        runner.Status,
		LabelsJson:    string(labelsJSON),
		ConfigJson:    string(configJSON),
		Enabled:       runner.Enabled,
		Error:         nullStrPtr(runner.Error),
		LastHeartbeat: runner.LastHeartbeat,
		CreatedAt:     runner.CreatedAt,
		UpdatedAt:     runner.UpdatedAt,
	})
}

func (r *PostgresRepository) DeleteRunner(ctx context.Context, id string) (bool, error) {
	n, err := r.queries.DeleteActionRunner(ctx, id)
	return n > 0, err
}
