package projects

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var allowedProjectTokenScopes = map[string]struct{}{
	"deployments:read":    {},
	"deployments:trigger": {},
	"deploy:manage":       {},
	"logs:read":           {},
	"domains:read":        {},
	"domains:write":       {},
	"domains:delete":      {},
	"domain:manage":       {},
}

func validateProjectTokenScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		return nil, nil
	}
	cleaned := make([]string, 0, len(scopes))
	seen := make(map[string]struct{}, len(scopes))
	for _, raw := range scopes {
		scope := strings.TrimSpace(raw)
		if scope == "" {
			continue
		}
		if _, ok := allowedProjectTokenScopes[scope]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrInvalidTokenScope, scope)
		}
		if _, dup := seen[scope]; dup {
			continue
		}
		seen[scope] = struct{}{}
		cleaned = append(cleaned, scope)
	}
	return cleaned, nil
}

type ProjectSettingsService struct {
	repo ProjectSettingsRepository
}

func NewProjectSettingsService(r ProjectSettingsRepository) *ProjectSettingsService {
	return &ProjectSettingsService{
		repo: r,
	}
}

func (s *ProjectSettingsService) CreateToken(ctx context.Context, t *ProjectToken) (*ProjectToken, string, error) {
	if t == nil || t.ProjectID == "" || t.Name == "" {
		return nil, "", ErrTokenInvalid
	}
	scopes, err := validateProjectTokenScopes(t.Scopes)
	if err != nil {
		return nil, "", err
	}
	t.Scopes = scopes
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	t.CreatedAt = time.Now().UTC()

	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, "", fmt.Errorf("generate token bytes: %w", err)
	}
	rawSecret := hex.EncodeToString(randomBytes)
	fullToken := fmt.Sprintf(ProjectTokenPrefixTemplate, rawSecret)
	if len(fullToken) >= 16 {
		t.TokenPrefix = fullToken[:16]
	} else {
		t.TokenPrefix = fullToken
	}

	err = s.repo.CreateToken(ctx, t, fullToken)
	if err != nil {
		return nil, "", err
	}
	return t, fullToken, nil
}

func (s *ProjectSettingsService) GetTokenByHash(ctx context.Context, tokenHash string) (*ProjectToken, error) {
	return s.repo.GetTokenByHash(ctx, tokenHash)
}

func (s *ProjectSettingsService) UpdateTokenLastUsed(ctx context.Context, id string) error {
	return s.repo.UpdateTokenLastUsed(ctx, id)
}

func (s *ProjectSettingsService) ListTokens(ctx context.Context, projectID string) ([]*ProjectToken, error) {
	if projectID == "" {
		return nil, ErrProjectIDRequired
	}
	return s.repo.ListTokensByProject(ctx, projectID)
}

func (s *ProjectSettingsService) DeleteToken(ctx context.Context, id, projectID string) error {
	if id == "" || projectID == "" {
		return ErrProjectIDRequired
	}
	return s.repo.DeleteToken(ctx, id, projectID)
}

func (s *ProjectSettingsService) ListMembers(ctx context.Context, projectID string) ([]*ProjectMember, error) {
	if projectID == "" {
		return nil, ErrProjectIDRequired
	}
	return s.repo.ListMembers(ctx, projectID)
}

func (s *ProjectSettingsService) AddMember(ctx context.Context, projectID, email, permission string) (*ProjectMember, error) {
	if projectID == "" {
		return nil, ErrProjectIDRequired
	}
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") {
		return nil, ErrInvalidMemberEmail
	}
	perm := strings.ToLower(strings.TrimSpace(permission))
	if perm == "" {
		perm = string(MemberPermissionMember)
	}
	switch perm {
	case string(MemberPermissionOwner), string(MemberPermissionAdmin), string(MemberPermissionMember):
	default:
		return nil, ErrInvalidMemberPermission
	}
	return s.repo.AddMember(ctx, projectID, normalizedEmail, perm)
}

func (s *ProjectSettingsService) RemoveMember(ctx context.Context, projectID, memberID string) error {
	if projectID == "" || memberID == "" {
		return ErrProjectIDRequired
	}
	return s.repo.RemoveMember(ctx, projectID, memberID)
}
