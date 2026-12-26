package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"codedock/backend/internal/store"
)

type ActionJobRecord struct {
	ID              string          `json:"id"`
	RunID           string          `json:"runId"`
	RunnerID        string          `json:"runnerId,omitempty"`
	Name            string          `json:"name"`
	Status          string          `json:"status"`
	SpecJSON        json.RawMessage `json:"spec,omitempty"`
	ResultJSON      json.RawMessage `json:"result,omitempty"`
	Logs            string          `json:"logs,omitempty"`
	StartedAt       *time.Time      `json:"startedAt,omitempty"`
	FinishedAt      *time.Time      `json:"finishedAt,omitempty"`
	DurationSeconds int             `json:"durationSeconds"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

type ActionRunnerSession struct {
	ID               string          `json:"id"`
	RunnerID         string          `json:"runnerId"`
	TokenHash        string          `json:"-"`
	Status           string          `json:"status"`
	CapabilitiesJSON json.RawMessage `json:"capabilities,omitempty"`
	LastHeartbeatAt  time.Time       `json:"lastHeartbeatAt"`
	ExpiresAt        time.Time       `json:"expiresAt"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}

type ActionEventRecord struct {
	ID          string          `json:"id"`
	RunID       string          `json:"runId"`
	JobID       string          `json:"jobId,omitempty"`
	RunnerID    string          `json:"runnerId,omitempty"`
	Kind        string          `json:"kind"`
	Message     string          `json:"message"`
	PayloadJSON json.RawMessage `json:"payload,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
}

type ActionCommandRecord struct {
	ID          string          `json:"id"`
	RunnerID    string          `json:"runnerId"`
	SessionID   string          `json:"sessionId,omitempty"`
	RunID       string          `json:"runId,omitempty"`
	JobID       string          `json:"jobId,omitempty"`
	Kind        string          `json:"kind"`
	PayloadJSON json.RawMessage `json:"payload,omitempty"`
	Status      string          `json:"status"`
	ResultJSON  json.RawMessage `json:"result,omitempty"`
	LeasedAt    *time.Time      `json:"leasedAt,omitempty"`
	CompletedAt *time.Time      `json:"completedAt,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

func jsonOrEmpty(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func timePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}

func (r *PostgresRepository) ListJobsByRun(ctx context.Context, runID string) ([]*ActionJobRecord, error) {
	rows, err := r.queries.ListActionJobsByRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	out := make([]*ActionJobRecord, 0, len(rows))
	for _, j := range rows {
		out = append(out, &ActionJobRecord{
			ID:              j.ID,
			RunID:           j.RunID,
			RunnerID:        j.RunnerID.String,
			Name:            j.Name,
			Status:          j.Status,
			SpecJSON:        j.SpecJson,
			ResultJSON:      j.ResultJson,
			Logs:            j.Logs,
			StartedAt:       timePtr(j.StartedAt),
			FinishedAt:      timePtr(j.FinishedAt),
			DurationSeconds: int(j.DurationSeconds),
			CreatedAt:       j.CreatedAt,
			UpdatedAt:       j.UpdatedAt,
		})
	}
	return out, nil
}

func (r *PostgresRepository) CreateJob(ctx context.Context, job *ActionJobRecord) error {
	return r.queries.CreateActionJob(ctx, store.CreateActionJobParams{
		ID:              job.ID,
		RunID:           job.RunID,
		RunnerID:        nullStr(job.RunnerID),
		Name:            job.Name,
		Status:          job.Status,
		SpecJson:        jsonOrEmpty(job.SpecJSON),
		ResultJson:      jsonOrEmpty(job.ResultJSON),
		Logs:            job.Logs,
		StartedAt:       nullTime(job.StartedAt),
		FinishedAt:      nullTime(job.FinishedAt),
		DurationSeconds: int32(job.DurationSeconds),
		CreatedAt:       job.CreatedAt,
		UpdatedAt:       job.UpdatedAt,
	})
}

func (r *PostgresRepository) ListEventsByRun(ctx context.Context, runID string) ([]*ActionEventRecord, error) {
	rows, err := r.queries.ListActionEventsByRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	out := make([]*ActionEventRecord, 0, len(rows))
	for _, e := range rows {
		out = append(out, &ActionEventRecord{
			ID:          e.ID,
			RunID:       e.RunID,
			JobID:       e.JobID.String,
			RunnerID:    e.RunnerID.String,
			Kind:        e.Kind,
			Message:     e.Message,
			PayloadJSON: e.PayloadJson,
			CreatedAt:   e.CreatedAt,
		})
	}
	return out, nil
}

func (r *PostgresRepository) CreateEvent(ctx context.Context, evt *ActionEventRecord) error {
	return r.queries.CreateActionEvent(ctx, store.CreateActionEventParams{
		ID:          evt.ID,
		RunID:       evt.RunID,
		JobID:       nullStr(evt.JobID),
		RunnerID:    nullStr(evt.RunnerID),
		Kind:        evt.Kind,
		Message:     evt.Message,
		PayloadJson: jsonOrEmpty(evt.PayloadJSON),
		CreatedAt:   evt.CreatedAt,
	})
}

func (r *PostgresRepository) CreateRunnerSession(ctx context.Context, s *ActionRunnerSession) error {
	return r.queries.CreateActionRunnerSession(ctx, store.CreateActionRunnerSessionParams{
		ID:               s.ID,
		RunnerID:         s.RunnerID,
		TokenHash:        s.TokenHash,
		Status:           s.Status,
		CapabilitiesJson: jsonOrEmpty(s.CapabilitiesJSON),
		LastHeartbeatAt:  s.LastHeartbeatAt,
		ExpiresAt:        s.ExpiresAt,
		CreatedAt:        s.CreatedAt,
		UpdatedAt:        s.UpdatedAt,
	})
}

func (r *PostgresRepository) GetRunnerSession(ctx context.Context, id string) (*ActionRunnerSession, error) {
	s, err := r.queries.GetActionRunnerSession(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ActionRunnerSession{
		ID:               s.ID,
		RunnerID:         s.RunnerID,
		TokenHash:        s.TokenHash,
		Status:           s.Status,
		CapabilitiesJSON: s.CapabilitiesJson,
		LastHeartbeatAt:  s.LastHeartbeatAt,
		ExpiresAt:        s.ExpiresAt,
		CreatedAt:        s.CreatedAt,
		UpdatedAt:        s.UpdatedAt,
	}, nil
}

func (r *PostgresRepository) HeartbeatRunnerSession(ctx context.Context, sessionID, runnerID, status string, capabilities json.RawMessage, now, expiresAt time.Time) (bool, error) {
	n, err := r.queries.HeartbeatActionRunnerSession(ctx, store.HeartbeatActionRunnerSessionParams{
		ID:               sessionID,
		Status:           status,
		CapabilitiesJson: jsonOrEmpty(capabilities),
		LastHeartbeatAt:  now,
		ExpiresAt:        expiresAt,
		UpdatedAt:        now,
		RunnerID:         runnerID,
	})
	if err != nil || n == 0 {
		return false, err
	}
	_ = r.queries.TouchActionRunnerHeartbeat(ctx, store.TouchActionRunnerHeartbeatParams{
		ID:            runnerID,
		Status:        "online",
		LastHeartbeat: now.UTC().Format(time.RFC3339),
		UpdatedAt:     now.UTC().Format(time.RFC3339),
	})
	return true, nil
}

func (r *PostgresRepository) CreateCommand(ctx context.Context, cmd *ActionCommandRecord) error {
	return r.queries.CreateActionCommand(ctx, store.CreateActionCommandParams{
		ID:          cmd.ID,
		RunnerID:    cmd.RunnerID,
		SessionID:   nullStr(cmd.SessionID),
		RunID:       nullStr(cmd.RunID),
		JobID:       nullStr(cmd.JobID),
		Kind:        cmd.Kind,
		PayloadJson: jsonOrEmpty(cmd.PayloadJSON),
		Status:      cmd.Status,
		ResultJson:  jsonOrEmpty(cmd.ResultJSON),
		CreatedAt:   cmd.CreatedAt,
		UpdatedAt:   cmd.UpdatedAt,
	})
}

func (r *PostgresRepository) LeasePendingCommands(ctx context.Context, runnerID, sessionID string, limit int32, now time.Time) ([]*ActionCommandRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	q := r.queries.WithTx(tx)
	if _, err := q.RequeueExpiredActionCommands(ctx, store.RequeueExpiredActionCommandsParams{
		RunnerID:  runnerID,
		UpdatedAt: now,
	}); err != nil {
		return nil, err
	}
	rows, err := q.LeasePendingActionCommands(ctx, store.LeasePendingActionCommandsParams{
		RunnerID:  runnerID,
		Limit:     limit,
		SessionID: nullStr(sessionID),
		LeasedAt:  sql.NullTime{Time: now, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	out := make([]*ActionCommandRecord, 0, len(rows))
	for _, c := range rows {
		out = append(out, &ActionCommandRecord{
			ID:          c.ID,
			RunnerID:    c.RunnerID,
			SessionID:   c.SessionID.String,
			RunID:       c.RunID.String,
			JobID:       c.JobID.String,
			Kind:        c.Kind,
			PayloadJSON: c.PayloadJson,
			Status:      c.Status,
			ResultJSON:  c.ResultJson,
			LeasedAt:    timePtr(c.LeasedAt),
			CompletedAt: timePtr(c.CompletedAt),
			CreatedAt:   c.CreatedAt,
			UpdatedAt:   c.UpdatedAt,
		})
	}
	return out, nil
}

func (r *PostgresRepository) CompleteCommand(ctx context.Context, id, runnerID, sessionID, status string, result json.RawMessage, now time.Time) (bool, error) {
	if sessionID == "" {
		return false, nil
	}
	n, err := r.queries.CompleteActionCommand(ctx, store.CompleteActionCommandParams{
		ID:          id,
		Status:      status,
		ResultJson:  jsonOrEmpty(result),
		CompletedAt: sql.NullTime{Time: now, Valid: true},
		RunnerID:    runnerID,
		SessionID:   nullStr(sessionID),
	})
	return n > 0, err
}
