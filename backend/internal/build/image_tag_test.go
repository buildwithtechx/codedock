package build

import "testing"

func TestBuildImageTag(t *testing.T) {
	tests := []struct {
		name string
		opts BuildOptions
		want string
	}{
		{
			name: "explicit image tag wins",
			opts: BuildOptions{ProjectID: "proj-1", ServiceID: "svc-1", ImageTag: "custom/app:v2"},
			want: "custom/app:v2",
		},
		{
			name: "uses service id to prevent project collisions",
			opts: BuildOptions{ProjectID: "Proj-1", ServiceID: "Svc-ABC"},
			want: "codedock-app-svc-abc:latest",
		},
		{
			name: "falls back to project id when service id missing",
			opts: BuildOptions{ProjectID: "Proj-1"},
			want: "codedock-app-proj-1:latest",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := buildImageTag(tc.opts); got != tc.want {
				t.Fatalf("buildImageTag() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStaticWrapperImageTag(t *testing.T) {
	if got := staticWrapperImageTag("codedock-app-svc-1:latest"); got != "codedock-app-svc-1-static:latest" {
		t.Fatalf("staticWrapperImageTag() = %q, want %q", got, "codedock-app-svc-1-static:latest")
	}
	if got := staticWrapperImageTag("codedock-app-svc-1"); got != "codedock-app-svc-1-static:latest" {
		t.Fatalf("staticWrapperImageTag() = %q, want %q", got, "codedock-app-svc-1-static:latest")
	}
}
