package projects

import "errors"

var (
	ErrProjectIDRequired       = errors.New("project id is required")
	ErrProjectNotFound         = errors.New("project not found")
	ErrOrganizationIDRequired  = errors.New("organization id is required")
	ErrTokenInvalid            = errors.New("valid token with projectId and name required")
	ErrInvalidTokenScope       = errors.New("invalid project token scope")
	ErrInvalidMemberEmail      = errors.New("valid member email is required")
	ErrInvalidMemberPermission = errors.New("invalid member permission")
	ErrMemberNotFound          = errors.New("project member not found")
	ErrInvalidRollbackSettings = errors.New("invalid rollback settings")
	ErrEnvironmentNameRequired = errors.New("project id and environment name required")
	ErrEnvironmentIDRequired   = errors.New("environment id is required")
	ErrServiceIDRequired       = errors.New("service id is required")
	ErrVariableIDRequired      = errors.New("variable id is required")
	ErrOrgRepoNotInitialized   = errors.New("organization repository is not initialized")
)
