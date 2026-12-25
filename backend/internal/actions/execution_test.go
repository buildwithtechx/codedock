package actions

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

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
	if err := h.CompleteCommand(c); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("complete failed: code=%d err=%v", rec.Code, err)
	}
	if repo.commands[cmd.ID].Status != "completed" {
		t.Fatalf("expected command status completed, got %s", repo.commands[cmd.ID].Status)
	}
}
