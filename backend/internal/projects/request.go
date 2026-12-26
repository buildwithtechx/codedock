package projects

import "time"

type CreateProjectRequest struct {
	ID             string `json:"id,omitempty"`
	Name           string `json:"name"`
	Description    string `json:"description,omitempty"`
	GitProvider    string `json:"gitProvider,omitempty"`
	GitOwner       string `json:"gitOwner,omitempty"`
	GitRepo        string `json:"gitRepo,omitempty"`
	GitBranch      string `json:"gitBranch,omitempty"`
	GitURL         string `json:"gitUrl,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	ServerID       string `json:"serverId,omitempty"`
	IsApp          bool   `json:"isApp,omitempty"`
	AppTemplateID  string `json:"appTemplateId,omitempty"`
}

type UpdateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateTokenRequest struct {
	Name          string     `json:"name"`
	Role          string     `json:"role"`
	EnvironmentID string     `json:"environmentId,omitempty"`
	Scopes        []string   `json:"scopes,omitempty"`
	IPAllowlist   []string   `json:"ipAllowlist,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt"`
}

type AddMemberRequest struct {
	Email      string `json:"email"`
	Permission string `json:"permission,omitempty"`
	Role       string `json:"role,omitempty"`
}
