package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	cdkdb "codedock/backend/database"
	"codedock/backend/internal/testdb"
	"codedock/backend/internal/users"
)

type stubProjectAccess struct {
	allow map[string]bool
}

func (s stubProjectAccess) HasPermission(_ context.Context, projectID, userID, _ string, _ string) bool {
	return s.allow[userID+":"+projectID]
}

func withUserClaims(c echo.Context, userID string, role users.UserRole) {
	c.Set("user", &users.UserClaims{UserID: userID, Role: role})
}

func TestActionRunReadAuthorization(t *testing.T) {
	repo := newMemoryActionsRepo()
	repo.workflows["wf-proj"] = &ActionWorkflow{ID: "wf-proj", ProjectID: "proj-1", Name: "Proj WF"}
	repo.workflows["wf-global"] = &ActionWorkflow{ID: "wf-global", ProjectID: "", Name: "Global WF"}
	repo.runs["run-proj"] = &ActionRun{ID: "run-proj", WorkflowID: "wf-proj", Name: "Proj Run"}
	repo.runs["run-global"] = &ActionRun{ID: "run-global", WorkflowID: "wf-global", Name: "Global Run"}
	repo.jobs["run-proj"] = []*ActionJobRecord{{ID: "j-1", RunID: "run-proj", Name: "build"}}
	repo.events["run-proj"] = []*ActionEventRecord{{ID: "e-1", RunID: "run-proj", Kind: "log", Message: "ok"}}

	h := NewActionsHandler(repo)
	h.SetAccessChecker(stubProjectAccess{allow: map[string]bool{"member-1:proj-1": true}})
	e := echo.New()

	call := func(handler echo.HandlerFunc, runID, userID string, role users.UserRole, authed bool) (int, error) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(runID)
		if authed {
			withUserClaims(c, userID, role)
		}
		err := handler(c)
		if err != nil {
			if he, ok := err.(*echo.HTTPError); ok {
				return he.Code, nil
			}
			return 0, err
		}
		return rec.Code, nil
	}

	for name, fn := range map[string]echo.HandlerFunc{
		"GetRun":        h.GetRun,
		"ListRunJobs":   h.ListRunJobs,
		"ListRunEvents": h.ListRunEvents,
	} {
		if code, err := call(fn, "run-proj", "", "", false); err != nil || code != http.StatusUnauthorized {
			t.Fatalf("%s unauth: got code=%d err=%v, want 401", name, code, err)
		}
		if code, err := call(fn, "run-proj", "outsider", users.UserRoleMember, true); err != nil || code != http.StatusForbidden {
			t.Fatalf("%s outsider: got code=%d err=%v, want 403", name, code, err)
		}
		if code, err := call(fn, "run-global", "member-1", users.UserRoleMember, true); err != nil || code != http.StatusForbidden {
			t.Fatalf("%s global non-admin: got code=%d err=%v, want 403", name, code, err)
		}
		if code, err := call(fn, "run-proj", "member-1", users.UserRoleMember, true); err != nil || code != http.StatusOK {
			t.Fatalf("%s member: got code=%d err=%v, want 200", name, code, err)
		}
		if code, err := call(fn, "run-global", "admin-1", users.UserRoleAdmin, true); err != nil || code != http.StatusOK {
			t.Fatalf("%s global admin: got code=%d err=%v, want 200", name, code, err)
		}
	}
}

