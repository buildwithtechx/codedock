package managed

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"codedock/backend/internal/ssh"
)

const maxManagedWorkloads = 100

var (
	ErrWorkloadNotFound   = errors.New("workload not found")
	ErrWorkloadNotAllowed = errors.New("only manual workloads can be controlled here")
	ErrWorkloadLimit      = errors.New("maximum of 100 managed workloads reached for this server")
)

// ServerLookup fetches target server SSH connection info.
type ServerLookup interface {
	GetServerForSSH(ctx context.Context, serverID, userID string) (*ssh.Server, error)
}

// SecretCipher encrypts command and env payloads before storing in Postgres.
type SecretCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(encrypted string) (string, error)
}

// CreateWorkloadInput describes a new manual systemd workload.
type CreateWorkloadInput struct {
	Name             string   `json:"name"`
	Command          string   `json:"command"`
	WorkingDirectory string   `json:"workingDirectory"`
	Environment      []string `json:"environment"`
	RestartPolicy    string   `json:"restartPolicy"`
	IdempotencyKey   string   `json:"idempotencyKey"`
	Confirm          bool     `json:"confirm"`
}

// WorkloadsService orchestrates Postgres metadata + remote systemd execution over SSH.
type WorkloadsService struct {
	repo     WorkloadRepository
	servers  ServerLookup
	executor RemoteWorkloadExecutor
	cipher   SecretCipher
	now      func() time.Time
}

func NewWorkloadsService(repo WorkloadRepository, servers ServerLookup, executor RemoteWorkloadExecutor, cipher SecretCipher) *WorkloadsService {
	return &WorkloadsService{
		repo:     repo,
		servers:  servers,
		executor: executor,
		cipher:   cipher,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *WorkloadsService) List(ctx context.Context, serverID, userID string) ([]ManagedWorkload, bool, error) {
	srv, err := s.servers.GetServerForSSH(ctx, serverID, userID)
	if err != nil {
		return nil, false, err
	}
	if srv == nil {
		return nil, false, ErrServerNotFound
	}
	rows, err := s.repo.ListByServer(ctx, serverID)
	if err != nil {
		return nil, false, err
	}
	truncated := len(rows) > maxManagedWorkloads
	if truncated {
		rows = rows[:maxManagedWorkloads]
	}
	out := make([]ManagedWorkload, 0, len(rows))
	for _, r := range rows {
		state := r.Status
		if s.executor != nil && r.UnitName != "" {
			if live, err := s.executor.Status(ctx, srv, r.UnitName); err == nil && live != "" {
				state = live
			}
		}
		out = append(out, toManagedWorkloadDTO(r, state))
	}
	return out, truncated, nil
}

func (s *WorkloadsService) Create(ctx context.Context, serverID, userID string, in CreateWorkloadInput) (*ManagedWorkload, error) {
	if !in.Confirm {
		return nil, fmt.Errorf("confirm=true is required to create a workload")
	}
	srv, err := s.servers.GetServerForSSH(ctx, serverID, userID)
	if err != nil {
		return nil, err
	}
	if srv == nil {
		return nil, ErrServerNotFound
	}
	idemKey := strings.TrimSpace(in.IdempotencyKey)
	if idemKey != "" {
		existing, err := s.repo.GetByIdempotencyKey(ctx, serverID, idemKey)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			dto := toManagedWorkloadDTO(existing, existing.Status)
			return &dto, nil
		}
	}
	current, err := s.repo.ListByServer(ctx, serverID)
	if err != nil {
		return nil, err
	}
	if len(current) >= maxManagedWorkloads {
		return nil, ErrWorkloadLimit
	}
	id := newWorkloadID()
	unitName, err := workloadUnitName(id)
	if err != nil {
		return nil, err
	}
	envContent, err := renderEnvFile(in.Environment)
	if err != nil {
		return nil, err
	}
	policy := normalizeRestartPolicy(in.RestartPolicy)
	workDir := strings.TrimSpace(in.WorkingDirectory)
	if workDir == "" {
		workDir = "/root"
	}
	envFile := ""
	if envContent != "" {
		envFile = envFilePath(unitName)
	}
	unitContent, err := renderSystemdUnit(in.Name, unitName, in.Command, workDir, policy, envFile)
	if err != nil {
		return nil, err
	}
	if s.executor == nil {
		return nil, fmt.Errorf("remote workload executor is not configured")
	}
	if err := s.executor.Install(ctx, srv, unitName, unitContent, envContent); err != nil {
		return nil, err
	}
	encCmd, encEnv := in.Command, envContent
	if s.cipher != nil {
		if encCmd, err = s.cipher.Encrypt(in.Command); err != nil {
			return nil, fmt.Errorf("encrypt workload command: %w", err)
		}
		if envContent != "" {
			if encEnv, err = s.cipher.Encrypt(envContent); err != nil {
				return nil, fmt.Errorf("encrypt workload env: %w", err)
			}
		}
	}
	now := s.now()
	rec := &WorkloadRecord{
		ID:               id,
		ServerID:         serverID,
		OrganizationID:   srv.OrganizationID,
		Name:             strings.TrimSpace(in.Name),
		UnitName:         unitName,
		Kind:             "manual",
		EncryptedCommand: encCmd,
		WorkingDir:       workDir,
		EncryptedEnv:     encEnv,
		RestartPolicy:    policy,
		Status:           "stopped",
		IdempotencyKey:   idemKey,
		CreatedBy:        userID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.repo.Create(ctx, rec); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = s.executor.Control(cleanupCtx, srv, unitName, "delete")
		if idemKey != "" && isIdempotencyConflict(err) {
			if existing, fetchErr := s.repo.GetByIdempotencyKey(ctx, serverID, idemKey); fetchErr == nil && existing != nil {
				dto := toManagedWorkloadDTO(existing, existing.Status)
				return &dto, nil
			}
		}
		return nil, err
	}
	dto := toManagedWorkloadDTO(rec, rec.Status)
	return &dto, nil
}

