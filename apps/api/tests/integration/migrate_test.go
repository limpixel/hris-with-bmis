//go:build integration

package integration_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/migrate"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/migrations"
)

// scratchDatabase opens an empty database for one test through the connection
// settings the migrate command uses.
func scratchDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.OpenForMigrations(scratchPostgres(t).url())
	if err != nil {
		t.Fatalf("open scratch database: %v", err)
	}
	// Registered after the drop, so it runs first: close before dropping.
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close scratch database: %v", err)
		}
	})
	return db
}

// migratedPostgres returns a scratch database with every embedded migration
// applied, so tests that change rows never touch the development schema.
func migratedPostgres(t *testing.T) postgresTarget {
	t.Helper()
	target := scratchPostgres(t)
	db, err := database.OpenForMigrations(target.url())
	if err != nil {
		t.Fatalf("open scratch database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close migration connection: %v", err)
		}
	}()
	m, err := migrate.New(db, migrations.FS, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("migrate.New() unexpected error: %v", err)
	}
	if _, err := m.Up(t.Context()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return target
}

// scratchPostgres creates an empty database for one test and drops it
// afterwards, so migration tests never touch the development schema.
func scratchPostgres(t *testing.T) postgresTarget {
	t.Helper()
	live := liveTarget(t).postgres

	admin, err := pgx.Connect(t.Context(), live.url())
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	name := fmt.Sprintf("hris_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+quoted); err != nil {
		t.Fatalf("create scratch database: %v", err)
	}
	t.Cleanup(func() {
		// t.Context is already canceled when cleanup runs.
		ctx := context.Background()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+quoted+" WITH (FORCE)"); err != nil {
			t.Errorf("drop scratch database: %v", err)
		}
		if err := admin.Close(ctx); err != nil {
			t.Errorf("close admin connection: %v", err)
		}
	})

	scratch := live
	scratch.database = name
	return scratch
}

func newMigrator(t *testing.T, db *sql.DB, fsys fstest.MapFS) *migrate.Migrator {
	t.Helper()
	m, err := migrate.New(db, fsys, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("migrate.New() unexpected error: %v", err)
	}
	return m
}

func sqlFile(body string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("-- +goose Up\n" + body)}
}

func appliedFiles(applied []migrate.Applied) []string {
	files := make([]string, 0, len(applied))
	for _, a := range applied {
		files = append(files, a.File)
	}
	return files
}

func tableExists(t *testing.T, db *sql.DB, table string) bool {
	t.Helper()
	var exists bool
	if err := db.QueryRowContext(t.Context(), "SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists); err != nil {
		t.Fatalf("look up table %s: %v", table, err)
	}
	return exists
}

func TestMigrateAppliesPendingMigrationsOnce(t *testing.T) {
	db := scratchDatabase(t)
	m := newMigrator(t, db, fstest.MapFS{
		"20260917100000_create_departments.sql": sqlFile("CREATE TABLE departments (id bigint PRIMARY KEY);\n"),
		"20260917100100_create_employees.sql": sqlFile(
			"CREATE TABLE employees (id bigint PRIMARY KEY, department_id bigint NOT NULL REFERENCES departments (id));\n",
		),
	})

	first, err := m.Up(t.Context())
	if err != nil {
		t.Fatalf("first Up() unexpected error: %v", err)
	}
	second, err := m.Up(t.Context())
	if err != nil {
		t.Fatalf("second Up() unexpected error: %v", err)
	}

	want := []string{"20260917100000_create_departments.sql", "20260917100100_create_employees.sql"}
	if diff := cmp.Diff(want, appliedFiles(first)); diff != "" {
		t.Errorf("first Up() applied mismatch (-want +got):\n%s", diff)
	}
	if len(second) != 0 {
		t.Errorf("second Up() applied %v, want nothing", appliedFiles(second))
	}
	statuses, err := m.Status(t.Context())
	if err != nil {
		t.Fatalf("Status() unexpected error: %v", err)
	}
	for _, s := range statuses {
		if !s.Applied {
			t.Errorf("Status() %s is pending, want applied", s.File)
		}
	}
}

