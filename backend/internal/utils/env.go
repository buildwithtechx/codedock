package utils

import "codedock/backend/internal/config"

func IsDryRun() bool {
	return config.Get().Docker.DryRun
}
