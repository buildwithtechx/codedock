package users

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
)

func (r *UserRepo) GetUserTOTPSecret(ctx context.Context, userID string) (string, []string, error) {
	row, err := r.queries.GetUserTOTPSecret(ctx, userID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get totp secret: %w", err)
	}
	var codes []string
	if row.RecoveryCodes != "" {
		for _, part := range strings.Split(row.RecoveryCodes, ",") {
			if part = strings.TrimSpace(part); part != "" {
				codes = append(codes, part)
			}
		}
	}
	return row.TotpSecret, codes, nil
}

func (r *UserRepo) FindFoundingAdmin(ctx context.Context) (*User, error) {
	row, err := r.queries.FindFoundingAdmin(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &User{
		ID:            row.ID,
		Name:          row.Name,
		Email:         row.Email,
		PasswordHash:  row.PasswordHash,
		Role:          UserRole(row.Role),
		PlanType:      row.PlanType,
		EmailVerified: row.EmailVerified,
		TOTPEnabled:   row.TotpEnabled,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}, nil
}

func (r *UserRepo) GetAppearance(ctx context.Context, userID string) (*AppearancePreferences, error) {
	raw, err := r.queries.GetUserAppearance(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return &AppearancePreferences{
			ActiveTheme: "default",
			Mode:        "dark",
		}, nil
	}
	var pref AppearancePreferences
	if err := json.Unmarshal([]byte(raw.String), &pref); err != nil {
		return nil, fmt.Errorf("decode appearance preferences: %w", err)
	}
	return &pref, nil
}

func (r *UserRepo) SetAppearance(ctx context.Context, userID string, pref *AppearancePreferences) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var val sql.NullString
	if pref != nil {
		data, err := json.Marshal(pref)
		if err != nil {
			return fmt.Errorf("encode appearance preferences: %w", err)
		}
		val = sql.NullString{String: string(data), Valid: true}
	}

	affected, err := r.queries.SetUserAppearance(ctx, store.SetUserAppearanceParams{
		Appearance: val,
		ID:         userID,
	})
	if err != nil {
		return fmt.Errorf("update appearance: %w", err)
	}
	if affected == 0 {
		return utils.NewNotFoundError("User", userID)
	}
	return nil
}

func (r *UserRepo) GetPATByHash(ctx context.Context, hash string) (*PersonalAccessToken, error) {
	row, err := r.queries.GetPersonalAccessTokenByHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("Personal access token", "")
	}
	if err != nil {
		return nil, fmt.Errorf("load personal token: %w", err)
	}
	return &PersonalAccessToken{
		ID:              row.ID,
		UserID:          row.UserID,
		Name:            row.Name,
		TokenHash:       row.TokenHash,
		Prefix:          row.Prefix,
		AccessLevel:     row.AccessLevel,
		ProjectScope:    row.ProjectScope,
		AllowedProjects: fromNullStringPtr(row.AllowedProjects),
		ExpiresAt:       fromNullTimePtr(row.ExpiresAt),
		CreatedAt:       row.CreatedAt,
	}, nil
}

type PersonalTokenResources struct {
	queries *store.Queries
}

func NewPersonalTokenResources(db *sql.DB) *PersonalTokenResources {
	return &PersonalTokenResources{queries: store.New(db)}
}

func (r *PersonalTokenResources) ProjectForResource(ctx context.Context, kind, id string) (string, error) {
	var (
		project string
		err     error
	)
	switch kind {
	case "operations", "backup-operations":
		project, err = r.queries.GetProjectIDByOperationID(ctx, id)
	case "stacks":
		project, err = r.queries.GetProjectIDByComposeStackID(ctx, id)
	case "projects":
		project, err = r.queries.GetProjectIDByID(ctx, id)
	case "apps", "services":
		project, err = r.queries.GetProjectIDByServiceID(ctx, id)
	case "environments":
		project, err = r.queries.GetProjectIDByEnvironmentID(ctx, id)
	case "databases":
		project, err = r.queries.GetProjectIDByDatabaseID(ctx, id)
	case "deployments":
		project, err = r.queries.GetProjectIDByDeploymentID(ctx, id)
	case "domains":
		project, err = r.queries.GetProjectIDByDomainID(ctx, id)
	case "volumes":
		project, err = r.queries.GetProjectIDByServiceVolumeID(ctx, id)
	case "route-rules":
		project, err = r.queries.GetProjectIDByRouteRuleID(ctx, id)
	case "scheduled-tasks":
		project, err = r.queries.GetProjectIDByScheduledTaskID(ctx, id)
	case "log-drains":
		project, err = r.queries.GetProjectIDByLogDrainID(ctx, id)
	case "webhooks":
		project, err = r.queries.GetProjectIDByServiceWebhookID(ctx, id)
	case "registries":
		var projectID sql.NullString
		projectID, err = r.queries.GetProjectIDByRegistryID(ctx, id)
		project = projectID.String
	case "variables":
		project, err = r.queries.GetProjectIDByEnvVarID(ctx, id)
	case "backups":
		project, err = r.queries.GetProjectIDByBackupConfigID(ctx, id)
	case "backup-records":
		project, err = r.queries.GetProjectIDByBackupRecordID(ctx, id)
	default:
		return "", errors.New("resource is not project scoped")
	}
	if err != nil {
		return "", fmt.Errorf("resolve token project: %w", err)
	}
	return project, nil
}
