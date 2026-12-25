package domains

import (
	"testing"
	"time"
)

func TestRouteProtectionPolicyAndTokens(t *testing.T) {
	password := "SecretPassword123!"
	policy, err := CreatePolicy(password, 3600)
	if err != nil {
		t.Fatalf("failed to create policy: %v", err)
	}
	if !VerifyPassword(password, policy) {
		t.Fatal("expected password verification to succeed")
	}
	if VerifyPassword("WrongPassword123!", policy) {
		t.Fatal("expected wrong password to fail")
	}

	hostname := "app.example.com"
	expires := time.Now().Unix() + 500
	token := SignSessionToken(policy, hostname, expires)
	if !VerifySessionToken(policy, hostname, token) {
		t.Fatal("session token should be valid")
	}
	if VerifySessionToken(policy, "other.example.com", token) {
		t.Fatal("session token should fail on mismatched hostname")
	}

	path := "/dashboard"
	csrf := SignCSRFToken(policy, hostname, path, expires)
	if !VerifyCSRFToken(policy, hostname, path, csrf) {
		t.Fatal("csrf token should be valid")
	}
	if VerifyCSRFToken(policy, hostname, "/settings", csrf) {
		t.Fatal("csrf token should fail on mismatched path")
	}
}
