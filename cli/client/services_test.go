package client

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCreateService_PathAndValidation(t *testing.T) {
	var gotMethod, gotPath, gotAuth string
	var gotBody AppService

	c, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"data": &AppService{
				ID:            "svc-1",
				EnvironmentID: gotBody.EnvironmentID,
				Name:          gotBody.Name,
			},
		})
	})
	defer done()

	if _, err := c.CreateService(nil); err == nil {
		t.Fatal("expected error for nil service")
	}
	if _, err := c.CreateService(&AppService{Name: "no-env"}); err == nil {
		t.Fatal("expected error for empty environmentId")
	}
	if _, err := c.CreateService(&AppService{Name: "ws-env", EnvironmentID: "   "}); err == nil {
		t.Fatal("expected error for whitespace environmentId")
	}

	created, err := c.CreateService(&AppService{
		ProjectID:     "proj-1",
		EnvironmentID: "env-42",
		Name:          "web",
	})
	if err != nil {
		t.Fatalf("CreateService failed: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("got method %q, want %q", gotMethod, http.MethodPost)
	}
	if gotPath != "/api/environments/env-42/services" {
		t.Fatalf("got path %q, want %q", gotPath, "/api/environments/env-42/services")
	}
	if gotAuth != "Bearer test-token" {
		t.Fatalf("got auth header %q, want Bearer test-token", gotAuth)
	}
	if created.ID != "svc-1" || gotBody.Name != "web" {
		t.Fatalf("unexpected roundtrip: created=%+v body=%+v", created, gotBody)
	}
}
