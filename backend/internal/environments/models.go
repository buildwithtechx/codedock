package environments

import "time"

type EnvironmentConfig struct {
	ID        string    `json:"id" db:"id"`
	ProjectID string    `json:"projectId" db:"project_id"`
	Name      string    `json:"name" db:"name"`
	IsDefault bool      `json:"isDefault" db:"is_default"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

type EnvExampleVariableSuggestion struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	Label      string `json:"label"`
	SourcePath string `json:"sourcePath"`
}

type GitProviderConfig struct {
	AccessToken string
}