func TestMigrateRollsBackAFailedMigration(t *testing.T) {
	db := scratchDatabase(t)
	m := newMigrator(t, db, fstest.MapFS{
		"20260917100000_create_departments.sql": sqlFile("CREATE TABLE departments (id bigint PRIMARY KEY);\n"),
		"20260917100100_broken.sql":             sqlFile("CREATE TABLE half_done (id bigint);\nINSERT INTO missing_table VALUES (1);\n"),
		"20260917100200_after_broken.sql":       sqlFile("CREATE TABLE never_created (id bigint);\n"),
	})

	applied, err := m.Up(t.Context())

	if err == nil {
		t.Fatal("Up() error = nil, want error from the broken migration")
	}
	if diff := cmp.Diff([]string{"20260917100000_create_departments.sql"}, appliedFiles(applied)); diff != "" {
		t.Errorf("Up() applied mismatch (-want +got):\n%s", diff)
	}
	for table, want := range map[string]bool{"departments": true, "half_done": false, "never_created": false} {
		if got := tableExists(t, db, table); got != want {
			t.Errorf("table %s exists = %v, want %v", table, got, want)
		}
	}
}

func TestMigrateRefusesOutOfOrderMigration(t *testing.T) {
	db := scratchDatabase(t)
	newer := "20260917100100_create_employees.sql"
	seed := newMigrator(t, db, fstest.MapFS{newer: sqlFile("CREATE TABLE employees (id bigint);\n")})
	if _, err := seed.Up(t.Context()); err != nil {
		t.Fatalf("seed Up() unexpected error: %v", err)
	}

	// A branch merged later adds a migration older than the one already run.
	_, err := newMigrator(t, db, fstest.MapFS{
		"20260917100000_create_departments.sql": sqlFile("CREATE TABLE departments (id bigint);\n"),
		newer:                                   sqlFile("CREATE TABLE employees (id bigint);\n"),
	}).Up(t.Context())

	if err == nil {
		t.Fatal("Up() error = nil, want an out-of-order error")
	}
	if tableExists(t, db, "departments") {
		t.Error("out-of-order migration was applied")
	}
}

func TestMigrateConcurrentRunsApplyEachMigrationOnce(t *testing.T) {
	db := scratchDatabase(t)
	// pg_sleep keeps the first run holding the lock while the second waits.
	fsys := fstest.MapFS{
		"20260917100000_slow.sql": sqlFile("SELECT pg_sleep(1);\nCREATE TABLE departments (id bigint);\n"),
	}

	const runs = 2
	var wg sync.WaitGroup
	results := make([][]migrate.Applied, runs)
	errs := make([]error, runs)
	for i := range runs {
		m := newMigrator(t, db, fsys)
		wg.Go(func() { results[i], errs[i] = m.Up(t.Context()) })
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		t.Fatalf("Up() unexpected error: %v", err)
	}
	if total := len(results[0]) + len(results[1]); total != 1 {
		t.Errorf("migration applied %d times across concurrent runs, want 1", total)
	}
}

func TestMigrateEmbeddedMigrationsApply(t *testing.T) {
	db := scratchDatabase(t)
	m, err := migrate.New(db, migrations.FS, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("migrate.New() unexpected error: %v", err)
	}

	if _, err := m.Up(t.Context()); err != nil {
		t.Fatalf("Up() unexpected error: %v", err)
	}
	statuses, err := m.Status(t.Context())
	if err != nil {
		t.Fatalf("Status() unexpected error: %v", err)
	}
	for _, s := range statuses {
		if !s.Applied {
			t.Errorf("%s is still pending after Up()", s.File)
		}
	}
}

func TestMigrationSessionSettings(t *testing.T) {
	db := scratchDatabase(t)

	for setting, want := range map[string]string{"statement_timeout": "0", "lock_timeout": "10s"} {
		t.Run(setting, func(t *testing.T) {
			var got string
			// SHOW takes no parameters; setting comes from the fixed map above.
			if err := db.QueryRowContext(t.Context(), "SHOW "+setting).Scan(&got); err != nil {
				t.Fatalf("SHOW %s: %v", setting, err)
			}
			if got != want {
				t.Errorf("%s = %q, want %q", setting, got, want)
			}
		})
	}
}
