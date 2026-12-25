package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"codedock/backend/database/migrator"
	supervisor "codedock/backend/internal/databases/supervisor"
)

// RunMigrations applies all embedded goose SQL migrations against db using a
// Postgres session advisory lock so concurrent replicas cannot race.
func RunMigrations(db *sql.DB) error {
	sub, err := fs.Sub(MigrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("sub migrations fs: %w", err)
	}
	return migrator.New(db, sub).Up(context.Background())
}

// RunMigrationsFromFS applies SQL migrations from an arbitrary filesystem (used in tests).
func RunMigrationsFromFS(db *sql.DB, fsys fs.FS) error {
	return supervisor.RunMigrationsFromFS(db, fsys)
}

func SplitStatements(content string) []string {
	return supervisor.SplitStatements(content)
}

func schemaFiles(fsys fs.FS) ([]string, error) {
	return supervisor.SchemaFiles(fsys)
}

func fileChecksum(content []byte) string {
	return supervisor.FileChecksum(content)
}
