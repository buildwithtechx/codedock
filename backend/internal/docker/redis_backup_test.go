package docker

import (
	"os/exec"
	"strings"
	"testing"
)

func TestRedisTemplateBackupCommandExportsRDB(t *testing.T) {
	mgr, err := NewTemplateManager()
	if err != nil {
		t.Fatalf("NewTemplateManager: %v", err)
	}
	cf, err := mgr.GetTemplate("redis")
	if err != nil {
		t.Fatalf("GetTemplate(redis): %v", err)
	}
	svc, ok := cf.Services["redis"]
	if !ok || svc.XCodedock == nil || svc.XCodedock.Backup == nil {
		t.Fatal("redis backup configuration missing")
	}
	cmd := svc.XCodedock.Backup.Command
	if len(cmd) != 5 || cmd[0] != "sh" || cmd[1] != "-c" {
		t.Fatalf("unexpected redis backup command shape: %#v", cmd)
	}
	if !strings.Contains(cmd[2], "--rdb") {
		t.Fatalf("redis backup script must export RDB via --rdb, got %q", cmd[2])
	}
	if strings.Contains(cmd[2], "${db.password}") {
		t.Fatalf("password placeholder must be passed as positional arg, not interpolated into shell source: %q", cmd[2])
	}
	if cmd[4] != "${db.password}" {
		t.Fatalf("expected ${db.password} as positional argument $1, got %q", cmd[4])
	}
	if svc.XCodedock.Backup.FileExtension != ".rdb" {
		t.Fatalf("unexpected file extension: %q", svc.XCodedock.Backup.FileExtension)
	}
	if out, err := exec.Command("sh", "-n", "-c", cmd[2]).CombinedOutput(); err != nil {
		t.Fatalf("redis backup shell script syntax error: %v (%s)", err, string(out))
	}
}
