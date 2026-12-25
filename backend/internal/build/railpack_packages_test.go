package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEnsureRailpackHealthcheckPackages(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "railpack.json")
	orig := `{"deploy":{"aptPackages":["libpq5"]}}`
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	restore := ensureRailpackHealthcheckPackages(dir)
	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Deploy struct {
			AptPackages []string `json:"aptPackages"`
		} `json:"deploy"`
	}
	if err := json.Unmarshal(updated, &doc); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(doc.Deploy.AptPackages, "curl") || !slices.Contains(doc.Deploy.AptPackages, "wget") {
		t.Fatalf("expected curl and wget in aptPackages, got %v", doc.Deploy.AptPackages)
	}

	restore()
	afterRestore, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterRestore) != orig {
		t.Fatalf("expected railpack.json restored, got %s", string(afterRestore))
	}
}
