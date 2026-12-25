package backups

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type spyRestoreManager struct {
	restored []string
}

func (s *spyRestoreManager) TriggerBackup(context.Context, string) (*BackupRecord, error) {
	return nil, nil
}
func (s *spyRestoreManager) RestoreBackup(_ context.Context, recordID string) error {
	s.restored = append(s.restored, recordID)
	return nil
}
func (s *spyRestoreManager) UnregisterBackup(string) {}
func (s *spyRestoreManager) GetDownloadURL(context.Context, string) (string, error) {
	return "", nil
}
func (s *spyRestoreManager) DeleteBackupArtifacts(context.Context, string) error { return nil }
func (s *spyRestoreManager) PrepareRestore(context.Context, string, string) (*RestoreTarget, error) {
	return nil, nil
}
func (s *spyRestoreManager) ApplyDatabaseRestore(context.Context, string, string, func(string, string) error) error {
	return nil
}
func (s *spyRestoreManager) RestoreVolume(context.Context, string, string, string) error {
	return nil
}
func (s *spyRestoreManager) VolumeRestoreTarget(context.Context, string) (string, string, error) {
	return "", "", nil
}
func (s *spyRestoreManager) CancelVolumeRestore(string) error { return nil }

func TestRestoreVerifiesRecordBelongsToConfig(t *testing.T) {
	repo := newMockBackupConfigRepo()
	mgr := &spyRestoreManager{}
	svc := NewService(repo, nil, mgr)
	h := NewHandler(svc).SetSecurity(
		func(context.Context, string, string) string { return "proj-1" },
		func(context.Context, string, string, string, string) bool { return true },
		nil,
	)

	require.NoError(t, repo.CreateConfig(context.Background(), &BackupConfig{ID: "cfg-a", DatabaseID: "db-a"}))
	require.NoError(t, repo.CreateConfig(context.Background(), &BackupConfig{ID: "cfg-b", DatabaseID: "db-b"}))
	require.NoError(t, repo.CreateRecord(context.Background(), &BackupRecord{ID: "rec-a", BackupConfigID: "cfg-a", Status: RecordStatusCompleted}))
	require.NoError(t, repo.CreateRecord(context.Background(), &BackupRecord{ID: "rec-b", BackupConfigID: "cfg-b", Status: RecordStatusCompleted}))

	e := echo.New()

	testUser := struct {
		UserID string
		Role   string
	}{UserID: "user-1", Role: "member"}

	// Cross-config record ID must be rejected with 404 and never call RestoreBackup.
	req := httptest.NewRequest(http.MethodPost, "/backups/cfg-a/restore", bytes.NewBufferString(`{"recordId":"rec-b"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user", testUser)
	c.SetParamNames("id")
	c.SetParamValues("cfg-a")
	require.NoError(t, h.Restore(c))
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Empty(t, mgr.restored)

	// Matching record ID succeeds.
	reqOK := httptest.NewRequest(http.MethodPost, "/backups/cfg-a/restore", bytes.NewBufferString(`{"recordId":"rec-a"}`))
	reqOK.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	recOK := httptest.NewRecorder()
	cOK := e.NewContext(reqOK, recOK)
	cOK.Set("user", testUser)
	cOK.SetParamNames("id")
	cOK.SetParamValues("cfg-a")
	require.NoError(t, h.Restore(cOK))
	assert.Equal(t, http.StatusOK, recOK.Code)
	assert.Equal(t, []string{"rec-a"}, mgr.restored)
}

func TestRestoreRejectsMalformedJSON(t *testing.T) {
	repo := newMockBackupConfigRepo()
	mgr := &spyRestoreManager{}
	svc := NewService(repo, nil, mgr)
	h := NewHandler(svc).SetSecurity(
		func(context.Context, string, string) string { return "proj-1" },
		func(context.Context, string, string, string, string) bool { return true },
		nil,
	)

	require.NoError(t, repo.CreateConfig(context.Background(), &BackupConfig{ID: "cfg-a", DatabaseID: "db-a"}))
	require.NoError(t, repo.CreateRecord(context.Background(), &BackupRecord{ID: "rec-a", BackupConfigID: "cfg-a", Status: RecordStatusCompleted}))

	e := echo.New()
	testUser := struct {
		UserID string
		Role   string
	}{UserID: "user-1", Role: "member"}

	req := httptest.NewRequest(http.MethodPost, "/backups/cfg-a/restore", bytes.NewBufferString(`{invalid-json`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user", testUser)
	c.SetParamNames("id")
	c.SetParamValues("cfg-a")
	require.NoError(t, h.Restore(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Empty(t, mgr.restored)

	// Empty JSON object still falls back to the latest completed record.
	reqEmpty := httptest.NewRequest(http.MethodPost, "/backups/cfg-a/restore", bytes.NewBufferString(`{}`))
	reqEmpty.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	recEmpty := httptest.NewRecorder()
	cEmpty := e.NewContext(reqEmpty, recEmpty)
	cEmpty.Set("user", testUser)
	cEmpty.SetParamNames("id")
	cEmpty.SetParamValues("cfg-a")
	require.NoError(t, h.Restore(cEmpty))
	assert.Equal(t, http.StatusOK, recEmpty.Code)
	assert.Equal(t, []string{"rec-a"}, mgr.restored)
}

type spyOpsService struct {
	payload string
}

func (s *spyOpsService) Review(context.Context, string, string, string, string, string, string, string) (any, error) {
	return nil, nil
}
func (s *spyOpsService) GetPayload(context.Context, string) (string, error) {
	return s.payload, nil
}
func (s *spyOpsService) Apply(ctx context.Context, _, _, _, _ string, runner func(context.Context, func(string, string) error) error) error {
	return runner(ctx, func(phase, log string) error {
		return nil
	})
}

type spyProgressManager struct {
	spyRestoreManager
	gotProgress func(string, string) error
}

func (s *spyProgressManager) PrepareRestore(context.Context, string, string) (*RestoreTarget, error) {
	return &RestoreTarget{RecordID: "rec-a", DatabaseID: "db-a", Snapshot: "snap-1"}, nil
}
func (s *spyProgressManager) ApplyDatabaseRestore(_ context.Context, _, _ string, progress func(string, string) error) error {
	s.gotProgress = progress
	return nil
}

func TestApplyRestoreForwardsProgressCallback(t *testing.T) {
	repo := newMockBackupConfigRepo()
	mgr := &spyProgressManager{}
	svc := NewService(repo, nil, mgr)
	svc.SetOperations(&spyOpsService{payload: `{"recordId":"rec-a","databaseId":"db-a"}`})

	require.NoError(t, svc.ApplyRestore(context.Background(), "user-1", "op-1", "confirm"))
	assert.NotNil(t, mgr.gotProgress)
}
