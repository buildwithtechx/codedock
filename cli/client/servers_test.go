package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func stubServer(t *testing.T, handler http.HandlerFunc) (*Client, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	return NewClient(server.URL, "test-token"), server.Close
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func TestListServers(t *testing.T) {
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/servers" || r.Method != http.MethodGet {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": []Server{{ID: "srv-1", Name: "primary"}}})
	})
	defer done()

	servers, err := client.ListServers()
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 1 || servers[0].ID != "srv-1" || servers[0].Name != "primary" {
		t.Fatalf("unexpected servers: %+v", servers)
	}
}

func TestGetServer(t *testing.T) {
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/servers/srv-1" || r.Method != http.MethodGet {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": Server{ID: "srv-1", Name: "primary"}})
	})
	defer done()

	server, err := client.GetServer("srv-1")
	if err != nil {
		t.Fatal(err)
	}
	if server.ID != "srv-1" || server.Name != "primary" {
		t.Fatalf("unexpected server: %+v", server)
	}
}

func TestCreateServer(t *testing.T) {
	var received CreateServerRequest
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/servers" || r.Method != http.MethodPost {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"data": Server{ID: "srv-2", Name: received.Name}})
	})
	defer done()

	server, err := client.CreateServer(&CreateServerRequest{Name: "edge", IPAddress: "10.0.0.2"})
	if err != nil {
		t.Fatal(err)
	}
	if server.ID != "srv-2" || received.IPAddress != "10.0.0.2" {
		t.Fatalf("unexpected create roundtrip: %+v %+v", server, received)
	}
}

func TestDeleteServer(t *testing.T) {
	var deleted string
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/servers/srv-9" || r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		deleted = "srv-9"
		w.WriteHeader(http.StatusNoContent)
	})
	defer done()

	if err := client.DeleteServer("srv-9"); err != nil {
		t.Fatal(err)
	}
	if deleted != "srv-9" {
		t.Fatal("expected delete request")
	}
}

func TestUpdateServer(t *testing.T) {
	var received UpdateServerRequest
	budget := int64(24 * 1024 * 1024 * 1024)
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/servers/srv-update" || r.Method != http.MethodPatch {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": Server{
			ID:                    "srv-update",
			BuildCacheBudgetBytes: received.BuildCacheBudgetBytes,
		}})
	})
	defer done()

	server, err := client.UpdateServer("srv-update", &UpdateServerRequest{
		BuildCacheBudgetBytes: &budget,
	})
	if err != nil {
		t.Fatal(err)
	}
	if server.ID != "srv-update" || server.BuildCacheBudgetBytes == nil || *server.BuildCacheBudgetBytes != budget {
		t.Fatalf("unexpected update roundtrip: %+v", server)
	}
}

func TestServerNetworkSettings(t *testing.T) {
	var patched UpdateServerNetworkSettingsRequest
	internet := true
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/servers/srv-1/network-settings" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"data": ServerNetworkSettings{
				InternetAccess: &internet,
				Egress:         []string{"api.example.com"},
				Revision:       "abc",
			}})
		case http.MethodPatch:
			if err := json.NewDecoder(r.Body).Decode(&patched); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": ServerNetworkSettings{
				InternetAccess: &patched.InternetAccess,
				Egress:         patched.Egress,
			}})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	defer done()

	current, err := client.GetServerNetworkSettings("srv-1")
	if err != nil {
		t.Fatal(err)
	}
	if current.InternetAccess == nil || !*current.InternetAccess || current.Revision != "abc" {
		t.Fatalf("unexpected settings: %+v", current)
	}

	off := false
	updated, err := client.UpdateServerNetworkSettings("srv-1", &UpdateServerNetworkSettingsRequest{
		InternetAccess:         off,
		ExpectedInternetAccess: true,
		Egress:                 []string{"api.example.com"},
		ExpectedRevision:       "abc",
		Confirm:                true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if patched.ExpectedRevision != "abc" || !patched.Confirm || patched.InternetAccess {
		t.Fatalf("unexpected patch payload: %+v", patched)
	}
	if updated.InternetAccess == nil || *updated.InternetAccess {
		t.Fatalf("expected disabled internet, got %+v", updated)
	}
	if len(updated.Egress) != 1 || updated.Egress[0] != "api.example.com" {
		t.Fatalf("unexpected egress: %+v", updated.Egress)
	}
}

func TestServersSurfaceErrors(t *testing.T) {
	client, done := stubServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"message": "bad token"})
	})
	defer done()

	if _, err := client.ListServers(); err == nil {
		t.Error("expected list error")
	}
	if _, err := client.CreateServer(&CreateServerRequest{Name: "x"}); err == nil {
		t.Error("expected create error")
	}
	if err := client.DeleteServer("srv-1"); err == nil {
		t.Error("expected delete error")
	}
}
