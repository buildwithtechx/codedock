package utils

import "codedock/backend/configs"

func IsDryRun() bool {
	return config.Get().Docker.DryRun
}
