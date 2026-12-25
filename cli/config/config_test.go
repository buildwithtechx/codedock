package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"CODEDOCK_CONFIG",
		"CODEDOCK_PROFILE",
		"CODEDOCK_SERVER_URL",
		"CODEDOCK_URL",
		"CODEDOCK_TOKEN",
		"XDG_CONFIG_HOME",
		"HOME",
	} {
		t.Setenv(k, "")
	}
}

func TestGetConfigPath_XDGAndOverride(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "xdg"))

	path, err := GetConfigPath()
	if err != nil {
		t.Fatalf("GetConfigPath failed: %v", err)
	}
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir failed: %v", err)
	}
	want := filepath.Join(userConfigDir, "codedock", "config.json")
	if path != want {
		t.Fatalf("got path %q, want %q", path, want)
	}

	override := filepath.Join(tmp, "custom", "my-codedock.json")
	t.Setenv("CODEDOCK_CONFIG", override)
	path, err = GetConfigPath()
	if err != nil {
		t.Fatalf("GetConfigPath override failed: %v", err)
	}
	if path != override {
		t.Fatalf("got override path %q, want %q", path, override)
	}
}

func TestLoad_LegacyFallbackAndSaveToXDG(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "xdg"))

	legacyPath := filepath.Join(tmp, ".codedock", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0700); err != nil {
		t.Fatal(err)
	}
	legacyJSON := `{"serverUrl":"https://legacy.example.com","token":"legacy-tok","email":"old@example.com"}`
	if err := os.WriteFile(legacyPath, []byte(legacyJSON), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load legacy fallback failed: %v", err)
	}
	if cfg.ServerURL != "https://legacy.example.com" || cfg.Token != "legacy-tok" || cfg.Email != "old@example.com" {
		t.Fatalf("unexpected legacy config: %+v", cfg)
	}
	if p, ok := cfg.GetProfile("default"); !ok || p.Token != "legacy-tok" {
		t.Fatalf("expected legacy config as default profile, got %+v ok=%v", p, ok)
	}

	// Saving must write to the XDG path, not overwrite the legacy file.
	cfg.SetProfile("default", Profile{
		ServerURL: "https://xdg.example.com/",
		Token:     "xdg-tok",
		Email:     "new@example.com",
	})
	if err := Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	xdgPath, err := GetConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(xdgPath); err != nil {
		t.Fatalf("expected XDG config file to exist at %s: %v", xdgPath, err)
	}

	// Legacy file must remain untouched.
	gotLegacy, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotLegacy) != legacyJSON {
		t.Fatalf("legacy file was modified: got %s", string(gotLegacy))
	}

	// Verify XDG config loads with updated values and trailing slash stripped.
	reloaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ServerURL != "https://xdg.example.com" || reloaded.Token != "xdg-tok" {
		t.Fatalf("unexpected reloaded config: %+v", reloaded)
	}
}

func TestLoad_OverrideDoesNotFallBackToLegacy(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "xdg"))

	legacyPath := filepath.Join(tmp, ".codedock", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, []byte(`{"serverUrl":"https://legacy.example.com","token":"legacy-tok"}`), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("CODEDOCK_CONFIG", filepath.Join(tmp, "nonexistent.json"))
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.ServerURL != "" || cfg.Token != "" {
		t.Fatalf("expected empty config when CODEDOCK_CONFIG does not exist, got %+v", cfg)
	}
}

