package environments

type CreateEnvironmentRequest struct {
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault,omitempty"`
}

type SetEnvironmentVarRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
