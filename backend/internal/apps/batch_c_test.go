package apps

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type batchCMockAccess struct{}

func (batchCMockAccess) HasPermission(context.Context, string, string, string, string) bool {
	return true
}
func (batchCMockAccess) AccessibleServiceIDs(context.Context, string, string) (map[string]bool, error) {
	return map[string]bool{"svc-1": true}, nil
}

func TestRuntimeExec_AcceptsArrayAndStringCommand(t *testing.T) {
	repo := &mockAppRepo{apps: []*AppService{{ID: "svc-1", ProjectID: "proj-1", Name: "web"}}}
	svc := NewService(repo, nil, nil)
	h := NewHandler(svc, batchCMockAccess{}, nil)

	var got [][]string
	h.SetDockerExec(func(ctx context.Context, service *AppService, command []string) (string, string, int, error) {
		got = append(got, append([]string(nil), command...))
		return "ok\n", "", 0, nil
	})

	e := echo.New()
	authMW := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("user", struct {
				UserID string
				Role   string
			}{UserID: "u1", Role: "admin"})
			return next(c)
		}
	}

	tests := []struct {
		name string
		body string
		want []string
	}{
		{name: "array preserves argument boundaries", body: `{"command":["ls","-la","dir with spaces"]}`, want: []string{"ls", "-la", "dir with spaces"}},
		{name: "string wraps in sh -c", body: `{"command":"echo hello world"}`, want: []string{"sh", "-c", "echo hello world"}},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/services/svc-1/runtime/exec", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("id")
			c.SetParamValues("svc-1")
			err := authMW(h.RuntimeExec)(c)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Len(t, got, i+1)
			assert.Equal(t, tc.want, got[i])
		})
	}

	// Empty array rejected
	req := httptest.NewRequest(http.MethodPost, "/services/svc-1/runtime/exec", strings.NewReader(`{"command":[]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("svc-1")
	require.NoError(t, authMW(h.RuntimeExec)(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestFilterLogWindow_JournalctlFormats(t *testing.T) {
	raw := strings.Join([]string{
		"2026-12-25T10:00:00.123456+0000 host app[1]: early",
		"2026-12-25T12:00:00.000000+0000 host app[1]: middle",
		"2026-12-25T14:00:00+0000 host app[1]: late",
	}, "\n")
	res := filterLogWindow(raw, "2026-12-25T11:00:00Z", "2026-12-25T13:00:00Z")
	assert.True(t, res.Truncated)
	assert.Equal(t, "2026-12-25T12:00:00.000000+0000 host app[1]: middle", res.Logs)
	assert.Equal(t, "2026-12-25T12:00:00Z", res.FirstTimestamp)
	assert.Equal(t, "2026-12-25T12:00:00Z", res.LastTimestamp)

	// Classic syslog/journalctl short timestamp
	now := time.Now().UTC().Truncate(time.Second)
	shortLine := now.Format(time.Stamp) + " host app[1]: hello"
	ts, ok := extractLeadingTimestamp(shortLine)
	require.True(t, ok)
	assert.Equal(t, now.Month(), ts.Month())
	assert.Equal(t, now.Day(), ts.Day())
	assert.Equal(t, now.Hour(), ts.Hour())
}
