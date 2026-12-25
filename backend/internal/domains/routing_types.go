package domains

import (
	"context"
	"errors"
	"time"
)

type RouteRuleType string

const (
	RouteRuleTypeRateLimit   RouteRuleType = "rate_limit"
	RouteRuleTypeIPAllowlist RouteRuleType = "ip_allowlist"
	RouteRuleTypeIPBlocklist RouteRuleType = "ip_blocklist"
	RouteRuleTypeHeaders     RouteRuleType = "headers"
)

const (
	RouteAuthCookieName = "codedock_route_session"
	DefaultSessionSec   = 86400
	MinPasswordLen      = 12
	MaxPasswordLen      = 256
	PBKDF2Iterations    = 600000
)

const (
	RouteProtectionStatusApplied = "applied"
	RouteProtectionStatusPending = "pending"
	RouteProtectionStatusFailed  = "failed"
)

const (
	ActionProtect = "protect"
	ActionRevoke  = "revoke"
	ActionRetry   = "retry"
	ActionUnlock  = "unlock"
)

var (
	ErrRouteRuleNotFound  = errors.New("route rule not found")
	ErrProtectionNotFound = errors.New("route protection not found")
	ErrInvalidRouteRule   = errors.New("invalid route rule")
)

type RouteProtection struct {
	ID              string    `json:"id" db:"id"`
	ProjectID       string    `json:"projectId" db:"project_id"`
	Hostname        string    `json:"hostname" db:"hostname"`
	Enabled         bool      `json:"enabled" db:"enabled"`
	Secret          *string   `json:"-" db:"secret"`
	Revision        string    `json:"revision" db:"revision"`
	AppliedRevision *string   `json:"appliedRevision,omitempty" db:"applied_revision"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
}

type RouteProtectionPolicy struct {
	Version        string `json:"version"`
	Salt           string `json:"salt"`
	Verifier       string `json:"verifier"`
	SigningKey     string `json:"signingKey"`
	Iterations     int    `json:"iterations"`
	SessionSeconds int    `json:"sessionSeconds"`
}

type RouteProtectionStatus struct {
	Hostname string `json:"hostname"`
	Enabled  bool   `json:"enabled"`
	Status   string `json:"status"`
}

type RouteProtectionDraft struct {
	Hostname string `json:"hostname"`
	Action   string `json:"action"`
	Password string `json:"password"`
}

type RouteRule struct {
	ID        string        `json:"id" db:"id"`
	ServiceID string        `json:"serviceId" db:"service_id"`
	Name      string        `json:"name" db:"name"`
	Enabled   bool          `json:"enabled" db:"enabled"`
	RuleType  RouteRuleType `json:"ruleType" db:"rule_type"`
	SpecJSON  string        `json:"-" db:"spec_json"`
	CreatedAt time.Time     `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time     `json:"updatedAt" db:"updated_at"`
}

type RateLimitSpec struct {
	Average int    `json:"average"`
	Burst   int    `json:"burst"`
	Period  string `json:"period"`
}

type IPListSpec struct {
	CIDRs []string `json:"cidrs"`
}

type HeadersSpec struct {
	Set    map[string]string `json:"set,omitempty"`
	Remove []string          `json:"remove,omitempty"`
}

type RouteProtectionInput struct {
	Hostname string `json:"hostname"`
	Action   string `json:"action"`
	Password string `json:"password,omitempty"`
}

type CreateRouteRuleRequest struct {
	Name     string        `json:"name"`
	RuleType RouteRuleType `json:"ruleType"`
	Spec     any           `json:"spec"`
	Enabled  *bool         `json:"enabled,omitempty"`
}

type UpdateRouteRuleRequest struct {
	Name     *string        `json:"name,omitempty"`
	Enabled  *bool          `json:"enabled,omitempty"`
	Spec     any            `json:"spec,omitempty"`
	RuleType *RouteRuleType `json:"ruleType,omitempty"`
}

type EdgeLoginRequest struct {
	Password string `json:"password" form:"password"`
	Host     string `json:"host,omitempty" form:"host"`
	Path     string `json:"path,omitempty" form:"path"`
}

type RouteRuleResponse struct {
	ID        string        `json:"id"`
	ServiceID string        `json:"serviceId"`
	Name      string        `json:"name"`
	Enabled   bool          `json:"enabled"`
	RuleType  RouteRuleType `json:"ruleType"`
	Spec      any           `json:"spec"`
	CreatedAt string        `json:"createdAt"`
	UpdatedAt string        `json:"updatedAt"`
}

type RouteRuleListResponse struct {
	Rules []*RouteRuleResponse `json:"rules"`
}

type RouteProtectionListResponse struct {
	Status []RouteProtectionStatus `json:"status"`
}

type EdgeAuthResponse struct {
	Authenticated bool   `json:"authenticated"`
	Hostname      string `json:"hostname,omitempty"`
	Message       string `json:"message,omitempty"`
}

type RouteProtectionRepository interface {
	ListByProject(ctx context.Context, projectID string) ([]RouteProtection, error)
	Get(ctx context.Context, projectID, hostname string) (*RouteProtection, error)
	GetByHostname(ctx context.Context, hostname string) (*RouteProtection, error)
	Save(ctx context.Context, rp *RouteProtection) error
	MarkApplied(ctx context.Context, projectID, hostname, revision string) error
	Delete(ctx context.Context, projectID, hostname string) error
}

type RouteRuleRepository interface {
	Create(ctx context.Context, rule *RouteRule) error
	GetByID(ctx context.Context, id string) (*RouteRule, error)
	ListByService(ctx context.Context, serviceID string) ([]*RouteRule, error)
	Update(ctx context.Context, id string, name *string, enabled *bool, specJSON *string) error
	Delete(ctx context.Context, id string) error
}