func TestRunnerProtocolAuthenticatedBySessionToken(t *testing.T) {
	repo := newMemoryActionsRepo()
	h := NewActionsHandler(repo)
	e := echo.New()
	apiGroup := e.Group("/api")
	authGroup := apiGroup.Group("")
	authGroup.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			return echo.NewHTTPError(http.StatusUnauthorized, "jwt required")
		}
	})
	RegisterRoutes(authGroup, nil, h, apiGroup)

	// Create session directly via handler
	req := httptest.NewRequest(http.MethodPost, "/api/actions/runners/r-1/sessions", bytes.NewBufferString(`{}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("r-1")
	if err := h.CreateRunnerSession(c); err != nil {
		t.Fatalf("create session: %v", err)
	}
	var sessResp struct {
		Session ActionRunnerSession `json:"session"`
		Token   string              `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sessResp)

	// Heartbeat without token fails with 401
	req = httptest.NewRequest(http.MethodPost, "/api/actions/runners/r-1/sessions/"+sessResp.Session.ID+"/heartbeat", bytes.NewBufferString(`{"status":"active"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("heartbeat without token: expected 401, got %d", rec.Code)
	}

	// Heartbeat with wrong runner ID fails with 401
	req = httptest.NewRequest(http.MethodPost, "/api/actions/runners/r-other/sessions/"+sessResp.Session.ID+"/heartbeat", bytes.NewBufferString(`{"status":"active"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+sessResp.Token)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("heartbeat wrong runner: expected 401, got %d", rec.Code)
	}

	// Heartbeat with valid session token succeeds without JWT
	req = httptest.NewRequest(http.MethodPost, "/api/actions/runners/r-1/sessions/"+sessResp.Session.ID+"/heartbeat", bytes.NewBufferString(`{"status":"busy"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+sessResp.Token)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("heartbeat with valid token: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Enqueue command directly, then lease & complete with session token
	cmd := &ActionCommandRecord{ID: "cmd-1", RunnerID: "r-1", Kind: "run_job", Status: "pending", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	_ = repo.CreateCommand(context.Background(), cmd)

	req = httptest.NewRequest(http.MethodPost, "/api/actions/runners/r-1/commands/lease", bytes.NewBufferString(`{"sessionId":"`+sessResp.Session.ID+`","limit":5}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+sessResp.Token)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || repo.commands["cmd-1"].Status != "leased" {
		t.Fatalf("lease failed: code=%d status=%s body=%s", rec.Code, repo.commands["cmd-1"].Status, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/actions/runners/r-1/commands/cmd-1/complete", bytes.NewBufferString(`{"status":"completed","result":{"ok":true}}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+sessResp.Token)
	req.Header.Set("X-Runner-Session-Id", sessResp.Session.ID)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || repo.commands["cmd-1"].Status != "completed" {
		t.Fatalf("complete failed: code=%d status=%s body=%s", rec.Code, repo.commands["cmd-1"].Status, rec.Body.String())
	}
}

func TestRunnerSessionAndCommandLifecycle(t *testing.T) {
	repo := newMemoryActionsRepo()
	h := NewActionsHandler(repo)
	e := echo.New()

	// Create session
	req := httptest.NewRequest(http.MethodPost, "/actions/runners/r-1/sessions", bytes.NewBufferString(`{"capabilities":{"docker":true}}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("r-1")
	if err := h.CreateRunnerSession(c); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var sessResp struct {
		Session ActionRunnerSession `json:"session"`
		Token   string              `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sessResp)
	if sessResp.Session.ID == "" || sessResp.Token == "" {
		t.Fatalf("expected session id and token, got %+v", sessResp)
	}

	// Heartbeat
	req = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"status":"busy"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id", "sessionId")
	c.SetParamValues("r-1", sessResp.Session.ID)
	if err := h.HeartbeatRunnerSession(c); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("heartbeat failed: code=%d err=%v", rec.Code, err)
	}

	// Enqueue -> Lease -> Complete
	req = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"kind":"run_job","payload":{"jobId":"j-1"}}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("r-1")
	if err := h.EnqueueCommand(c); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("enqueue failed: code=%d err=%v", rec.Code, err)
	}
	var cmd ActionCommandRecord
	_ = json.Unmarshal(rec.Body.Bytes(), &cmd)

	req = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"sessionId":"`+sessResp.Session.ID+`","limit":5}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("r-1")
	if err := h.LeaseCommands(c); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("lease failed: code=%d err=%v", rec.Code, err)
	}
	if repo.commands[cmd.ID].Status != "leased" {
		t.Fatalf("expected command status leased, got %s", repo.commands[cmd.ID].Status)
	}

	req = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"status":"completed","result":{"exitCode":0}}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id", "commandId")
	c.SetParamValues("r-1", cmd.ID)
	c.Set("runner_session_id", "wrong-session")
	err := h.CompleteCommand(c)
	if he, ok := err.(*echo.HTTPError); !ok || he.Code != http.StatusConflict {
		t.Fatalf("expected 409 for wrong session, got %v", err)
	}

	req = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"status":"completed","result":{"exitCode":0}}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id", "commandId")
	c.SetParamValues("r-1", cmd.ID)
	c.Set("runner_session_id", sessResp.Session.ID)
	if err := h.CompleteCommand(c); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("complete failed: code=%d err=%v", rec.Code, err)
	}
	if repo.commands[cmd.ID].Status != "completed" {
		t.Fatalf("expected command status completed, got %s", repo.commands[cmd.ID].Status)
	}
}

