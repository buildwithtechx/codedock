package actions

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

type memoryActionsRepo struct {
	workflows map[string]*ActionWorkflow
	runs      map[string]*ActionRun
	runners   map[string]*ActionRunner
	jobs      map[string][]*ActionJobRecord
	events    map[string][]*ActionEventRecord
	sessions  map[string]*ActionRunnerSession
	commands  map[string]*ActionCommandRecord
	runSeq    int
}

func newMemoryActionsRepo() *memoryActionsRepo {
	return &memoryActionsRepo{
		workflows: make(map[string]*ActionWorkflow),
		runs:      make(map[string]*ActionRun),
		runners:   make(map[string]*ActionRunner),
		jobs:      make(map[string][]*ActionJobRecord),
		events:    make(map[string][]*ActionEventRecord),
		sessions:  make(map[string]*ActionRunnerSession),
		commands:  make(map[string]*ActionCommandRecord),
	}
}

func (m *memoryActionsRepo) ListWorkflows(context.Context) ([]*ActionWorkflow, error) {
	out := make([]*ActionWorkflow, 0, len(m.workflows))
	for _, w := range m.workflows {
		out = append(out, w)
	}
	return out, nil
}
func (m *memoryActionsRepo) GetWorkflow(_ context.Context, id string) (*ActionWorkflow, error) {
	return m.workflows[id], nil
}
func (m *memoryActionsRepo) CreateWorkflow(_ context.Context, wf *ActionWorkflow) error {
	m.workflows[wf.ID] = wf
	return nil
}
func (m *memoryActionsRepo) DeleteWorkflow(_ context.Context, id string) (bool, error) {
	_, ok := m.workflows[id]
	delete(m.workflows, id)
	return ok, nil
}
func (m *memoryActionsRepo) ListRuns(context.Context) ([]*ActionRun, error) {
	out := make([]*ActionRun, 0, len(m.runs))
	for _, r := range m.runs {
		out = append(out, r)
	}
	return out, nil
}
func (m *memoryActionsRepo) GetRun(_ context.Context, id string) (*ActionRun, error) {
	return m.runs[id], nil
}
func (m *memoryActionsRepo) NextRunNumber(context.Context) (int, error) {
	m.runSeq++
	return m.runSeq, nil
}
func (m *memoryActionsRepo) CreateRun(_ context.Context, run *ActionRun) error {
	m.runs[run.ID] = run
	return nil
}
func (m *memoryActionsRepo) CancelRun(_ context.Context, id, finishedAt, logSuffix string) (*ActionRun, error) {
	r := m.runs[id]
	if r == nil {
		return nil, nil
	}
	r.Status = "cancelled"
	r.FinishedAt = finishedAt
	r.UpdatedAt = finishedAt
	r.Logs += logSuffix
	return r, nil
}
func (m *memoryActionsRepo) DeleteRun(_ context.Context, id string) (bool, error) {
	_, ok := m.runs[id]
	delete(m.runs, id)
	return ok, nil
}
func (m *memoryActionsRepo) ListRunners(context.Context) ([]*ActionRunner, error) {
	out := make([]*ActionRunner, 0, len(m.runners))
	for _, r := range m.runners {
		out = append(out, r)
	}
	return out, nil
}
func (m *memoryActionsRepo) RunnerExistsForServer(_ context.Context, serverID string) (bool, error) {
	for _, r := range m.runners {
		if r.ServerID != nil && *r.ServerID == serverID {
			return true, nil
		}
	}
	return false, nil
}
func (m *memoryActionsRepo) CreateRunner(_ context.Context, runner *ActionRunner) error {
	m.runners[runner.ID] = runner
	return nil
}
func (m *memoryActionsRepo) DeleteRunner(_ context.Context, id string) (bool, error) {
	_, ok := m.runners[id]
	delete(m.runners, id)
	return ok, nil
}
func (m *memoryActionsRepo) ListJobsByRun(_ context.Context, runID string) ([]*ActionJobRecord, error) {
	return m.jobs[runID], nil
}
func (m *memoryActionsRepo) CreateJob(_ context.Context, job *ActionJobRecord) error {
	m.jobs[job.RunID] = append(m.jobs[job.RunID], job)
	return nil
}
func (m *memoryActionsRepo) ListEventsByRun(_ context.Context, runID string) ([]*ActionEventRecord, error) {
	return m.events[runID], nil
}
func (m *memoryActionsRepo) CreateEvent(_ context.Context, evt *ActionEventRecord) error {
	m.events[evt.RunID] = append(m.events[evt.RunID], evt)
	return nil
}
func (m *memoryActionsRepo) CreateRunnerSession(_ context.Context, s *ActionRunnerSession) error {
	m.sessions[s.ID] = s
	return nil
}
func (m *memoryActionsRepo) GetRunnerSession(_ context.Context, id string) (*ActionRunnerSession, error) {
	return m.sessions[id], nil
}
func (m *memoryActionsRepo) HeartbeatRunnerSession(_ context.Context, sessionID, runnerID, status string, capabilities json.RawMessage, now, expiresAt time.Time) (bool, error) {
	s := m.sessions[sessionID]
	if s == nil || s.RunnerID != runnerID {
		return false, nil
	}
	s.Status = status
	s.CapabilitiesJSON = jsonOrEmpty(capabilities)
	s.LastHeartbeatAt = now
	s.ExpiresAt = expiresAt
	s.UpdatedAt = now
	return true, nil
}
func (m *memoryActionsRepo) CreateCommand(_ context.Context, cmd *ActionCommandRecord) error {
	m.commands[cmd.ID] = cmd
	return nil
}
func (m *memoryActionsRepo) LeasePendingCommands(_ context.Context, runnerID, sessionID string, limit int32, now time.Time) ([]*ActionCommandRecord, error) {
	for _, cmd := range m.commands {
		if cmd.RunnerID != runnerID || cmd.Status != "leased" {
			continue
		}
		sess := m.sessions[cmd.SessionID]
		if cmd.SessionID == "" || sess == nil || sess.RunnerID != runnerID ||
			sess.Status == "expired" || sess.Status == "closed" || sess.Status == "revoked" ||
			!sess.ExpiresAt.After(now) {
			cmd.Status = "pending"
			cmd.SessionID = ""
			cmd.LeasedAt = nil
			cmd.UpdatedAt = now
		}
	}
	out := make([]*ActionCommandRecord, 0)
	for _, cmd := range m.commands {
		if cmd.RunnerID == runnerID && cmd.Status == "pending" {
			cmd.Status = "leased"
			cmd.SessionID = sessionID
			t := now
			cmd.LeasedAt = &t
			out = append(out, cmd)
			if int32(len(out)) >= limit {
				break
			}
		}
	}
	return out, nil
}
func (m *memoryActionsRepo) CompleteCommand(_ context.Context, id, runnerID, sessionID, status string, result json.RawMessage, now time.Time) (bool, error) {
	cmd := m.commands[id]
	if cmd == nil || cmd.RunnerID != runnerID || cmd.Status != "leased" || sessionID == "" || cmd.SessionID != sessionID {
		return false, nil
	}
	cmd.Status = status
	cmd.ResultJSON = jsonOrEmpty(result)
	t := now
	cmd.CompletedAt = &t
	return true, nil
}

func TestActionsRepoContract(t *testing.T) {
	if _, ok := any(NewRepository(nil)).(Repository); !ok {
		t.Fatal("PostgresRepository must satisfy Repository")
	}
}
