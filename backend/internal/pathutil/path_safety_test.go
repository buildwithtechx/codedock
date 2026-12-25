package pathutil

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestConfinePath(t *testing.T) {
	base := t.TempDir()

	got, err := ConfinePath(base, "releases/v1/app.tar.gz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(base, "releases", "v1", "app.tar.gz")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	bad := []string{
		"../secret",
		"releases/../../secret",
		"/etc/passwd",
		"\\windows\\system32",
		"a\x00b",
	}
	for _, rel := range bad {
		if _, err := ConfinePath(base, rel); !errors.Is(err, ErrPathEscape) {
			t.Errorf("ConfinePath(%q) expected ErrPathEscape, got %v", rel, err)
		}
	}
}
