package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type postgresAttentionRepository struct {
	queries *store.Queries
}

func NewAttentionRepository(db *sql.DB) AttentionRepository {
	return &postgresAttentionRepository{queries: store.New(db)}
}

func mapAttentionIssue(row store.AttentionIssue) *AttentionIssue {
	return &AttentionIssue{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		Kind:           row.Kind,
		Subject:        row.Subject,
		ProjectID:      row.ProjectID,
		ServiceID:      row.ServiceID,
		Severity:       AttentionSeverity(row.Severity),
		Status:         AttentionStatus(row.Status),
		Title:          row.Title,
		Detail:         row.Detail,
		Remediation:    row.Remediation,
		Action:         row.Action,
		ActionParams:   row.ActionParams,
		Occurrences:    int(row.Occurrences),
		FirstSeen:      row.FirstSeen.UTC().Format(time.RFC3339Nano),
		LastSeen:       row.LastSeen.UTC().Format(time.RFC3339Nano),
		UpdatedAt:      row.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (r *postgresAttentionRepository) Upsert(ctx context.Context, issue *AttentionIssue) error {
	err := r.queries.UpsertAttentionIssue(ctx, store.UpsertAttentionIssueParams{
		ID:             issue.ID,
		OrganizationID: issue.OrganizationID,
		Kind:           issue.Kind,
		Subject:        issue.Subject,
		ProjectID:      issue.ProjectID,
		ServiceID:      issue.ServiceID,
		Severity:       string(issue.Severity),
		Title:          issue.Title,
		Detail:         issue.Detail,
		Remediation:    issue.Remediation,
		Action:         issue.Action,
		ActionParams:   issue.ActionParams,
	})
	if err != nil {
		return fmt.Errorf("upsert attention issue: %w", err)
	}
	return nil
}

func (r *postgresAttentionRepository) Get(ctx context.Context, id string) (*AttentionIssue, error) {
	row, err := r.queries.GetAttentionIssueByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan attention issue: %w", err)
	}
	return mapAttentionIssue(row), nil
}

func (r *postgresAttentionRepository) List(ctx context.Context, orgID, status string, limit int) ([]*AttentionIssue, error) {
	rows, err := r.queries.ListAttentionIssues(ctx, store.ListAttentionIssuesParams{
		OrganizationID: orgID,
		Column2:        status,
		Limit:          int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list attention issues: %w", err)
	}
	issues := make([]*AttentionIssue, 0, len(rows))
	for _, row := range rows {
		issues = append(issues, mapAttentionIssue(row))
	}
	return issues, nil
}

func (r *postgresAttentionRepository) CountOpen(ctx context.Context, orgID string) (int, error) {
	count, err := r.queries.CountOpenAttentionIssues(ctx, orgID)
	if err != nil {
		return 0, fmt.Errorf("count open issues: %w", err)
	}
	return int(count), nil
}

func (r *postgresAttentionRepository) SetStatus(ctx context.Context, id, orgID string, status AttentionStatus) error {
	affected, err := r.queries.SetAttentionIssueStatus(ctx, store.SetAttentionIssueStatusParams{
		ID:             id,
		OrganizationID: orgID,
		Status:         string(status),
	})
	if err != nil {
		return fmt.Errorf("set issue status: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("attention issue not found")
	}
	return nil
}

func (r *postgresAttentionRepository) ResolveMissing(ctx context.Context, orgID string, live []string) error {
	if len(live) == 0 {
		return r.queries.ResolveAllOpenAttentionIssues(ctx, orgID)
	}
	return r.queries.ResolveMissingAttentionIssues(ctx, store.ResolveMissingAttentionIssuesParams{
		OrganizationID: orgID,
		Column2:        live,
	})
}

func (r *postgresAttentionRepository) AppendDetail(ctx context.Context, id, line string) error {
	err := r.queries.AppendAttentionIssueDetail(ctx, store.AppendAttentionIssueDetailParams{
		ID:      id,
		Column2: line,
	})
	if err != nil {
		return fmt.Errorf("append issue detail: %w", err)
	}
	return nil
}

func (r *postgresAttentionRepository) ClearResolved(ctx context.Context, orgID string) (int64, error) {
	deleted, err := r.queries.ClearResolvedAttentionIssues(ctx, orgID)
	if err != nil {
		return 0, fmt.Errorf("clear resolved attention issues: %w", err)
	}
	return deleted, nil
}
