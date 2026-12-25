package deployments

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/docker/docker/client"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"codedock/backend/internal/databases"
)

func TestHealthCheckMaxRetries(t *testing.T) {
	assert.Equal(t, 30, healthCheckMaxRetries(0))
	assert.Equal(t, 1, healthCheckMaxRetries(1))
	assert.Equal(t, 60, healthCheckMaxRetries(120))
	assert.Equal(t, 900, healthCheckMaxRetries(1800))
}

func TestTraefikProbeTarget(t *testing.T) {
	url, sni := traefikProbeTarget("app.localhost", "/health", 8080, 8443)
	assert.Equal(t, "http://127.0.0.1:8080/health", url)
	assert.Empty(t, sni)

	url, sni = traefikProbeTarget("app.example.com", "/health", 8080, 8443)
	assert.Equal(t, "https://127.0.0.1:8443/health", url)
	assert.Equal(t, "app.example.com", sni)
}

func TestBuildTraefikLabelsAddsRolloutProbeRouter(t *testing.T) {
	manager := &ContainerManager{}
	labels := manager.buildTraefikLabels("svc", []RouteHost{
		{Host: "app.example.com"},
	}, 3000, "/health", map[string]string{"codedock.rollout": "abcdef12-3456-7890-0000-000000000000"})

	wantSvc := "svc-abcdef12"
	probeRouter := wantSvc + "-probe"
	assert.Equal(t, "Host(`rollout-abcdef12.localhost`)", labels["traefik.http.routers."+probeRouter+".rule"])
	assert.Equal(t, "web", labels["traefik.http.routers."+probeRouter+".entrypoints"])
	assert.Equal(t, wantSvc, labels["traefik.http.routers."+probeRouter+".service"])
}

type fakeCodeSync struct {
	called bool
}

func (f *fakeCodeSync) SyncCodebase(context.Context, string, string, string, string, io.Writer) error {
	f.called = true
	return nil
}

type fakeAppLookup struct {
	app *AppServiceSummary
}

func (f *fakeAppLookup) GetAppService(context.Context, string) (*AppServiceSummary, error) {
	return f.app, nil
}
func (f *fakeAppLookup) UpdateAppContainerID(context.Context, string, string) error { return nil }

type fakeDeployEngine struct {
	containerID string
	imageRef    string
}

func (f *fakeDeployEngine) DeployApp(context.Context, *AppServiceSummary, string, io.Writer) (string, error) {
	return f.containerID, nil
}
func (f *fakeDeployEngine) StopApp(context.Context, string) error { return nil }
func (f *fakeDeployEngine) ResolveContainerImage(context.Context, string) string {
	return f.imageRef
}
func (f *fakeDeployEngine) BeginServiceOperation(ctx context.Context, _ string) (context.Context, func(), error) {
	return ctx, func() {}, nil
}

type failingUpdateRepo struct {
	*mockDeploymentRepo
	updateErr error
}

func (r *failingUpdateRepo) Update(ctx context.Context, d *Deployment) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	return r.mockDeploymentRepo.Update(ctx, d)
}

func TestExecuteDeployment_ArchiveSkipsGitSyncAndPropagatesImageRefUpdateError(t *testing.T) {
	repo := &failingUpdateRepo{mockDeploymentRepo: newMockDeploymentRepo()}
	syncer := &fakeCodeSync{}
	engine := &fakeDeployEngine{containerID: "ctr-1", imageRef: "registry.example/app:sha1"}
	apps := &fakeAppLookup{app: &AppServiceSummary{ID: "svc-1", ProjectID: "proj-1", Name: "web", RepositoryURL: "https://github.com/org/repo"}}
	svc := NewDeploymentService(repo, apps, nil, syncer, engine, nil)

	dep := &Deployment{ID: "dep-arch", ServiceID: "svc-1", ProjectID: "proj-1", Branch: "archive", Trigger: "Archive Deploy"}
	require.NoError(t, repo.Create(context.Background(), dep))

	// Archive deploy skips Git sync even when repository URL is set.
	logWriter := &deploymentLogWriter{service: svc, id: dep.ID, ctx: context.Background()}
	cid, err := svc.executeDeployment(context.Background(), dep, logWriter)
	require.NoError(t, err)
	assert.Equal(t, "ctr-1", cid)
	assert.False(t, syncer.called, "archive deploy must not run Git sync")
	assert.Equal(t, "registry.example/app:sha1", dep.ImageRef)

	// repo.Update failure when persisting resolved image_ref must be propagated.
	repo.updateErr = errors.New("db write failed")
	cid, err = svc.executeDeployment(context.Background(), dep, logWriter)
	require.Error(t, err)
	assert.Equal(t, "ctr-1", cid)
	assert.Contains(t, err.Error(), "persist resolved image ref")
}

