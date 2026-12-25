package commands

import "testing"

func TestShortID(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "short", in: "abc", want: "abc"},
		{name: "exact", in: "12345678", want: "12345678"},
		{name: "long", in: "12345678-90ab-cdef", want: "12345678"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := shortID(tc.in); got != tc.want {
				t.Fatalf("shortID(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseConfigBool(t *testing.T) {
	got, err := parseConfigBool("telemetry", "true")
	if err != nil || !got {
		t.Fatalf("expected true, nil; got %v, %v", got, err)
	}
	got, err = parseConfigBool("telemetry", "false")
	if err != nil || got {
		t.Fatalf("expected false, nil; got %v, %v", got, err)
	}
	for _, invalid := range []string{"", "yes", "1", "TRUE", "False", "0"} {
		if _, err := parseConfigBool("telemetry", invalid); err == nil {
			t.Fatalf("expected error for invalid bool %q", invalid)
		}
	}
}

func TestResolveAppName(t *testing.T) {
	tests := []struct {
		name     string
		gitURL   string
		imageRef string
		dirName  string
		want     string
	}{
		{name: "dir wins", gitURL: "https://github.com/org/repo.git", imageRef: "nginx:latest", dirName: "local-app", want: "local-app"},
		{name: "git repo", gitURL: "https://github.com/org/my-repo.git", want: "my-repo"},
		{name: "image only", imageRef: "nginx:latest", want: "nginx"},
		{name: "registry image", imageRef: "ghcr.io/org/web-app:1.2.3", want: "web-app"},
		{name: "digest image", imageRef: "registry:5000/org/api@sha256:deadbeef", want: "api"},
		{name: "all empty fallback", want: "app"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveAppName(tc.gitURL, tc.imageRef, tc.dirName); got != tc.want {
				t.Fatalf("resolveAppName(%q, %q, %q) = %q, want %q", tc.gitURL, tc.imageRef, tc.dirName, got, tc.want)
			}
		})
	}
}
