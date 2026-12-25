package audit

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"codedock/backend/internal/store"
)

type AuditLogRepo struct {
	db      *sql.DB
	queries *store.Queries
}

func NewAuditLogRepo(db *sql.DB) *AuditLogRepo {
	if db == nil {
		return &AuditLogRepo{}
	}
	return &AuditLogRepo{db: db, queries: store.New(db)}
}

func (r *AuditLogRepo) Create(ctx context.Context, log *AuditLog) error {
	err := r.queries.CreateAuditLog(ctx, store.CreateAuditLogParams{
		ID:        log.ID,
		UserID:    log.UserID,
		Action:    log.Action,
		Resource:  log.Resource,
		Details:   log.Details,
		IpAddress: log.IPAddress,
	})
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	return nil
}

func (r *AuditLogRepo) List(ctx context.Context, limit, offset int) ([]AuditLog, error) {
	return r.ListFiltered(ctx, AuditLogFilter{}, limit, offset)
}

func escapeLikePrefix(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func containsLikePattern(s string) string {
	return "%" + escapeLikePrefix(strings.TrimSpace(s)) + "%"
}

func auditLogFilterClause(filter AuditLogFilter) (string, []any) {
	conditions := []string{}
	args := []any{}
	if len(filter.Prefixes) > 0 {
		likes := make([]string, 0, len(filter.Prefixes))
		for _, prefix := range filter.Prefixes {
			args = append(args, escapeLikePrefix(prefix)+"%")
			likes = append(likes, fmt.Sprintf("audit_logs.action ILIKE $%d", len(args)))
		}
		conditions = append(conditions, "("+strings.Join(likes, " OR ")+")")
	}
	if q := strings.TrimSpace(filter.Q); q != "" {
		args = append(args, containsLikePattern(q))
		n := len(args)
		conditions = append(conditions, fmt.Sprintf(`(audit_logs.action ILIKE $%d OR audit_logs.resource ILIKE $%d OR COALESCE(u.name, '') ILIKE $%d OR COALESCE(u.email, '') ILIKE $%d)`, n, n, n, n))
	}
	if len(filter.QResourceIDs) > 0 {
		marks := make([]string, 0, len(filter.QResourceIDs))
		for _, id := range filter.QResourceIDs {
			args = append(args, id)
			marks = append(marks, fmt.Sprintf("$%d", len(args)))
		}
		conditions = append(conditions, "audit_logs.resource IN ("+strings.Join(marks, ", ")+")")
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (r *AuditLogRepo) ListFiltered(ctx context.Context, filter AuditLogFilter, limit, offset int) ([]AuditLog, error) {
	where, args := auditLogFilterClause(filter)
	query := `
		SELECT audit_logs.id, audit_logs.user_id, audit_logs.action, audit_logs.resource, audit_logs.details, audit_logs.ip_address, audit_logs.created_at,
		       COALESCE(u.name, ''), COALESCE(u.email, '')
		FROM audit_logs
		LEFT JOIN users u ON audit_logs.user_id = u.id
	` + where
	query += fmt.Sprintf(" ORDER BY audit_logs.created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list audit logs: %w", err)
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var log AuditLog
		var details, ipAddress sql.NullString
		var userName, userEmail string
		if err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &details, &ipAddress, &log.CreatedAt, &userName, &userEmail); err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}
		if details.Valid {
			log.Details = details.String
		}
		if ipAddress.Valid {
			log.IPAddress = ipAddress.String
		}
		log.ActorName = userName
		log.ActorEmail = userEmail
		if log.UserID == "system" {
			log.ActorName = "System"
		}
		log.Actor = &AuditActor{
			ID:    log.UserID,
			Name:  log.ActorName,
			Email: log.ActorEmail,
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	resolveResourceNames(ctx, r.queries, logs)
	return logs, nil
}

func (r *AuditLogRepo) Facets(ctx context.Context, filter AuditLogFilter) (map[string]int, int, error) {
	caseParts := []string{}
	for _, category := range AuditCategories() {
		prefixes := CategoryPrefixes(category.ID)
		if len(prefixes) == 0 {
			continue
		}
		likes := make([]string, 0, len(prefixes))
		for _, prefix := range prefixes {
			likes = append(likes, fmt.Sprintf("audit_logs.action ILIKE '%s%%'", strings.ReplaceAll(escapeLikePrefix(prefix), "'", "''")))
		}
		caseParts = append(caseParts, fmt.Sprintf("WHEN %s THEN '%s'", strings.Join(likes, " OR "), category.ID))
	}
	where, args := auditLogFilterClause(filter)
	query := fmt.Sprintf(`SELECT CASE %s ELSE 'system' END AS category, COUNT(*) FROM audit_logs LEFT JOIN users u ON audit_logs.user_id = u.id%s GROUP BY 1`, strings.Join(caseParts, " "), where)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to load audit facets: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{}
	total := 0
	for rows.Next() {
		var category string
		var count int
		if err := rows.Scan(&category, &count); err != nil {
			return nil, 0, fmt.Errorf("failed to scan audit facet: %w", err)
		}
		counts[category] = count
		total += count
	}
	return counts, total, nil
}

func (r *AuditLogRepo) ListActors(ctx context.Context) ([]AuditActor, error) {
	rows, err := r.queries.ListAuditActors(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load audit actors: %w", err)
	}
	actors := make([]AuditActor, 0, len(rows))
	for _, row := range rows {
		actors = append(actors, AuditActor{
			ID:    row.ID,
			Name:  row.Name,
			Email: row.Email,
		})
	}
	return actors, nil
}

func (r *AuditLogRepo) GetSettings(ctx context.Context, orgID string) (*AuditSettings, error) {
	row, err := r.queries.GetAuditSettings(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return &AuditSettings{
			OrganizationID: orgID,
			Enabled:        true,
			RetentionDays:  DefaultRetentionDays,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get audit settings: %w", err)
	}
	return &AuditSettings{
		OrganizationID: row.OrganizationID,
		Enabled:        row.Enabled,
		RetentionDays:  int(row.RetentionDays),
		UpdatedAt:      row.UpdatedAt.String(),
	}, nil
}

var ErrInvalidRetentionDays = errors.New("retention days invalid")

func (r *AuditLogRepo) UpdateSettings(ctx context.Context, settings *AuditSettings) error {
	if settings.RetentionDays < 0 || settings.RetentionDays > math.MaxInt32 {
		return fmt.Errorf("%w: must be between 1 and %d", ErrInvalidRetentionDays, math.MaxInt32)
	}
	if settings.RetentionDays == 0 {
		existing, err := r.GetSettings(ctx, settings.OrganizationID)
		if err != nil {
			return err
		}
		settings.RetentionDays = existing.RetentionDays
	}
	err := r.queries.UpsertAuditSettings(ctx, store.UpsertAuditSettingsParams{
		OrganizationID: settings.OrganizationID,
		Enabled:        settings.Enabled,
		RetentionDays:  int32(settings.RetentionDays),
	})
	if err != nil {
		return fmt.Errorf("failed to update audit settings: %w", err)
	}
	return nil
}
