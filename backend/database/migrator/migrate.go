package migrator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Migrator applies and inspects embedded goose PostgreSQL migrations.
type Migrator struct {
	db   *sql.DB
	fsys fs.FS
}

// New constructs a Migrator reading SQL migration files from fsys.
func New(db *sql.DB, fsys fs.FS) *Migrator {
	return &Migrator{db: db, fsys: fsys}
}

func (m *Migrator) openProvider() (*goose.Provider, error) {
	if m == nil || m.db == nil {
		return nil, errors.New("database handle is nil")
	}
	if m.fsys == nil {
		return nil, errors.New("migrations filesystem is nil")
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("init postgres locker: %w", err)
	}
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		m.db,
		m.fsys,
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSlog(slog.Default()),
	)
	if err != nil {
		return nil, fmt.Errorf("create goose provider: %w", err)
	}
	return provider, nil
}

// Up applies all pending migrations under a Postgres session advisory lock.
func (m *Migrator) Up(ctx context.Context) error {
	provider, err := m.openProvider()
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("run goose migrations: %w", err)
	}
	return nil
}

// Down rolls back the most recently applied migration.
func (m *Migrator) Down(ctx context.Context) error {
	provider, err := m.openProvider()
	if err != nil {
		return err
	}
	if _, err := provider.Down(ctx); err != nil {
		return fmt.Errorf("rollback goose migration: %w", err)
	}
	return nil
}

// Version returns the latest applied migration version.
func (m *Migrator) Version(ctx context.Context) (int64, error) {
	provider, err := m.openProvider()
	if err != nil {
		return 0, err
	}
	ver, err := provider.GetDBVersion(ctx)
	if err != nil {
		return 0, fmt.Errorf("get db version: %w", err)
	}
	return ver, nil
}

// Status returns the ordered migration filenames and whether each is applied.
func (m *Migrator) Status(ctx context.Context) ([]string, map[string]bool, error) {
	provider, err := m.openProvider()
	if err != nil {
		return nil, nil, err
	}
	statuses, err := provider.Status(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("query migration status: %w", err)
	}
	versions := make([]string, 0, len(statuses))
	applied := make(map[string]bool, len(statuses))
	for _, st := range statuses {
		name := fmt.Sprintf("%d", st.Source.Version)
		if st.Source.Path != "" {
			name = filepath.Base(st.Source.Path)
		}
		versions = append(versions, name)
		applied[name] = st.State == goose.StateApplied
	}
	return versions, applied, nil
}
