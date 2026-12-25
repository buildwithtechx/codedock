package environments

import "errors"

var (
	ErrEnvironmentNotFound = errors.New("environment not found")
	ErrInvalidEnvironment  = errors.New("valid environment with projectId and name required")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
)