func isIdempotencyConflict(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName == "uq_managed_workloads_idempotency"
	}
	return strings.Contains(err.Error(), "uq_managed_workloads_idempotency")
}

func (s *WorkloadsService) Control(ctx context.Context, serverID, userID, workloadID, action string, confirm bool) (*ManagedWorkload, error) {
	if !confirm {
		return nil, fmt.Errorf("confirm=true is required to control a workload")
	}
	action = strings.ToLower(strings.TrimSpace(action))
	if !allowedActions[action] {
		return nil, fmt.Errorf("invalid action %q", action)
	}
	srv, err := s.servers.GetServerForSSH(ctx, serverID, userID)
	if err != nil {
		return nil, err
	}
	if srv == nil {
		return nil, ErrServerNotFound
	}
	rec, err := s.repo.Get(ctx, serverID, workloadID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, ErrWorkloadNotFound
	}
	if rec.Kind != "manual" {
		return nil, ErrWorkloadNotAllowed
	}
	if err := s.executor.Control(ctx, srv, rec.UnitName, action); err != nil {
		_, _ = s.repo.UpdateStatus(ctx, serverID, workloadID, "failed", err.Error(), s.now())
		return nil, err
	}
	if action == "delete" {
		_, err = s.repo.Delete(ctx, serverID, workloadID)
		return nil, err
	}
	newState := "stopped"
	if action == "start" || action == "restart" {
		newState = "running"
	}
	_, err = s.repo.UpdateStatus(ctx, serverID, workloadID, newState, "", s.now())
	if err != nil {
		return nil, err
	}
	rec.Status = newState
	dto := toManagedWorkloadDTO(rec, newState)
	return &dto, nil
}

func (s *WorkloadsService) Logs(ctx context.Context, serverID, userID, workloadID string, tail int) (string, bool, error) {
	srv, err := s.servers.GetServerForSSH(ctx, serverID, userID)
	if err != nil {
		return "", false, err
	}
	if srv == nil {
		return "", false, ErrServerNotFound
	}
	rec, err := s.repo.Get(ctx, serverID, workloadID)
	if err != nil {
		return "", false, err
	}
	if rec == nil {
		return "", false, ErrWorkloadNotFound
	}
	return s.executor.Logs(ctx, srv, rec.UnitName, tail)
}

func toManagedWorkloadDTO(rec *WorkloadRecord, state string) ManagedWorkload {
	return ManagedWorkload{
		ID:            rec.ID,
		Name:          rec.Name,
		State:         state,
		RestartPolicy: rec.RestartPolicy,
		Source:        rec.Kind,
		Manageable:    rec.Kind == "manual",
	}
}

func newWorkloadID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "wl-" + hex.EncodeToString(b)
}
