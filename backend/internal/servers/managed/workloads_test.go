package managed

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"codedock/backend/internal/ssh"
)

type fakeWorkloadRepo struct {
	items map[string]*WorkloadRecord
}

func newFakeWorkloadRepo() *fakeWorkloadRepo {
	return &fakeWorkloadRepo{items: make(map[string]*WorkloadRecord)}
}
func (f *fakeWorkloadRepo) ListByServer(_ context.Context, serverID string) ([]*WorkloadRecord, error) {
	out := make([]*WorkloadRecord, 0)
	for _, r := range f.items {
		if r.ServerID == serverID {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeWorkloadRepo) Get(_ context.Context, serverID, id string) (*WorkloadRecord, error) {
	r := f.items[id]
	if r == nil || r.ServerID != serverID {
		return nil, nil
	}
	return r, nil
}
func (f *fakeWorkloadRepo) GetByIdempotencyKey(_ context.Context, serverID, key string) (*WorkloadRecord, error) {
	for _, r := range f.items {
		if r.ServerID == serverID && r.IdempotencyKey == key {
			return r, nil
		}
	}
	return nil, nil
}
func (f *fakeWorkloadRepo) Create(_ context.Context, rec *WorkloadRecord) error {
	f.items[rec.ID] = rec
	return nil
}
func (f *fakeWorkloadRepo) UpdateStatus(_ context.Context, serverID, id, status, lastError string, updatedAt time.Time) (bool, error) {
	r := f.items[id]
	if r == nil || r.ServerID != serverID {
		return false, nil
	}
	r.Status = status
	r.LastError = lastError
	r.UpdatedAt = updatedAt
	return true, nil
}
func (f *fakeWorkloadRepo) Delete(_ context.Context, serverID, id string) (bool, error) {
	r := f.items[id]
	if r == nil || r.ServerID != serverID {
		return false, nil
	}
	delete(f.items, id)
	return true, nil
}

type fakeServerLookup struct{ srv *ssh.Server }

func (f fakeServerLookup) GetServerForSSH(context.Context, string, string) (*ssh.Server, error) {
	return f.srv, nil
}

type fakeExecutor struct {
	installed int
	lastUnit  string
	lastEnv   string
	actions   []string
}

func (f *fakeExecutor) Install(_ context.Context, _ *ssh.Server, _, unit, env string) error {
	f.installed++
	f.lastUnit = unit
	f.lastEnv = env
	return nil
}
func (f *fakeExecutor) Control(_ context.Context, _ *ssh.Server, _, action string) error {
	f.actions = append(f.actions, action)
	return nil
}
func (f *fakeExecutor) Status(context.Context, *ssh.Server, string) (string, error) {
	return "running", nil
}
func (f *fakeExecutor) Logs(context.Context, *ssh.Server, string, int) (string, bool, error) {
	return "started ok", false, nil
}

func TestWorkloadsLifecycleAndIdempotency(t *testing.T) {
	repo := newFakeWorkloadRepo()
	exec := &fakeExecutor{}
	svc := NewWorkloadsService(repo, fakeServerLookup{srv: &ssh.Server{ID: "srv-1", OrganizationID: "org-1"}}, exec, nil)

	in := CreateWorkloadInput{
		Name:             "worker",
		Command:          "echo hello",
		WorkingDirectory: "/srv/worker",
		Environment:      []string{"FOO=bar"},
		RestartPolicy:    "always",
		IdempotencyKey:   "idem-1",
		Confirm:          true,
	}
	w1, err := svc.Create(context.Background(), "srv-1", "u-1", in)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if w1.State != "stopped" || !w1.Manageable {
		t.Fatalf("unexpected created workload: %+v", w1)
	}
	if !strings.Contains(exec.lastUnit, "Restart=always") || !strings.Contains(exec.lastEnv, `FOO="bar"`) {
		t.Fatalf("unexpected unit/env: %s / %s", exec.lastUnit, exec.lastEnv)
	}

	// Idempotent retry must not reinstall.
	w2, err := svc.Create(context.Background(), "srv-1", "u-1", in)
	if err != nil || w2.ID != w1.ID || exec.installed != 1 {
		t.Fatalf("expected idempotent result, got w2=%+v installed=%d err=%v", w2, exec.installed, err)
	}

	// Control lifecycle
	started, err := svc.Control(context.Background(), "srv-1", "u-1", w1.ID, "start", true)
	if err != nil || started.State != "running" {
		t.Fatalf("start failed: %+v err=%v", started, err)
	}
	if _, err := svc.Control(context.Background(), "srv-1", "u-1", w1.ID, "delete", true); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	// Refuse controlling non-manual workloads
	repo.items["sys-1"] = &WorkloadRecord{ID: "sys-1", ServerID: "srv-1", Kind: "system", UnitName: "codedock-sys.service"}
	if _, err := svc.Control(context.Background(), "srv-1", "u-1", "sys-1", "stop", true); !errors.Is(err, ErrWorkloadNotAllowed) {
		t.Fatalf("expected ErrWorkloadNotAllowed, got %v", err)
	}
}

func TestRenderSystemdUnitValidation(t *testing.T) {
	if _, err := renderSystemdUnit("bad\nname", "codedock-workload-1.service", "echo hi", "/root", "on-failure", ""); err == nil {
		t.Fatal("expected error for newline in name")
	}
	if _, err := renderSystemdUnit("ok", "codedock-workload-1.service", "echo hi", "relative/dir", "on-failure", ""); err == nil {
		t.Fatal("expected error for relative workingDirectory")
	}
	if _, err := renderEnvFile([]string{"BAD-KEY=1"}); err == nil {
		t.Fatal("expected error for invalid env key")
	}
}

type conflictWorkloadRepo struct {
	*fakeWorkloadRepo
	winner    *WorkloadRecord
	createErr error
	lookups   int
}

func (c *conflictWorkloadRepo) GetByIdempotencyKey(_ context.Context, serverID, key string) (*WorkloadRecord, error) {
	c.lookups++
	if c.lookups == 1 {
		return nil, nil
	}
	if c.winner != nil && c.winner.ServerID == serverID && c.winner.IdempotencyKey == key {
		return c.winner, nil
	}
	return nil, nil
}

func (c *conflictWorkloadRepo) Create(context.Context, *WorkloadRecord) error {
	return c.createErr
}

func TestWorkloadsConcurrentIdempotencyConflictCleansUpUnit(t *testing.T) {
	winner := &WorkloadRecord{
		ID:             "wl-winner",
		ServerID:       "srv-1",
		Name:           "worker",
		UnitName:       "codedock-workload-wl-winner.service",
		Kind:           "manual",
		RestartPolicy:  "always",
		Status:         "stopped",
		IdempotencyKey: "idem-race",
	}
	repo := &conflictWorkloadRepo{
		fakeWorkloadRepo: newFakeWorkloadRepo(),
		winner:           winner,
		createErr:        errors.New(`duplicate key value violates unique constraint "uq_managed_workloads_idempotency"`),
	}
	exec := &fakeExecutor{}
	svc := NewWorkloadsService(repo, fakeServerLookup{srv: &ssh.Server{ID: "srv-1", OrganizationID: "org-1"}}, exec, nil)

	got, err := svc.Create(context.Background(), "srv-1", "u-1", CreateWorkloadInput{
		Name:           "worker",
		Command:        "echo hello",
		RestartPolicy:  "always",
		IdempotencyKey: "idem-race",
		Confirm:        true,
	})
	if err != nil {
		t.Fatalf("expected winning record on conflict, got err: %v", err)
	}
	if got.ID != winner.ID {
		t.Fatalf("expected winner %s, got %s", winner.ID, got.ID)
	}
	if len(exec.actions) != 1 || exec.actions[0] != "delete" {
		t.Fatalf("expected losing unit to be deleted, got actions: %v", exec.actions)
	}
}

func TestWorkloadsListTruncatedFlagBoundary(t *testing.T) {
	repo := newFakeWorkloadRepo()
	exec := &fakeExecutor{}
	svc := NewWorkloadsService(repo, fakeServerLookup{srv: &ssh.Server{ID: "srv-1", OrganizationID: "org-1"}}, exec, nil)

	for i := 0; i < 100; i++ {
		id := "wl-" + strings.Repeat("a", 0) + string(rune('a'+(i%26))) + "-" + string(rune('0'+(i/26)))
		repo.items[id] = &WorkloadRecord{ID: id, ServerID: "srv-1", Kind: "manual", Status: "stopped"}
	}
	list, truncated, err := svc.List(context.Background(), "srv-1", "u-1")
	if err != nil {
		t.Fatalf("list 100: %v", err)
	}
	if truncated || len(list) != 100 {
		t.Fatalf("expected 100 workloads with truncated=false, got len=%d truncated=%v", len(list), truncated)
	}

	repo.items["wl-extra"] = &WorkloadRecord{ID: "wl-extra", ServerID: "srv-1", Kind: "manual", Status: "stopped"}
	list, truncated, err = svc.List(context.Background(), "srv-1", "u-1")
	if err != nil {
		t.Fatalf("list 101: %v", err)
	}
	if !truncated || len(list) != 100 {
		t.Fatalf("expected 100 workloads with truncated=true, got len=%d truncated=%v", len(list), truncated)
	}
}
