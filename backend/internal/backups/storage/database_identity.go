package storage

import (
	"codedock/backend/internal/utils"
)

func databaseContainerIdentity(database *Database) string {
	if database.ContainerID != "" {
		return database.ContainerID
	}
	if database.Name != "" {
		return utils.NormalizeContainerName("codedock-db-" + database.Name)
	}
	return utils.NormalizeContainerName(database.ID)
}
