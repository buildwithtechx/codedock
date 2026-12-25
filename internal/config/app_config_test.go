package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAppConfig_ValidWithFloatCPU(t *testing.T) {
	raw := `{
		"$schema": "https://codedock.run/schema/codedock.json",
		"name": "web",
		"build": { "builder": "railpack", "context": "." },
		"deploy": { "port": 3000, "healthcheck": "/health", "replicas": 2 },
		"resources": { "cpu": 0.5, "memory": "512Mi" },
		"domains": ["app.example.com"],
		"volumes": [{ "name": "data", "mount": "/app/data" }],
		"roles": [{ "name": "worker", "startCommand": "node worker.js", "replicas": 1 }]
	}`
	cfg, err := ParseAppConfig([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "web" || *cfg.Deploy.Port != 3000 || *cfg.Deploy.Replicas != 2 || *cfg.Resources.CPU != 0.5 {
		t.Fatalf("parsed config mismatch: %+v", cfg)
	}
}

func TestParseAppConfig_RejectsFloatInIntegerFields(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"float port", `{"deploy": {"port": 3000.5}}`},
		{"float replicas", `{"deploy": {"replicas": 1.2}}`},
		{"exponent replicas", `{"deploy": {"replicas": 1e1}}`},
		{"float role replicas", `{"roles": [{"name": "worker", "replicas": 2.0}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseAppConfig([]byte(tc.raw)); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestParseAppConfig_RejectsUnknownFieldsAndBadValues(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"unknown field", `{"bogus": true}`, "unknown field"},
		{"bad builder", `{"build": {"builder": "bazel"}}`, "unsupported build.builder"},
		{"port out of range", `{"deploy": {"port": 70000}}`, "between 1 and 65535"},
		{"zero cpu", `{"resources": {"cpu": 0}}`, "positive number"},
		{"relative volume mount", `{"volumes": [{"name": "data", "mount": "data"}]}`, "absolute mount path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseAppConfig([]byte(tc.raw))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestLoadAppConfig(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadAppConfig(dir); !errors.Is(err, ErrAppConfigNotFound) {
		t.Fatalf("expected ErrAppConfigNotFound, got %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, AppConfigFileName), []byte(`{"name":"api"}`), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	cfg, err := LoadAppConfig(dir)
	if err != nil || cfg.Name != "api" {
		t.Fatalf("expected api config, got cfg=%+v err=%v", cfg, err)
	}
}
