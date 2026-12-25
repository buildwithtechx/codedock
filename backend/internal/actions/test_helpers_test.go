package actions

import (
	"context"
	"testing"
)

type memoryActionsRepo struct {
	workflows map[string]*ActionWorkflow
	runs      map[string]*ActionRun
	runners   map[string]*ActionRunner
	runSeq    int
}

func newMemoryActionsRepo() *memoryActionsRepo {
	return &memoryActionsRepo{
		workflows: make(map[string]*ActionWorkflow),
		runs:      make(map[string]*ActionRun),
		runners:   make(map[string]*ActionRunner),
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

func TestActionsRepoContract(t *testing.T) {
	if _, ok := any(NewRepository(nil)).(Repository); !ok {
		t.Fatal("PostgresRepository must satisfy Repository")
	}
}
