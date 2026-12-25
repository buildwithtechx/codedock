package environments

import "context"

// EnvironmentRepository persists project environments (production, staging, preview).
type EnvironmentRepository interface {
	Get(ctx context.Context, id string) (*EnvironmentConfig, error)
	ListByProject(ctx context.Context, projectID string) ([]EnvironmentConfig, error)
	Create(ctx context.Context, env *EnvironmentConfig) error
	Delete(ctx context.Context, id string) error
}

// ProjectVarRepository accesses encrypted project-scoped environment variables.
type ProjectVarRepository interface {
	GetVars(ctx context.Context, projectID string) (map[string]string, error)
	SetVar(ctx context.Context, projectID, key, value string) error
}
