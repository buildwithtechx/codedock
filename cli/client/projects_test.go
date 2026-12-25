package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListProjectsHandlesPaginatedAndArrayEnvelopes(t *testing.T) {
	t.Run("paginated records envelope", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/projects" || r.Method != http.MethodGet {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "success",
				"data": map[string]any{
					"records": []map[string]any{
						{"id": "p1", "name": "alpha"},
					},
					"total": 1,
					"page":  1,
				},
			})
		}))
		defer srv.Close()

		got, err := NewClient(srv.URL, "tok").ListProjects()
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ID != "p1" || got[0].Name != "alpha" {
			t.Fatalf("unexpected projects: %+v", got)
		}
	})

	t.Run("plain array envelope", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "success",
				"data":   []map[string]any{{"id": "p2", "name": "beta"}},
			})
		}))
		defer srv.Close()

		got, err := NewClient(srv.URL, "tok").ListProjects()
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ID != "p2" {
			t.Fatalf("unexpected projects: %+v", got)
		}
	})
}
