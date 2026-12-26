package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// DefaultProfileName is the profile used when no profile is explicitly selected.
const DefaultProfileName = "default"

// Profile holds authentication and server settings for a single Codedock instance.
type Profile struct {
	ServerURL string `json:"serverUrl"`
	Token     string `json:"token"`
	Email     string `json:"email,omitempty"`
}

// Config stores named CLI profiles and mirrors the active profile at the top level
// for backward compatibility with older single-profile configurations.
type Config struct {
	CurrentProfile string             `json:"currentProfile,omitempty"`
	Profiles       map[string]Profile `json:"profiles,omitempty"`
	ServerURL      string             `json:"serverUrl,omitempty"` // mirrored from active profile for backward compat
	Token          string             `json:"token,omitempty"`
	Email          string             `json:"email,omitempty"`
}

// GetConfigPath returns the path where configuration is saved.
// If CODEDOCK_CONFIG is set, its value is used verbatim.
// Otherwise it returns filepath.Join(os.UserConfigDir(), "codedock", "config.json").
func GetConfigPath() (string, error) {
	if override := strings.TrimSpace(os.Getenv("CODEDOCK_CONFIG")); override != "" {
		return override, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to determine user config directory: %w", err)
	}
	return filepath.Join(configDir, "codedock", "config.json"), nil
}

func legacyConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codedock", "config.json"), nil
}

// Load reads configuration from GetConfigPath().
// When CODEDOCK_CONFIG is not set and the XDG config file does not exist,
// Load falls back to reading the legacy ~/.codedock/config.json file (read-only).
func Load() (*Config, error) {
	path, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Only fall back to legacy path when CODEDOCK_CONFIG is not overriding the path.
		if strings.TrimSpace(os.Getenv("CODEDOCK_CONFIG")) == "" {
			if legacyPath, lerr := legacyConfigPath(); lerr == nil && legacyPath != path {
				if legacyData, rerr := os.ReadFile(legacyPath); rerr == nil {
					return parseConfig(legacyData)
				} else if !os.IsNotExist(rerr) {
					return nil, fmt.Errorf("failed to read legacy config file: %w", rerr)
				}
			}
		}
		return &Config{}, nil
	}

	return parseConfig(data)
}

func parseConfig(data []byte) (*Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	cfg.mirrorActiveProfile()
	return &cfg, nil
}

// Save writes cfg atomically to GetConfigPath() with 0700 directory and 0600 file permissions.
func Save(cfg *Config) error {
	if cfg == nil {
		cfg = &Config{}
	}
	cfg.mirrorActiveProfile()

	path, err := GetConfigPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	if strings.TrimSpace(os.Getenv("CODEDOCK_CONFIG")) == "" {
		if err := os.Chmod(dir, 0700); err != nil {
			return fmt.Errorf("failed to set config directory permissions: %w", err)
		}
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp config file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(0600); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to set config file permissions: %w", err)
	}
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to write temp config file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp config file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to replace config file: %w", err)
	}
	cleanup = false
	return nil
}

// ActiveProfileName returns the active profile name, defaulting to "default".
func (c *Config) ActiveProfileName() string {
	if c == nil || strings.TrimSpace(c.CurrentProfile) == "" {
		return DefaultProfileName
	}
	return strings.TrimSpace(c.CurrentProfile)
}

// GetProfile returns the named profile (or the active profile if name is empty).
// For backward compatibility with legacy single-profile configs, top-level fields
// are exposed as the active profile when no Profiles map entry exists.
func (c *Config) GetProfile(name string) (Profile, bool) {
	if c == nil {
		return Profile{}, false
	}
	target := strings.TrimSpace(name)
	if target == "" {
		target = c.ActiveProfileName()
	}
	if p, ok := c.Profiles[target]; ok {
		return p, true
	}
	if target == c.ActiveProfileName() && (c.ServerURL != "" || c.Token != "" || c.Email != "") && len(c.Profiles) == 0 {
		return Profile{
			ServerURL: c.ServerURL,
			Token:     c.Token,
			Email:     c.Email,
		}, true
	}
	return Profile{}, false
}

// SetProfile creates or updates a named profile and keeps top-level compatibility fields synced.
func (c *Config) SetProfile(name string, p Profile) {
	target := strings.TrimSpace(name)
	if target == "" {
		target = DefaultProfileName
	}
	p.ServerURL = strings.TrimSuffix(strings.TrimSpace(p.ServerURL), "/")
	p.Token = strings.TrimSpace(p.Token)
	p.Email = strings.TrimSpace(p.Email)

	hasLegacy := len(c.Profiles) == 0 && (c.ServerURL != "" || c.Token != "" || c.Email != "")
	if c.Profiles == nil {
		c.Profiles = make(map[string]Profile)
	}
	if hasLegacy {
		legacyName := c.ActiveProfileName()
		if legacyName != target {
			c.Profiles[legacyName] = Profile{
				ServerURL: strings.TrimSuffix(strings.TrimSpace(c.ServerURL), "/"),
				Token:     strings.TrimSpace(c.Token),
				Email:     strings.TrimSpace(c.Email),
			}
			c.CurrentProfile = legacyName
		}
	}

	c.Profiles[target] = p
	if strings.TrimSpace(c.CurrentProfile) == "" {
		c.CurrentProfile = target
	}
	c.mirrorActiveProfile()
}

