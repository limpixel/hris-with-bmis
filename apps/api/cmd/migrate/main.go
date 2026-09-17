// Command migrate applies and inspects the database schema migrations.
//
// It runs separately from the API: a deploy migrates first, then rolls out the
// API, so a failed migration never leaves new code serving an old schema.
//
//	migrate up              apply every pending migration
//	migrate status          list migrations and whether each is applied
//	migrate create <name>   add an empty migration to ./migrations
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/joho/godotenv"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/config"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/migrate"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/migrations"
)

// migrationsDir is where create writes, relative to apps/api. pnpm db:new and
// go -C apps/api both run from there.
const migrationsDir = "migrations"

const usage = `usage: migrate <command>

commands:
  up              apply every pending migration
  status          list migrations and whether each is applied
  create <name>   add an empty migration, name in snake_case`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch cmd := args[0]; {
	case cmd == "create" && len(args) == 2:
		path, err := migrate.Create(migrationsDir, args[1], time.Now())
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "created %s\n", path)
		return err
	case (cmd == "up" || cmd == "status") && len(args) == 1:
		return withMigrator(func(ctx context.Context, m *migrate.Migrator) error {
			if cmd == "up" {
				return up(ctx, m, stdout)
			}
			return status(ctx, m, stdout)
		})
	default:
		return errors.New(usage)
	}
}

func withMigrator(fn func(context.Context, *migrate.Migrator) error) (err error) {
	// .env is a local-development convenience, as in cmd/api.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	cfg, err := config.LoadMigration(os.Getenv)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.OpenForMigrations(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close database: %w", closeErr))
		}
	}()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	m, err := migrate.New(db, migrations.FS, logger)
	if err != nil {
		return err
	}
	return fn(ctx, m)
}

func up(ctx context.Context, m *migrate.Migrator, stdout io.Writer) error {
	applied, err := m.Up(ctx)
	for _, a := range applied {
		if _, werr := fmt.Fprintf(stdout, "applied %s (%s)\n", a.File, a.Duration.Round(time.Millisecond)); werr != nil {
			return errors.Join(err, werr)
		}
	}
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		_, err = fmt.Fprintln(stdout, "no pending migrations")
	}
	return err
}

func status(ctx context.Context, m *migrate.Migrator, stdout io.Writer) error {
	statuses, err := m.Status(ctx)
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		_, err = fmt.Fprintln(stdout, "no migrations")
		return err
	}
	// tabwriter buffers every row in memory; Flush reports any write error.
	w := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "STATE\tAPPLIED AT\tMIGRATION")
	for _, s := range statuses {
		state, at := "pending", "-"
		if s.Applied {
			state, at = "applied", s.AppliedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\n", state, at, s.File)
	}
	return w.Flush()
}
