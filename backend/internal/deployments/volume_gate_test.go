package deployments

import (
	"context"
	"strings"
	"testing"

	"github.com/docker/docker/client"

	appsmod "codedock/backend/internal/apps"
	"codedock/backend/internal/databases"
)

func TestVolumeGateFencesDatabaseStartup(t *testing.T) {
	t.Setenv("DEPLOY_DRY_RUN", "false")
	gate := NewVolumeGate()
	release, err := gate.AcquireVolume("codedock-db-data-db")
	if err != nil {
		t.Fatal(err)
	}
	cli, err := client.NewClientWithOpts(client.WithHost("http://127.0.0.1:1"), client.WithVersion("1.47"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	deployer := NewDatabaseDeployer(cli, nil)
	deployer.SetVolumeOperations(gate)
	_, err = deployer.SpinUp(context.Background(), &databases.Database{ID: "db", Name: "database"})
	if err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("database startup escaped restore fence: %v", err)
	}
	if err := deployer.ImportData(context.Background(), &databases.Database{ID: "db", Name: "database"}, "source"); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("database import escaped restore fence: %v", err)
	}
	other, err := gate.AcquireVolume("other")
	if err != nil {
		t.Fatal(err)
	}
	other()
	release()
	release()
	next, err := gate.AcquireVolume("codedock-db-data-db")
	if err != nil {
		t.Fatal(err)
	}
	next()
}

func TestVolumeGateFencesServiceStartsAndRestarts(t *testing.T) {
	gate := NewVolumeGate()
	release, err := gate.AcquireVolume("service:app")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	manager := NewContainerManager(nil, nil)
	manager.volumes = gate
	if _, err := manager.CreateAndStart(context.Background(), ContainerRunOptions{ServiceID: "app"}); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("service startup escaped restore fence: %v", err)
	}
	deployer := &Deployer{containerManager: manager}
	if err := deployer.RestartAppService(context.Background(), &appsmod.AppService{ID: "app"}); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("service restart escaped restore fence: %v", err)
	}
}
func TestDatabaseDeletionRejectsRestoreConflict(t *testing.T) {
	t.Setenv("DEPLOY_DRY_RUN", "true")
	gate := NewVolumeGate()
	cli, err := client.NewClientWithOpts(client.WithHost("http://127.0.0.1:1"), client.WithVersion("1.47"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	deployer := NewDatabaseDeployer(cli, nil)
	deployer.SetVolumeOperations(gate)
	release, err := gate.AcquireVolume("codedock-db-data-db")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	deleted := false
	err = deployer.Remove(context.Background(), "db", func() error { deleted = true; return nil })
	if err == nil || deleted {
		t.Fatal("database deletion escaped restore fence")
	}
}
