package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	database "codedock/backend/internal/databases/supervisor"
)

//go:embed migrations/*.sql
var MigrationsFS embed.FS

// RunMigrations applies all embedded goose SQL migrations against db using a
// Postgres session advisory lock so concurrent replicas cannot race.
func RunMigrations(db *sql.DB) error {
	sub, err := fs.Sub(MigrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("sub migrations fs: %w", err)
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("init postgres locker: %w", err)
	}
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		sub,
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSlog(slog.Default()),
	)
	if err != nil {
		return fmt.Errorf("create goose provider: %w", err)
	}
	if _, err := provider.Up(context.Background()); err != nil {
		return fmt.Errorf("run goose migrations: %w", err)
	}
	return nil
}

// RunMigrationsFromFS applies SQL migrations from an arbitrary filesystem (used in tests).
func RunMigrationsFromFS(db *sql.DB, fsys fs.FS) error {
	return database.RunMigrationsFromFS(db, fsys)
}

func SplitStatements(content string) []string {
	return database.SplitStatements(content)
}

func schemaFiles(fsys fs.FS) ([]string, error) {
	return database.SchemaFiles(fsys)
}

func fileChecksum(content []byte) string {
	return database.FileChecksum(content)
}
