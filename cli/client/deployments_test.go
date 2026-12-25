package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListDeploymentsAndGetDeploymentLogsEnvelopes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/services/svc-1/deployments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"items":[{"id":"dep-1","status":"ready","branch":"main"}],"total":1}}`))
	})
	mux.HandleFunc("/api/services/svc-2/deployments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":[{"id":"dep-2","status":"active"}]}`))
	})
	mux.HandleFunc("/api/deployments/dep-1/logs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"deploymentId":"dep-1","buildLogs":"step 1 ok\nstep 2 ok"}}`))
	})
	mux.HandleFunc("/api/deployments/dep-2/logs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":"raw log text"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := NewClient(srv.URL, "tok")

	deps, err := c.ListDeployments("svc-1")
	if err != nil || len(deps) != 1 || deps[0].ID != "dep-1" {
		t.Fatalf("paged ListDeployments = (%+v, %v)", deps, err)
	}
	deps2, err := c.ListDeployments("svc-2")
	if err != nil || len(deps2) != 1 || deps2[0].ID != "dep-2" {
		t.Fatalf("array ListDeployments = (%+v, %v)", deps2, err)
	}
	logs, err := c.GetDeploymentLogs("dep-1")
	if err != nil || logs != "step 1 ok\nstep 2 ok" {
		t.Fatalf("object GetDeploymentLogs = (%q, %v)", logs, err)
	}
	logs2, err := c.GetDeploymentLogs("dep-2")
	if err != nil || logs2 != "raw log text" {
		t.Fatalf("string GetDeploymentLogs = (%q, %v)", logs2, err)
	}
}