type fakeProjectLookup struct {
	allow bool
}

func (f *fakeProjectLookup) HasPermission(context.Context, string, string, string, string) bool {
	return f.allow
}
func (f *fakeProjectLookup) Get(context.Context, string) (any, error) { return nil, nil }

func TestListOrganizationDeployments_RejectsProjectOnlyAndUnauthorizedProject(t *testing.T) {
	repo := newMockDeploymentRepo()
	svc := NewDeploymentService(repo, nil, nil, nil, nil, nil)
	h := NewDeploymentHandler(svc, nil, &fakeProjectLookup{allow: false}, nil, nil)
	e := echo.New()

	// Project-only query on org route must be rejected with 400.
	req := httptest.NewRequest(http.MethodGet, "/deployments?projectId=proj-1", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.ListOrganizationDeployments(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// Org + unauthorized projectId must return 403 for non-admin user.
	req = httptest.NewRequest(http.MethodGet, "/deployments?organizationId=org-1&projectId=proj-1", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.Set("user", struct {
		UserID string
		Role   string
	}{UserID: "u-1", Role: "member"})
	require.NoError(t, h.ListOrganizationDeployments(c))
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Get and GetLogs must enforce user authentication and project authorization.
	require.NoError(t, repo.Create(context.Background(), &Deployment{ID: "dep-1", ProjectID: "proj-1", BuildLogs: "secret"}))
	for name, fn := range map[string]echo.HandlerFunc{"Get": h.Get, "GetLogs": h.GetLogs, "ExplainFailure": h.ExplainFailure} {
		req = httptest.NewRequest(http.MethodGet, "/deployments/dep-1", nil)
		rec = httptest.NewRecorder()
		c = e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues("dep-1")
		require.NoError(t, fn(c), name)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, name)

		req = httptest.NewRequest(http.MethodGet, "/deployments/dep-1", nil)
		rec = httptest.NewRecorder()
		c = e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues("dep-1")
		c.Set("user", struct {
			UserID string
			Role   string
		}{UserID: "u-1", Role: "member"})
		require.NoError(t, fn(c), name)
		assert.Equal(t, http.StatusForbidden, rec.Code, name)
	}
}

func TestAuthorizeDeployment_ProjectScopedToken(t *testing.T) {
	repo := newMockDeploymentRepo()
	require.NoError(t, repo.Create(context.Background(), &Deployment{ID: "dep-tok", ProjectID: "proj-1", BuildLogs: "ok"}))
	svc := NewDeploymentService(repo, nil, nil, nil, nil, nil)
	h := NewDeploymentHandler(svc, nil, &fakeProjectLookup{allow: false}, nil, nil)
	e := echo.New()

	call := func(boundProjectID, depID string) int {
		req := httptest.NewRequest(http.MethodGet, "/deployments/"+depID, nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(depID)
		c.Set("user", struct {
			UserID string
			Role   string
		}{UserID: "tok-1", Role: "token"})
		if boundProjectID != "" {
			c.Set("project_id", boundProjectID)
		}
		require.NoError(t, h.Get(c))
		return rec.Code
	}

	assert.Equal(t, http.StatusForbidden, call("", "dep-tok"))
	assert.Equal(t, http.StatusForbidden, call("proj-other", "dep-tok"))
	assert.Equal(t, http.StatusNotFound, call("proj-1", "dep-missing"))
	assert.Equal(t, http.StatusOK, call("proj-1", "dep-tok"))
}

func TestResolveImportDiskTargetAndParseRedisMemory(t *testing.T) {
	volDir := t.TempDir()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/volumes/codedock-db-data-db1") {
			_ = json.NewEncoder(w).Encode(map[string]any{"Name": "codedock-db-data-db1", "Mountpoint": volDir})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	cli, err := client.NewClientWithOpts(client.WithHost(srv.URL), client.WithVersion("1.47"), client.WithHTTPClient(srv.Client()))
	require.NoError(t, err)
	defer cli.Close()

	target := resolveImportDiskTarget(context.Background(), cli, "codedock-db-data-db1", "/fallback")
	assert.Equal(t, volDir, target)

	fallback := resolveImportDiskTarget(context.Background(), cli, "missing-vol", "/fallback")
	assert.Equal(t, "/fallback", fallback)

	bytes, ok := parseRedisUsedMemory("# Memory\r\nused_memory:4194304\r\nused_memory_human:4.00M\r\n")
	require.True(t, ok)
	assert.Equal(t, uint64(4194304), bytes)

	// Unknown remote size should fail closed instead of falling back to 1 GiB.
	t.Setenv("DEPLOY_DRY_RUN", "false")
	_, err = estimateImportSourceSize(context.Background(), nil, "codedock-db-test", &databases.Database{ID: "db1", Engine: "postgres"}, "postgres://remote/db")
	require.Error(t, err)
}