func TestSave_AtomicAndPermissions(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "codedock", "config.json")
	t.Setenv("CODEDOCK_CONFIG", cfgPath)

	cfg := &Config{}
	cfg.SetProfile("prod", Profile{
		ServerURL: "https://prod.example.com",
		Token:     "secret-token",
		Email:     "admin@example.com",
	})

	if err := Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Ensure no temp files were left behind.
	entries, err := os.ReadDir(filepath.Dir(cfgPath))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("unexpected files in config dir: %+v", entries)
	}

	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(filepath.Dir(cfgPath))
		if err != nil {
			t.Fatal(err)
		}
		if perm := dirInfo.Mode().Perm(); perm != 0700 {
			t.Fatalf("got dir perm %o, want 0700", perm)
		}
		fileInfo, err := os.Stat(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if perm := fileInfo.Mode().Perm(); perm != 0600 {
			t.Fatalf("got file perm %o, want 0600", perm)
		}
	}

	// Confirm valid JSON with mirrored top-level compatibility fields.
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid JSON written: %v", err)
	}
	if parsed["currentProfile"] != "prod" {
		t.Fatalf("expected currentProfile=prod, got %v", parsed["currentProfile"])
	}
	if parsed["serverUrl"] != "https://prod.example.com" || parsed["token"] != "secret-token" {
		t.Fatalf("expected mirrored top-level fields, got %v", parsed)
	}
}

func TestProfileCRUD(t *testing.T) {
	cfg := &Config{
		ServerURL: "https://legacy.example.com",
		Token:     "legacy-tok",
		Email:     "legacy@example.com",
	}

	if cfg.ActiveProfileName() != DefaultProfileName {
		t.Fatalf("expected default active profile, got %q", cfg.ActiveProfileName())
	}

	// Adding a second profile must preserve the legacy config under "default".
	cfg.SetProfile("staging", Profile{
		ServerURL: "https://staging.example.com/",
		Token:     "staging-tok",
		Email:     "stage@example.com",
	})
	if cfg.ActiveProfileName() != DefaultProfileName {
		t.Fatalf("expected active profile to remain default, got %q", cfg.ActiveProfileName())
	}
	if def, ok := cfg.GetProfile("default"); !ok || def.Token != "legacy-tok" {
		t.Fatalf("legacy default profile lost: %+v ok=%v", def, ok)
	}
	if stg, ok := cfg.GetProfile("staging"); !ok || stg.ServerURL != "https://staging.example.com" {
		t.Fatalf("unexpected staging profile: %+v ok=%v", stg, ok)
	}

	cfg.SetProfile("alpha", Profile{ServerURL: "https://alpha.example.com", Token: "alpha-tok"})
	if got, want := cfg.ProfileNames(), []string{"alpha", "default", "staging"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ProfileNames() = %v, want %v", got, want)
	}

	if err := cfg.UseProfile("nonexistent"); err == nil {
		t.Fatal("expected error switching to nonexistent profile")
	}
	if err := cfg.UseProfile("staging"); err != nil {
		t.Fatalf("UseProfile(staging) failed: %v", err)
	}
	if cfg.ActiveProfileName() != "staging" || cfg.Token != "staging-tok" {
		t.Fatalf("mirror not updated on UseProfile: %+v", cfg)
	}

	if err := cfg.DeleteProfile("missing"); err == nil {
		t.Fatal("expected error deleting missing profile")
	}
	// Deleting active profile falls back to "default" if present.
	if err := cfg.DeleteProfile("staging"); err != nil {
		t.Fatalf("DeleteProfile(staging) failed: %v", err)
	}
	if cfg.ActiveProfileName() != DefaultProfileName || cfg.Token != "legacy-tok" {
		t.Fatalf("expected fallback to default, got active=%q token=%q", cfg.ActiveProfileName(), cfg.Token)
	}

	// Deleting "default" falls back to first alphabetical remaining profile ("alpha").
	if err := cfg.DeleteProfile("default"); err != nil {
		t.Fatalf("DeleteProfile(default) failed: %v", err)
	}
	if cfg.ActiveProfileName() != "alpha" || cfg.Token != "alpha-tok" {
		t.Fatalf("expected fallback to alpha, got active=%q token=%q", cfg.ActiveProfileName(), cfg.Token)
	}

	// Deleting the last profile clears everything.
	if err := cfg.DeleteProfile("alpha"); err != nil {
		t.Fatalf("DeleteProfile(alpha) failed: %v", err)
	}
	if cfg.ServerURL != "" || cfg.Token != "" || cfg.CurrentProfile != "" || len(cfg.Profiles) != 0 {
		t.Fatalf("expected cleared config, got %+v", cfg)
	}
}

