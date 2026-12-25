package canvas

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"codedock/backend/internal/store"
)

var canvasBindingPattern = regexp.MustCompile(`\$\{([a-zA-Z0-9_-]+)\.([a-zA-Z0-9_]+)\}`)

func anyToStrings(items []interface{}) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		switch v := item.(type) {
		case string:
			out = append(out, v)
		case []byte:
			out = append(out, string(v))
		default:
			out = append(out, fmt.Sprint(v))
		}
	}
	return out
}

func topologyRevision(ctx context.Context, q *store.Queries, environment string) (string, error) {
	raw, err := q.ListTopologyRevisionEntries(ctx, environment)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(anyToStrings(raw))
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func (r *CanvasRepo) projectTopology(ctx context.Context, canvas *EnvironmentCanvas) error {
	canvas.Nodes = []CanvasNode{}
	canvas.Edges = []CanvasEdge{}
	names := map[string]string{}
	for i, app := range canvas.Apps {
		id := "app-" + app.ID
		names[app.Name] = id
		names[app.ID] = id
		names[strings.ToLower(strings.ReplaceAll(app.Name, "_", "-"))] = id
		canvas.Nodes = append(canvas.Nodes, CanvasNode{ID: id, Type: "appService", Data: map[string]any{"name": app.Name, "status": app.Status, "serviceId": app.ID}, Pos: CanvasPosition{X: 100 + float64(i)*240, Y: 50}})
	}
	for i, database := range canvas.Databases {
		id := "db-" + database.ID
		names[database.Name] = id
		names[database.ID] = id
		names[strings.ToLower(strings.ReplaceAll(database.Name, "_", "-"))] = id
		canvas.Nodes = append(canvas.Nodes, CanvasNode{ID: id, Type: "database", Data: map[string]any{"name": database.Name, "status": database.Status, "engine": database.Engine, "databaseId": database.ID}, Pos: CanvasPosition{X: 100 + float64(i)*240, Y: 240}})
	}
	for i, record := range canvas.ClusterDatabases {
		id := "clusterdb-" + record.ID
		names[record.Spec.Name] = id
		names[record.ID] = id
		names[strings.ToLower(strings.ReplaceAll(record.Spec.Name, "_", "-"))] = id
		canvas.Nodes = append(canvas.Nodes, CanvasNode{ID: id, Type: "clusterDatabase", Data: map[string]any{"name": record.Spec.Name, "status": record.Status, "engine": record.Spec.Engine, "clusterDatabaseId": record.ID, "clusterId": record.ClusterID}, Pos: CanvasPosition{X: 100 + float64(i)*240, Y: 380}})
	}
	dependencies, err := r.q.ListTopologyDependenciesByEnvironment(ctx, canvas.Environment.ID)
	if err != nil {
		return err
	}
	for _, dependency := range dependencies {
		canvas.Edges = append(canvas.Edges, CanvasEdge{ID: "dependency:" + dependency.Source + ":" + dependency.Target, Source: dependency.Source, Target: dependency.Target, Kind: "dependency", Label: "depends on"})
	}
	variables, err := r.q.ListTopologyEnvVarsByEnvironment(ctx, canvas.Environment.ID)
	if err != nil {
		return err
	}
	for _, variable := range variables {
		value := ""
		if r.vault != nil {
			if dec, err := r.vault.Decrypt(variable.EncryptedValue); err == nil {
				value = dec
			}
		}
		for index, match := range canvasBindingPattern.FindAllStringSubmatch(value, -1) {
			if source := names[match[1]]; source != "" {
				canvas.Edges = append(canvas.Edges, CanvasEdge{ID: fmt.Sprintf("binding:%s:%d", variable.ID, index), Source: source, Target: "app-" + variable.ServiceID.String, Kind: "binding", Label: variable.Key + " ← " + match[2]})
			}
		}
	}
	domains, err := r.q.ListTopologyDomainsByEnvironment(ctx, canvas.Environment.ID)
	if err != nil {
		return err
	}
	for i, domain := range domains {
		id := "domain-" + domain.ID
		canvas.Nodes = append(canvas.Nodes, CanvasNode{ID: id, Type: "default", Data: map[string]any{"label": domain.Hostname, "name": domain.Hostname, "serviceId": domain.ServiceID.String}, Pos: CanvasPosition{X: 100 + float64(i)*240, Y: -140}})
		canvas.Edges = append(canvas.Edges, CanvasEdge{ID: "routing:" + domain.ID, Source: id, Target: "app-" + domain.ServiceID.String, Kind: "routing", Label: "routes to"})
	}
	if err := r.projectStacks(ctx, canvas); err != nil {
		return err
	}
	revision, err := topologyRevision(ctx, r.q, canvas.Environment.ID)
	canvas.Revision = revision
	return err
}

func (r *CanvasRepo) ApplyTopology(ctx context.Context, environment string, request TopologyApplyRequest) error {
	tx, err := r.db.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	qtx := r.q.WithTx(tx)
	revision, err := topologyRevision(ctx, qtx, environment)
	if err != nil {
		return err
	}
	if request.Revision != revision {
		return fmt.Errorf("topology changed since review; reload before applying")
	}
	rawNodes, err := qtx.ListTopologyNodesByEnvironment(ctx, environment)
	if err != nil {
		return err
	}
	valid := map[string]bool{}
	for _, node := range anyToStrings(rawNodes) {
		valid[node] = true
	}
	if err := validateDependencies(request.Dependencies, valid); err != nil {
		return err
	}
	if err := qtx.DeleteTopologyDependenciesByEnvironment(ctx, environment); err != nil {
		return err
	}
	for _, edge := range request.Dependencies {
		if err := qtx.CreateTopologyDependency(ctx, store.CreateTopologyDependencyParams{
			EnvironmentID: environment,
			Source:        edge.Source,
			Target:        edge.Target,
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func validateDependencies(edges []CanvasEdge, nodes map[string]bool) error {
	if len(edges) > 500 {
		return fmt.Errorf("too many dependencies")
	}
	graph := map[string][]string{}
	seen := map[string]bool{}
	for _, edge := range edges {
		if edge.Kind != "dependency" || !nodes[edge.Source] || !nodes[edge.Target] || !strings.HasPrefix(edge.Target, "app-") {
			return fmt.Errorf("dependencies must connect resources in this environment to an application")
		}
		key := edge.Source + ":" + edge.Target
		if seen[key] {
			return fmt.Errorf("duplicate dependency")
		}
		seen[key] = true
		graph[edge.Source] = append(graph[edge.Source], edge.Target)
	}
	active, visited := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(node string) error {
		if active[node] {
			return fmt.Errorf("dependency cycle detected")
		}
		if visited[node] {
			return nil
		}
		active[node] = true
		for _, target := range graph[node] {
			if err := visit(target); err != nil {
				return err
			}
		}
		active[node], visited[node] = false, true
		return nil
	}
	for node := range graph {
		if err := visit(node); err != nil {
			return err
		}
	}
	return nil
}
