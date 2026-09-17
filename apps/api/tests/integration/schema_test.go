//go:build integration

package integration_test

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

func migratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	db, err := database.NewPool(migratedPostgres(t).url(), 2)
	if err != nil {
		t.Fatalf("create postgres pool: %v", err)
	}
	t.Cleanup(db.Close)
	return db
}

func TestSchemaSeedsBugReportFlagDisabled(t *testing.T) {
	db := migratedPool(t)

	var enabled bool
	if err := db.QueryRow(t.Context(), "SELECT enabled FROM feature_flags WHERE key = 'bug_report'").Scan(&enabled); err != nil {
		t.Fatalf("read bug_report flag: %v", err)
	}
	if enabled {
		t.Error("bug_report flag is enabled after migrating, want disabled")
	}
}

func TestSchemaRejectsInvalidFeatureFlagKey(t *testing.T) {
	db := migratedPool(t)

	for _, key := range []string{"", "Bug_Report", "bug-report", "1bug", strings.Repeat("a", 64)} {
		t.Run(key, func(t *testing.T) {
			_, err := db.Exec(t.Context(), "INSERT INTO feature_flags (key, description) VALUES ($1, 'test')", key)
			if err == nil {
				t.Errorf("insert key %q succeeded, want a check violation", key)
			}
		})
	}
}

func TestSchemaBugReports(t *testing.T) {
	db := migratedPool(t)

	tests := []struct {
		name        string
		title       string
		description string
		platform    string
		wantErr     bool
	}{
		{name: "accepts the shortest valid report", title: "Bug x", description: "0123456789", platform: "web"},
		{name: "accepts the longest valid report", title: strings.Repeat("é", 120), description: strings.Repeat("é", 5000), platform: "mobile"},
		{name: "rejects a short title", title: "Bug", description: "0123456789", platform: "web", wantErr: true},
		{name: "rejects a long title", title: strings.Repeat("a", 121), description: "0123456789", platform: "web", wantErr: true},
		{name: "rejects a short description", title: "Bug x", description: "012345678", platform: "web", wantErr: true},
		{name: "rejects a long description", title: "Bug x", description: strings.Repeat("a", 5001), platform: "web", wantErr: true},
		{name: "rejects an unknown platform", title: "Bug x", description: "0123456789", platform: "desktop", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var version int
			err := db.QueryRow(t.Context(),
				"INSERT INTO bug_reports (title, description, platform) VALUES ($1, $2, $3) RETURNING uuid_extract_version(id)",
				tt.title, tt.description, tt.platform,
			).Scan(&version)

			if tt.wantErr {
				if err == nil {
					t.Error("insert succeeded, want a check violation")
				}
				return
			}
			if err != nil {
				t.Fatalf("insert: %v", err)
			}
			if version != 7 {
				t.Errorf("id is a UUIDv%d, want UUIDv7", version)
			}
		})
	}
}
