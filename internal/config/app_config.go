package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// AppConfigFileName is the canonical project-root manifest filename.
const AppConfigFileName = "codedock.json"

// ErrAppConfigNotFound is returned when codedock.json is absent from a directory.
var ErrAppConfigNotFound = errors.New("codedock.json not found")

// AppConfig describes a declarative project manifest stored in codedock.json.
type AppConfig struct {
	Schema    string            `json:"$schema,omitempty"`
	Name      string            `json:"name,omitempty"`
	Build     *BuildConfig      `json:"build,omitempty"`
	Deploy    *DeployConfig     `json:"deploy,omitempty"`
	Resources *ResourceConfig   `json:"resources,omitempty"`
	Domains   []string          `json:"domains,omitempty"`
	Volumes   []VolumeConfig    `json:"volumes,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	Roles     []RoleConfig      `json:"roles,omitempty"`
}

// BuildConfig configures how source code is turned into a container image.
type BuildConfig struct {
	Builder    string `json:"builder,omitempty"`
	Dockerfile string `json:"dockerfile,omitempty"`
	Context    string `json:"context,omitempty"`
	Command    string `json:"command,omitempty"`
	Target     string `json:"target,omitempty"`
}

// DeployConfig configures runtime exposure, health checks, and scaling.
type DeployConfig struct {
	Port             *StrictInt `json:"port,omitempty"`
	Healthcheck      string     `json:"healthcheck,omitempty"`
	Replicas         *StrictInt `json:"replicas,omitempty"`
	StartCommand     string     `json:"startCommand,omitempty"`
	PreDeployCommand string     `json:"preDeployCommand,omitempty"`
}

// ResourceConfig sets CPU and memory limits. CPU allows fractional cores.
type ResourceConfig struct {
	CPU    *float64 `json:"cpu,omitempty"`
	Memory string   `json:"memory,omitempty"`
}

// VolumeConfig mounts a named persistent volume into the container.
type VolumeConfig struct {
	Name  string `json:"name"`
	Mount string `json:"mount"`
}

// RoleConfig declares an optional workload role inside the same repository.
type RoleConfig struct {
	Name         string     `json:"name"`
	StartCommand string     `json:"startCommand,omitempty"`
	Replicas     *StrictInt `json:"replicas,omitempty"`
}

// StrictInt unmarshals JSON integers and rejects fractional values (e.g. 1.5).
type StrictInt int

// UnmarshalJSON ensures integer fields never silently accept floats.
func (s *StrictInt) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		return errors.New("integer value cannot be empty or null")
	}
	if strings.ContainsAny(raw, ".eE") {
		return fmt.Errorf("expected integer without fraction or exponent, got %s", raw)
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fmt.Errorf("expected integer, got %s", raw)
	}
	if v > math.MaxInt32 || v < math.MinInt32 {
		return fmt.Errorf("integer out of range: %s", raw)
	}
	*s = StrictInt(v)
	return nil
}

// LoadAppConfig reads and validates codedock.json inside dir.
func LoadAppConfig(dir string) (*AppConfig, error) {
	path := filepath.Join(dir, AppConfigFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrAppConfigNotFound
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return ParseAppConfig(data)
}

// ParseAppConfig strictly decodes and validates a codedock.json payload.
func ParseAppConfig(data []byte) (*AppConfig, error) {
	var cfg AppConfig
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", AppConfigFileName, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate checks semantic constraints across all sections of AppConfig.
func (c *AppConfig) Validate() error {
	if c.Build != nil && c.Build.Builder != "" {
		switch strings.ToLower(c.Build.Builder) {
		case "dockerfile", "railpack", "nixpacks", "buildpacks", "static":
		default:
			return fmt.Errorf("unsupported build.builder: %q", c.Build.Builder)
		}
	}
	if c.Deploy != nil {
		if c.Deploy.Port != nil && (*c.Deploy.Port < 1 || *c.Deploy.Port > 65535) {
			return fmt.Errorf("deploy.port must be between 1 and 65535, got %d", *c.Deploy.Port)
		}
		if c.Deploy.Replicas != nil && *c.Deploy.Replicas < 1 {
			return fmt.Errorf("deploy.replicas must be >= 1, got %d", *c.Deploy.Replicas)
		}
	}
	if c.Resources != nil && c.Resources.CPU != nil && (*c.Resources.CPU <= 0 || math.IsNaN(*c.Resources.CPU) || math.IsInf(*c.Resources.CPU, 0)) {
		return fmt.Errorf("resources.cpu must be a positive number, got %v", *c.Resources.CPU)
	}
	for i, vol := range c.Volumes {
		if strings.TrimSpace(vol.Name) == "" || !strings.HasPrefix(vol.Mount, "/") {
			return fmt.Errorf("volumes[%d] requires a non-empty name and absolute mount path", i)
		}
	}
	for i, role := range c.Roles {
		if strings.TrimSpace(role.Name) == "" {
			return fmt.Errorf("roles[%d].name cannot be empty", i)
		}
		if role.Replicas != nil && *role.Replicas < 1 {
			return fmt.Errorf("roles[%d].replicas must be >= 1, got %d", i, *role.Replicas)
		}
	}
	return nil
}
