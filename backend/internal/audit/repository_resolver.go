package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"regexp"
	"strings"

	"codedock/backend/internal/store"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func IsUUID(s string) bool {
	return uuidPattern.MatchString(strings.TrimSpace(s))
}

type resourceMeta struct {
	name         string
	resourceType string
}

func extractNameFromDetails(details string) (string, string) {
	d := strings.TrimSpace(details)
	if d == "" || !strings.HasPrefix(d, "{") {
		return "", ""
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(d), &m); err != nil {
		return "", ""
	}
	for _, key := range []string{"name", "appName", "projectName", "title", "domain", "hostname", "serverName", "slug"} {
		if val, ok := m[key]; ok {
			if s, ok := val.(string); ok && strings.TrimSpace(s) != "" && !IsUUID(s) {
				resType := ""
				if t, ok := m["type"].(string); ok {
					resType = t
				} else if t, ok := m["resourceType"].(string); ok {
					resType = t
				}
				return strings.TrimSpace(s), resType
			}
		}
	}
	for _, subKey := range []string{"after", "before"} {
		if sub, ok := m[subKey].(map[string]any); ok {
			for _, key := range []string{"name", "appName", "projectName", "title", "domain", "hostname", "serverName", "slug"} {
				if val, ok := sub[key]; ok {
					if s, ok := val.(string); ok && strings.TrimSpace(s) != "" && !IsUUID(s) {
						return strings.TrimSpace(s), ""
					}
				}
			}
		}
	}
	return "", ""
}

func resolveResourceNames(ctx context.Context, queries *store.Queries, logs []AuditLog) {
	if len(logs) == 0 {
		return
	}
	unresolvedUUIDs := make(map[string]struct{})
	for i := range logs {
		if logs[i].ResourceName == "" && logs[i].Details != "" {
			name, resType := extractNameFromDetails(logs[i].Details)
			if name != "" {
				logs[i].ResourceName = name
			}
			if resType != "" && logs[i].ResourceType == "" {
				logs[i].ResourceType = resType
			}
		}
		if logs[i].ResourceName == "" && logs[i].Resource != "" {
			if !IsUUID(logs[i].Resource) {
				logs[i].ResourceName = logs[i].Resource
			} else {
				unresolvedUUIDs[logs[i].Resource] = struct{}{}
			}
		}
	}

	if len(unresolvedUUIDs) == 0 || queries == nil {
		return
	}

	ids := make([]string, 0, len(unresolvedUUIDs))
	for id := range unresolvedUUIDs {
		ids = append(ids, id)
	}

	rows, err := queries.ResolveAuditResourceNames(ctx, ids)
	if err != nil {
		return
	}

	resolvedMap := make(map[string]resourceMeta, len(rows))
	for _, row := range rows {
		if row.Name != "" {
			resolvedMap[row.ID] = resourceMeta{name: row.Name, resourceType: row.Type}
		}
	}

	for i := range logs {
		if logs[i].ResourceName == "" {
			if info, ok := resolvedMap[logs[i].Resource]; ok {
				logs[i].ResourceName = info.name
				if logs[i].ResourceType == "" {
					logs[i].ResourceType = info.resourceType
				}
			}
		}
	}
}

type sqlQuerySearcher struct {
	queries *store.Queries
	search  func(context.Context, *store.Queries, string, int32) ([]string, error)
}

func (s *sqlQuerySearcher) SearchIDsByName(ctx context.Context, term string, limit int) ([]string, error) {
	if s.queries == nil || strings.TrimSpace(term) == "" {
		return nil, nil
	}
	pattern := "%" + strings.ToLower(strings.TrimSpace(term)) + "%"
	return s.search(ctx, s.queries, pattern, int32(limit))
}

func NewSQLAuditResourceSearcher(db *sql.DB) AuditResourceSearcher {
	var queries *store.Queries
	if db != nil {
		queries = store.New(db)
	}
	return NewAuditResourceSearcher(
		&sqlQuerySearcher{queries: queries, search: func(ctx context.Context, q *store.Queries, p string, l int32) ([]string, error) {
			return q.SearchAuditProjectIDsByName(ctx, store.SearchAuditProjectIDsByNameParams{Name: p, Limit: l})
		}},
		&sqlQuerySearcher{queries: queries, search: func(ctx context.Context, q *store.Queries, p string, l int32) ([]string, error) {
			return q.SearchAuditServerIDsByName(ctx, store.SearchAuditServerIDsByNameParams{Name: p, Limit: l})
		}},
		&sqlQuerySearcher{queries: queries, search: func(ctx context.Context, q *store.Queries, p string, l int32) ([]string, error) {
			return q.SearchAuditDatabaseIDsByName(ctx, store.SearchAuditDatabaseIDsByNameParams{Name: p, Limit: l})
		}},
		&sqlQuerySearcher{queries: queries, search: func(ctx context.Context, q *store.Queries, p string, l int32) ([]string, error) {
			return q.SearchAuditAppServiceIDsByName(ctx, store.SearchAuditAppServiceIDsByNameParams{Name: p, Limit: l})
		}},
	)
}
