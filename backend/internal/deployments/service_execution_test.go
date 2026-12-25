package deployments

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	config "codedock/backend/configs"
)

func setTestDataDir(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	cfg := config.Get()
	prev := cfg.Server.DataDir
	cfg.Server.DataDir = tmp
	t.Cleanup(func() { cfg.Server.DataDir = prev })
	return tmp
}

func TestExecuteDeploymentAsyncCleansBuildDirWhenBusy(t *testing.T) {
	tmp := setTestDataDir(t)

	depID := "dep-busy-cleanup"
	buildDir := filepath.Join(tmp, "builds", depID)
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(buildDir, "index.txt"), []byte("archive"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := newMockDeploymentRepo()
	dep := &Deployment{
		ID:        depID,
		ServiceID: "svc-1",
		ProjectID: "proj-1",
		Status:    DeploymentStatusBuilding,
	}
	if err := repo.Create(context.Background(), dep); err != nil {
		t.Fatal(err)
	}
	svc := NewDeploymentService(repo, nil, nil, nil, nil, nil)
	svc.operations["service:svc-1"] = func() {}
	svc.ExecuteDeploymentAsync(dep)

	if _, err := os.Stat(buildDir); !os.IsNotExist(err) {
		t.Fatalf("expected build dir %q to be removed on busy rejection, stat err=%v", buildDir, err)
	}
}

func TestExecuteDeploymentPreservesBuildDirWhenRootDirectorySet(t *testing.T) {
	tmp := setTestDataDir(t)

	var gotSourceDir string
	depID := "dep-root-dir"
	buildDir := filepath.Join(tmp, "builds", depID)
	if err := os.MkdirAll(filepath.Join(buildDir, "apps"), 0o755); err != nil {
		t.Fatal(err)
	}

	app := &AppServiceSummary{ID: "svc-1", Name: "web", RootDirectory: "apps/web"}
	svc := NewDeploymentService(nil, &staticAppLookup{app: app}, nil, nil, &captureSourceDirEngine{onDeploy: func(dir string) {
		gotSourceDir = dir
	}}, nil)
	_, err := svc.executeDeployment(context.Background(), &Deployment{ID: depID, ServiceID: "svc-1", Trigger: "Archive Deploy"}, &deploymentLogWriter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotSourceDir != buildDir {
		t.Fatalf("expected sourceDir=%q when RootDirectory is set, got %q", buildDir, gotSourceDir)
	}
}

type staticAppLookup struct{ app *AppServiceSummary }

func (s *staticAppLookup) GetAppService(context.Context, string) (*AppServiceSummary, error) {
	return s.app, nil
}
func (s *staticAppLookup) UpdateAppContainerID(context.Context, string, string) error { return nil }

type captureSourceDirEngine struct {
	DeployEngine
	onDeploy func(string)
}

func (c *captureSourceDirEngine) DeployApp(_ context.Context, _ *AppServiceSummary, sourceDir string, _ io.Writer) (string, error) {
	c.onDeploy(sourceDir)
	return "ctr-1", nil
}
