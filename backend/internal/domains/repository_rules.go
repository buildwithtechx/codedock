package domains

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type postgresRouteRuleRepository struct {
	db      *sql.DB
	queries *store.Queries
}

func NewRouteRuleRepository(db *sql.DB) RouteRuleRepository {
	return &postgresRouteRuleRepository{
		db:      db,
		queries: store.New(db),
	}
}

func mapRouteRule(row store.RouteRule) *RouteRule {
	return &RouteRule{
		ID:        row.ID,
		ServiceID: row.ServiceID,
		Name:      row.Name,
		Enabled:   row.Enabled == 1,
		RuleType:  RouteRuleType(row.RuleType),
		SpecJSON:  row.SpecJson,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *postgresRouteRuleRepository) Create(ctx context.Context, rule *RouteRule) error {
	if rule.ID == "" {
		rule.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	rule.CreatedAt = now
	rule.UpdatedAt = now
	err := r.queries.CreateRouteRule(ctx, store.CreateRouteRuleParams{
		ID:        rule.ID,
		ServiceID: rule.ServiceID,
		Name:      rule.Name,
		Enabled:   int32(boolToInt(rule.Enabled)),
		RuleType:  string(rule.RuleType),
		SpecJson:  rule.SpecJSON,
		CreatedAt: rule.CreatedAt,
		UpdatedAt: rule.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("create route rule: %w", err)
	}
	return nil
}

func (r *postgresRouteRuleRepository) GetByID(ctx context.Context, id string) (*RouteRule, error) {
	row, err := r.queries.GetRouteRuleByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRouteRuleNotFound
		}
		return nil, fmt.Errorf("scan route rule: %w", err)
	}
	return mapRouteRule(row), nil
}

func (r *postgresRouteRuleRepository) ListByService(ctx context.Context, serviceID string) ([]*RouteRule, error) {
	rows, err := r.queries.ListRouteRulesByService(ctx, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list route rules: %w", err)
	}
	rules := make([]*RouteRule, 0, len(rows))
	for _, row := range rows {
		rules = append(rules, mapRouteRule(row))
	}
	return rules, nil
}

func (r *postgresRouteRuleRepository) Update(ctx context.Context, id string, name *string, enabled *bool, specJSON *string) error {
	now := time.Now().UTC()
	updates := []string{"updated_at = $1"}
	args := []any{now}

	if name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", len(args)+1))
		args = append(args, *name)
	}
	if enabled != nil {
		updates = append(updates, fmt.Sprintf("enabled = $%d", len(args)+1))
		args = append(args, boolToInt(*enabled))
	}
	if specJSON != nil {
		updates = append(updates, fmt.Sprintf("spec_json = $%d", len(args)+1))
		args = append(args, *specJSON)
	}

	if len(updates) == 1 {
		return nil
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE route_rules SET %s WHERE id = $%d", strings.Join(updates, ", "), len(args))
	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update route rule: %w", err)
	}
	return nil
}

func (r *postgresRouteRuleRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteRouteRule(ctx, id)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
