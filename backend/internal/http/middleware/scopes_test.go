package middleware

import "testing"

func TestHasMatchingScope(t *testing.T) {
	if !hasMatchingScope([]string{"domain:manage"}, "domains:delete") {
		t.Fatal("expected domain:manage to satisfy domains:delete")
	}
	if !hasMatchingScope([]string{"domain:manage"}, "domains:write") {
		t.Fatal("expected domain:manage to satisfy domains:write")
	}
	if !hasMatchingScope([]string{"domain:manage"}, "domains:read") {
		t.Fatal("expected domain:manage to satisfy domains:read")
	}
	if !hasMatchingScope([]string{"deploy:manage"}, "deployments:trigger") {
		t.Fatal("expected deploy:manage to satisfy deployments:trigger")
	}
	if !hasMatchingScope([]string{"deploy:manage"}, "deployments:read") {
		t.Fatal("expected deploy:manage to satisfy deployments:read")
	}
	if hasMatchingScope([]string{"*"}, "server:write") {
		t.Fatal("wildcard must not satisfy instance scopes")
	}
	if hasMatchingScope([]string{"admin"}, "backup:write") {
		t.Fatal("admin string must not satisfy instance scopes")
	}
}