func TestLeasePendingCommandsRequeuesExpiredAndInactiveSessions(t *testing.T) {
	db := testdb.Open(t)
	if err := cdkdb.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	repo := NewRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	runnerID := "r-lease-recover"
	if err := repo.CreateRunner(ctx, &ActionRunner{
		ID: runnerID, Name: "runner-recover", Kind: "self-hosted", Mode: "docker",
		Status: "online", Enabled: true, CreatedAt: now.Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("create runner: %v", err)
	}

	sessions := []*ActionRunnerSession{
		{ID: "s-expired", RunnerID: runnerID, TokenHash: "h1", Status: "active", LastHeartbeatAt: now.Add(-2 * time.Hour), ExpiresAt: now.Add(-time.Minute), CreatedAt: now, UpdatedAt: now},
		{ID: "s-revoked", RunnerID: runnerID, TokenHash: "h2", Status: "revoked", LastHeartbeatAt: now, ExpiresAt: now.Add(time.Hour), CreatedAt: now, UpdatedAt: now},
		{ID: "s-active", RunnerID: runnerID, TokenHash: "h3", Status: "active", LastHeartbeatAt: now, ExpiresAt: now.Add(time.Hour), CreatedAt: now, UpdatedAt: now},
		{ID: "s-replacement", RunnerID: runnerID, TokenHash: "h4", Status: "active", LastHeartbeatAt: now, ExpiresAt: now.Add(time.Hour), CreatedAt: now, UpdatedAt: now},
	}
	for _, s := range sessions {
		if err := repo.CreateRunnerSession(ctx, s); err != nil {
			t.Fatalf("create session %s: %v", s.ID, err)
		}
	}

	cmds := []*ActionCommandRecord{
		{ID: "cmd-exp", RunnerID: runnerID, SessionID: "s-expired", Kind: "run_job", Status: "leased", CreatedAt: now.Add(-3 * time.Minute), UpdatedAt: now},
		{ID: "cmd-rev", RunnerID: runnerID, SessionID: "s-revoked", Kind: "run_job", Status: "leased", CreatedAt: now.Add(-2 * time.Minute), UpdatedAt: now},
		{ID: "cmd-act", RunnerID: runnerID, SessionID: "s-active", Kind: "run_job", Status: "leased", CreatedAt: now.Add(-time.Minute), UpdatedAt: now},
	}
	for _, cmd := range cmds {
		if err := repo.CreateCommand(ctx, cmd); err != nil {
			t.Fatalf("create command %s: %v", cmd.ID, err)
		}
	}

	leased, err := repo.LeasePendingCommands(ctx, runnerID, "s-replacement", 10, now)
	if err != nil {
		t.Fatalf("lease pending commands: %v", err)
	}
	if len(leased) != 2 {
		t.Fatalf("expected 2 recovered commands, got %d (%+v)", len(leased), leased)
	}
	gotSet := map[string]bool{}
	for _, c := range leased {
		gotSet[c.ID] = true
		if c.SessionID != "s-replacement" || c.Status != "leased" {
			t.Fatalf("expected command %s leased by s-replacement, got status=%s session=%s", c.ID, c.Status, c.SessionID)
		}
	}
	if !gotSet["cmd-exp"] || !gotSet["cmd-rev"] {
		t.Fatalf("expected cmd-exp and cmd-rev, got %v", gotSet)
	}
}