// UseProfile switches the active profile to name. It returns an error if the profile does not exist.
func (c *Config) UseProfile(name string) error {
	target := strings.TrimSpace(name)
	if target == "" {
		return fmt.Errorf("profile name cannot be empty")
	}
	p, ok := c.GetProfile(target)
	if !ok {
		return fmt.Errorf("profile %q not found", target)
	}
	if c.Profiles == nil {
		c.Profiles = make(map[string]Profile)
	}
	if _, exists := c.Profiles[target]; !exists {
		c.Profiles[target] = p
	}
	c.CurrentProfile = target
	c.mirrorActiveProfile()
	return nil
}

// DeleteProfile removes the named profile. If it was active, the active profile
// switches to "default" (if present) or the first remaining profile alphabetically.
func (c *Config) DeleteProfile(name string) error {
	target := strings.TrimSpace(name)
	if target == "" {
		return fmt.Errorf("profile name cannot be empty")
	}
	if _, ok := c.GetProfile(target); !ok {
		return fmt.Errorf("profile %q not found", target)
	}

	wasActive := c.ActiveProfileName() == target
	if len(c.Profiles) == 0 {
		c.CurrentProfile = ""
		c.ServerURL = ""
		c.Token = ""
		c.Email = ""
		return nil
	}

	delete(c.Profiles, target)
	if len(c.Profiles) == 0 {
		c.Profiles = nil
		c.CurrentProfile = ""
		c.ServerURL = ""
		c.Token = ""
		c.Email = ""
		return nil
	}

	if wasActive {
		if _, ok := c.Profiles[DefaultProfileName]; ok {
			c.CurrentProfile = DefaultProfileName
		} else {
			names := make([]string, 0, len(c.Profiles))
			for n := range c.Profiles {
				names = append(names, n)
			}
			slices.Sort(names)
			c.CurrentProfile = names[0]
		}
	}
	c.mirrorActiveProfile()
	return nil
}

// ProfileNames returns all profile names sorted alphabetically.
func (c *Config) ProfileNames() []string {
	if c == nil {
		return nil
	}
	if len(c.Profiles) == 0 {
		if c.ServerURL != "" || c.Token != "" || c.Email != "" {
			return []string{c.ActiveProfileName()}
		}
		return nil
	}
	names := make([]string, 0, len(c.Profiles))
	for n := range c.Profiles {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

func (c *Config) mirrorActiveProfile() {
	if c == nil || len(c.Profiles) == 0 {
		return
	}
	if p, ok := c.Profiles[c.ActiveProfileName()]; ok {
		c.ServerURL = p.ServerURL
		c.Token = p.Token
		c.Email = p.Email
	}
}

// ResolveServerURL returns the server URL from the flag or env vars (CODEDOCK_SERVER_URL, fallback CODEDOCK_URL).
func ResolveServerURL(flagValue string) string {
	for _, v := range []string{flagValue, os.Getenv("CODEDOCK_SERVER_URL"), os.Getenv("CODEDOCK_URL")} {
		if trimmed := strings.TrimSuffix(strings.TrimSpace(v), "/"); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// Resolve determines the effective server URL and auth token using the precedence:
// flags > env (CODEDOCK_SERVER_URL, fallback CODEDOCK_URL; CODEDOCK_TOKEN) >
// selected profile (profileFlag > CODEDOCK_PROFILE > CurrentProfile > "default").
func Resolve(profileFlag, serverFlag, tokenFlag string) (serverURL, token string, err error) {
	explicitProfile := strings.TrimSpace(profileFlag)
	if explicitProfile == "" {
		explicitProfile = strings.TrimSpace(os.Getenv("CODEDOCK_PROFILE"))
	}

	flagServer := strings.TrimSuffix(strings.TrimSpace(serverFlag), "/")
	flagToken := strings.TrimSpace(tokenFlag)
	if flagServer != "" && flagToken != "" {
		return flagServer, flagToken, nil
	}

	if explicitProfile != "" {
		if (flagServer != "") != (flagToken != "") {
			return "", "", fmt.Errorf("cannot override only one of --server or --token when using --profile %q; provide both or neither", explicitProfile)
		}
		cfg, err := Load()
		if err != nil {
			return "", "", err
		}
		prof, ok := cfg.GetProfile(explicitProfile)
		if !ok {
			return "", "", fmt.Errorf("profile %q not found", explicitProfile)
		}
		serverURL = strings.TrimSuffix(strings.TrimSpace(prof.ServerURL), "/")
		token = strings.TrimSpace(prof.Token)
		if serverURL == "" || token == "" {
			return "", "", fmt.Errorf("profile %q is missing serverUrl or token", explicitProfile)
		}
		return serverURL, token, nil
	}

	serverURL = ResolveServerURL(serverFlag)
	token = flagToken
	if token == "" {
		token = strings.TrimSpace(os.Getenv("CODEDOCK_TOKEN"))
	}

	if serverURL != "" && token != "" {
		return serverURL, token, nil
	}

	cfg, err := Load()
	if err != nil {
		return "", "", err
	}

	prof, _ := cfg.GetProfile(cfg.ActiveProfileName())

	if serverURL == "" {
		serverURL = strings.TrimSuffix(strings.TrimSpace(prof.ServerURL), "/")
	}
	if token == "" {
		token = strings.TrimSpace(prof.Token)
	}

	if serverURL == "" || token == "" {
		return "", "", fmt.Errorf("not authenticated: run 'codedock login', or provide --server/--token or CODEDOCK_SERVER_URL/CODEDOCK_TOKEN")
	}

	return serverURL, token, nil
}
