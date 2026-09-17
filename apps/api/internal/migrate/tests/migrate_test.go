package migrate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/migrate"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/migrations"
)

func file(body string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(body)} }

func TestCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fsys    fstest.MapFS
		wantErr []string
	}{
		{
			name: "accepts well-formed migrations and ignores other files",
			fsys: fstest.MapFS{
				"20260917100000_create_employees.sql": file("-- +goose Up\nCREATE TABLE employees (id bigint);\n"),
				"20260917100100_add_index.sql":        file("-- +goose NO TRANSACTION\n-- +goose Up\nSELECT 1;\n"),
				"README.md":                           file("docs"),
				"migrations.go":                       file("package migrations"),
			},
		},
		{
			name: "accepts an empty directory",
			fsys: fstest.MapFS{},
		},
		{
			name: "reports every problem at once",
			fsys: fstest.MapFS{
				"001_create_employees.sql":         file("-- +goose Up\n"),
				"20260917100000_CreateTable.sql":   file("-- +goose Up\n"),
				"20261399000000_bad_version.sql":   file("-- +goose Up\n"),
				"20260917100000_no_up_section.sql": file("CREATE TABLE x (id bigint);\n"),
				"20260917100100_has_down.sql":      file("-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 2;\n"),
			},
			wantErr: []string{
				"001_create_employees.sql: name must be",
				"20260917100000_CreateTable.sql: name must be",
				"20261399000000_bad_version.sql: version is not a valid timestamp",
				`20260917100000_no_up_section.sql: missing "-- +goose Up"`,
				"20260917100100_has_down.sql: migrations are forward only",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := migrate.Check(tt.fsys)

			if len(tt.wantErr) == 0 {
				if err != nil {
					t.Fatalf("Check() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Check() error = nil, want errors containing %q", tt.wantErr)
			}
			for _, fragment := range tt.wantErr {
				if !strings.Contains(err.Error(), fragment) {
					t.Errorf("Check() error = %q, want it to contain %q", err, fragment)
				}
			}
		})
	}
}

// The committed migrations are checked here as well as at run time, so a
// broken file fails CI instead of a deploy.
func TestEmbeddedMigrationsFollowConventions(t *testing.T) {
	t.Parallel()

	if err := migrate.Check(migrations.FS); err != nil {
		t.Fatal(err)
	}
}

func TestCreate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 17, 17, 4, 5, 0, time.FixedZone("WIB", 7*60*60))

	t.Run("writes a forward-only migration versioned in UTC", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()

		path, err := migrate.Create(dir, "create_employees", now)
		if err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		if want := filepath.Join(dir, "20260917100405_create_employees.sql"); path != want {
			t.Errorf("Create() path = %q, want %q", path, want)
		}
		if err := migrate.Check(os.DirFS(dir)); err != nil {
			t.Errorf("created migration fails Check: %v", err)
		}
	})

	t.Run("never overwrites an existing migration", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if _, err := migrate.Create(dir, "create_employees", now); err != nil {
			t.Fatalf("first Create() unexpected error: %v", err)
		}

		if _, err := migrate.Create(dir, "create_employees", now); err == nil {
			t.Error("second Create() error = nil, want error")
		}
	})

	for _, name := range []string{"", "Create_Employees", "create employees", "../escape", "trailing_", "create-employees"} {
		t.Run("rejects name "+name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()

			if _, err := migrate.Create(dir, name, now); err == nil {
				t.Errorf("Create(%q) error = nil, want error", name)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("Create(%q) wrote %d files, want none", name, len(entries))
			}
		})
	}
}
