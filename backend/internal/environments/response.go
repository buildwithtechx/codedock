package environments

type EnvironmentResponse struct {
	Environment *EnvironmentConfig `json:"environment"`
}

type EnvironmentListResponse struct {
	Environments []EnvironmentConfig `json:"environments"`
}
