package version

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMatchesRootManifest(t *testing.T) {
	path := filepath.Join("..", "..", "..", ".codedock.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var manifest Info
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	cur := Current()
	if cur.Name != manifest.Name || cur.Version != manifest.Version || cur.Channel != manifest.Channel || cur.MinGoVersion != manifest.MinGoVersion {
		t.Fatalf("internal/version (%+v) drifted from .codedock.json (%+v)", cur, manifest)
	}
}