func TestResolve_Precedence(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")
	t.Setenv("CODEDOCK_CONFIG", cfgPath)

	cfg := &Config{}
	cfg.SetProfile("default", Profile{ServerURL: "https://default.example.com", Token: "tok-default"})
	cfg.SetProfile("staging", Profile{ServerURL: "https://staging.example.com", Token: "tok-staging"})
	cfg.SetProfile("prod", Profile{ServerURL: "https://prod.example.com", Token: "tok-prod"})
	if err := cfg.UseProfile("default"); err != nil {
		t.Fatal(err)
	}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}

	// 1. Default active profile
	url, tok, err := Resolve("", "", "")
	if err != nil || url != "https://default.example.com" || tok != "tok-default" {
		t.Fatalf("default resolve = (%q, %q, %v)", url, tok, err)
	}

	// 2. CODEDOCK_PROFILE overrides CurrentProfile
	t.Setenv("CODEDOCK_PROFILE", "staging")
	url, tok, err = Resolve("", "", "")
	if err != nil || url != "https://staging.example.com" || tok != "tok-staging" {
		t.Fatalf("env profile resolve = (%q, %q, %v)", url, tok, err)
	}

	// 3. --profile overrides CODEDOCK_PROFILE
	url, tok, err = Resolve("prod", "", "")
	if err != nil || url != "https://prod.example.com" || tok != "tok-prod" {
		t.Fatalf("flag profile resolve = (%q, %q, %v)", url, tok, err)
	}

	// 4. Explicit profile stays paired and does NOT mix with single env CODEDOCK_URL
	t.Setenv("CODEDOCK_URL", "https://fallback-env.example.com/")
	url, tok, err = Resolve("prod", "", "")
	if err != nil || url != "https://prod.example.com" || tok != "tok-prod" {
		t.Fatalf("explicit profile should not mix env server: (%q, %q, %v)", url, tok, err)
	}

	// 5. Partial flag override with explicit profile is rejected
	if _, _, err := Resolve("prod", "", "tok-other"); err == nil {
		t.Fatalf("expected error for partial --token override with explicit --profile")
	}

	// 6. Full env pair (CODEDOCK_SERVER_URL + CODEDOCK_TOKEN) overrides active profile when no explicit profile is set
	t.Setenv("CODEDOCK_PROFILE", "")
	t.Setenv("CODEDOCK_SERVER_URL", "https://server-env.example.com/")
	t.Setenv("CODEDOCK_TOKEN", "tok-env")
	url, tok, err = Resolve("", "", "")
	if err != nil || url != "https://server-env.example.com" || tok != "tok-env" {
		t.Fatalf("env override resolve = (%q, %q, %v)", url, tok, err)
	}

	// 7. Complete flag pair overrides everything
	url, tok, err = Resolve("nonexistent", "https://flag.example.com/", "tok-flag")
	if err != nil || url != "https://flag.example.com" || tok != "tok-flag" {
		t.Fatalf("flag override resolve = (%q, %q, %v)", url, tok, err)
	}

	// 8. Missing explicit profile fails when profile lookup is required
	t.Setenv("CODEDOCK_SERVER_URL", "")
	t.Setenv("CODEDOCK_URL", "")
	t.Setenv("CODEDOCK_TOKEN", "")
	if _, _, err := Resolve("does-not-exist", "", ""); err == nil {
		t.Fatal("expected error for missing explicit profile")
	}

	// 8. Missing credentials without config fails clearly
	t.Setenv("CODEDOCK_PROFILE", "")
	t.Setenv("CODEDOCK_CONFIG", filepath.Join(tmp, "empty.json"))
	if _, _, err := Resolve("", "", ""); err == nil {
		t.Fatal("expected error when unauthenticated")
	}
}
