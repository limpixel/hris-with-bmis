// Package migrate applies the SQL schema migrations in apps/api/migrations.
//
// Migrations only move forward. There is no down command: a change that must
// be undone is undone by a new migration, so every environment reaches the
// same schema through the same history.
package migrate

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// versionLayout is the version prefix of a migration file name. A timestamp
// lets two branches add migrations without picking the same number.
const versionLayout = "20060102150405"

var (
	namePattern = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*$`)
	filePattern = regexp.MustCompile(`^(\d{14})_([a-z0-9]+(?:_[a-z0-9]+)*)\.sql$`)

	upAnnotation   = []byte("-- +goose Up")
	downAnnotation = []byte("-- +goose Down")
)

// Migrator applies migrations to one database.
type Migrator struct {
	// provider is nil when there are no migrations yet.
	provider *goose.Provider
}

// New returns a Migrator for the migrations in fsys. It rejects a set of
// migrations that breaks the conventions checked by Check.
func New(db *sql.DB, fsys fs.FS, logger *slog.Logger) (*Migrator, error) {
	if err := Check(fsys); err != nil {
		return nil, err
	}
	// Several deploys may start migrating at once. The advisory lock makes
	// them take turns; it is retried every second for up to five minutes.
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 300))
	if err != nil {
		return nil, fmt.Errorf("create migration lock: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, fsys,
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSlog(logger),
	)
	if errors.Is(err, goose.ErrNoMigrations) {
		return &Migrator{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	return &Migrator{provider: provider}, nil
}

// Applied describes one migration that Up ran.
type Applied struct {
	Version  int64
	File     string
	Duration time.Duration
}

// Up applies every pending migration in version order. Each migration runs in
// its own transaction unless it opts out, so a failing migration leaves no
// partial change behind and stops the ones after it.
//
// A pending migration older than the newest applied one is an error rather
// than being applied out of order: it usually means two branches were merged
// in a different order than they were run.
func (m *Migrator) Up(ctx context.Context) ([]Applied, error) {
	if m.provider == nil {
		return nil, nil
	}
	results, err := m.provider.Up(ctx)
	// On failure goose returns no results; the migrations that did commit
	// before the failing one are reported inside the error instead.
	var partial *goose.PartialError
	if errors.As(err, &partial) {
		results = partial.Applied
	}
	applied := make([]Applied, 0, len(results))
	for _, r := range results {
		applied = append(applied, Applied{
			Version:  r.Source.Version,
			File:     filepath.Base(r.Source.Path),
			Duration: r.Duration,
		})
	}
	if err != nil {
		return applied, fmt.Errorf("apply migrations: %w", err)
	}
	return applied, nil
}

// Status describes one known migration.
type Status struct {
	Version   int64
	File      string
	Applied   bool
	AppliedAt time.Time
}

// Status lists every migration in version order with whether it is applied.
func (m *Migrator) Status(ctx context.Context) ([]Status, error) {
	if m.provider == nil {
		return nil, nil
	}
	statuses, err := m.provider.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("read migration status: %w", err)
	}
	out := make([]Status, 0, len(statuses))
	for _, s := range statuses {
		out = append(out, Status{
			Version:   s.Source.Version,
			File:      filepath.Base(s.Source.Path),
			Applied:   s.State == goose.StateApplied,
			AppliedAt: s.AppliedAt,
		})
	}
	return out, nil
}

// Check reports every migration file in fsys that is misnamed, has no up
// section, or has a down section. Files that are not .sql are ignored.
func Check(fsys fs.FS) error {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	var errs []error
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != ".sql" {
			continue
		}
		match := filePattern.FindStringSubmatch(name)
		if match == nil {
			errs = append(errs, fmt.Errorf("%s: name must be <yyyymmddhhmmss>_<snake_case>.sql", name))
			continue
		}
		if _, err := time.Parse(versionLayout, match[1]); err != nil {
			errs = append(errs, fmt.Errorf("%s: version is not a valid timestamp", name))
		}
		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		if !bytes.Contains(body, upAnnotation) {
			errs = append(errs, fmt.Errorf("%s: missing %q", name, upAnnotation))
		}
		if bytes.Contains(body, downAnnotation) {
			errs = append(errs, fmt.Errorf("%s: migrations are forward only, remove %q", name, downAnnotation))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("invalid migrations: %w", err)
	}
	return nil
}

const template = `-- Forward only. Once merged, never edit this file: write a new migration.
-- One change per file. See apps/api/migrations/README.md.

-- +goose Up
`

// Create writes an empty migration named name into dir and returns its path.
// The version is now in UTC.
func Create(dir, name string, now time.Time) (string, error) {
	if !namePattern.MatchString(name) {
		return "", fmt.Errorf("migration name %q must be snake_case: lowercase letters, digits, and underscores", name)
	}
	file := now.UTC().Format(versionLayout) + "_" + name + ".sql"
	path := filepath.Join(dir, file)
	// O_EXCL: never overwrite a migration, even one created the same second.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // G302: source file checked into the repo, not a secret.
	if err != nil {
		return "", fmt.Errorf("create migration: %w", err)
	}
	if _, err := f.WriteString(template); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("write migration: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("write migration: %w", err)
	}
	return path, nil
}
