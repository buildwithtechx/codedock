package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

// ensureRailpackHealthcheckPackages keeps curl and wget present when a repo's
// railpack.json overrides deploy.aptPackages, preventing broken health checks.
func ensureRailpackHealthcheckPackages(sourceDir string) func() {
	path := filepath.Join(sourceDir, "railpack.json")
	original, err := os.ReadFile(path)
	if err != nil {
		return func() {}
	}
	var doc map[string]any
	if err := json.Unmarshal(original, &doc); err != nil {
		return func() {}
	}
	deploy, ok := doc["deploy"].(map[string]any)
	if !ok {
		return func() {}
	}
	rawPkgs, hasPkgs := deploy["aptPackages"].([]any)
	if !hasPkgs {
		return func() {}
	}
	pkgs := make([]string, 0, len(rawPkgs)+2)
	for _, p := range rawPkgs {
		if s, ok := p.(string); ok {
			pkgs = append(pkgs, s)
		}
	}
	changed := false
	for _, req := range []string{"curl", "wget"} {
		if !slices.Contains(pkgs, req) {
			pkgs = append(pkgs, req)
			changed = true
		}
	}
	if !changed {
		return func() {}
	}
	deploy["aptPackages"] = pkgs
	updated, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return func() {}
	}
	if err := os.WriteFile(path, updated, 0o644); err != nil {
		return func() {}
	}
	return func() { _ = os.WriteFile(path, original, 0o644) }
}
