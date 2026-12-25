package utils

import (
	"strings"
	"testing"
)

func TestRedactSecretsPreservesNonSecrets(t *testing.T) {
	env := map[string]string{
		"API_TOKEN":    "tok_live_abc123",
		"DB_PASSWORD":  "supersecretpw",
		"NODE_ENV":     "production",
		"PORT":         "8080",
		"PUBLIC_HOST":  "10.0.0.5",
		"CUSTOM_VALUE": "classified99",
	}
	isSecret := map[string]bool{"CUSTOM_VALUE": true}
	raw := "env=production host=10.0.0.5 port=8080 token=tok_live_abc123 pw=supersecretpw custom=classified99"
	got := RedactSecrets(raw, env, isSecret)

	for _, hidden := range []string{"tok_live_abc123", "supersecretpw", "classified99"} {
		if strings.Contains(got, hidden) {
			t.Fatalf("expected %q to be redacted, got: %s", hidden, got)
		}
	}
	for _, visible := range []string{"production", "10.0.0.5", "8080"} {
		if !strings.Contains(got, visible) {
			t.Fatalf("expected non-secret %q to remain visible, got: %s", visible, got)
		}
	}
}
