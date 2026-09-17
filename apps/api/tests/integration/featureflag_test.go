//go:build integration

package integration_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// migratedAPI serves the real router against a migrated scratch database and
// returns a function that runs SQL on that database, so tests can flip flags.
func migratedAPI(t *testing.T) (*httptest.Server, func(sql string, args ...any)) {
	t.Helper()
	live := liveTarget(t)
	live.postgres = migratedPostgres(t)
	srv := newAPI(t, live)

	db, err := database.NewPool(live.postgres.url(), 1)
	if err != nil {
		t.Fatalf("create postgres pool: %v", err)
	}
	t.Cleanup(db.Close)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(t.Context(), sql, args...); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}
	return srv, exec
}

func TestFeatureFlags(t *testing.T) {
	srv, exec := migratedAPI(t)

	steps := []struct {
		name     string
		change   string
		wantBody map[string]any
	}{
		{
			name:     "reports the seeded flag as disabled",
			wantBody: map[string]any{"flags": map[string]any{"bug_report": false}},
		},
		{
			name:     "reports a flag enabled in the database without a restart",
			change:   "UPDATE feature_flags SET enabled = true WHERE key = 'bug_report'",
			wantBody: map[string]any{"flags": map[string]any{"bug_report": true}},
		},
		{
			name:     "leaves out rows the API does not know about",
			change:   "INSERT INTO feature_flags (key, enabled, description) VALUES ('unreleased', true, 'test')",
			wantBody: map[string]any{"flags": map[string]any{"bug_report": true}},
		},
		{
			name:     "reports a known flag without a row as disabled",
			change:   "DELETE FROM feature_flags WHERE key = 'bug_report'",
			wantBody: map[string]any{"flags": map[string]any{"bug_report": false}},
		},
	}

	// The steps share one database and build on each other, so they run in order.
	for _, step := range steps {
		if step.change != "" {
			exec(step.change)
		}
		got := get(t, srv, "/api/v1/feature-flags")

		if got.status != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", step.name, got.status, http.StatusOK)
		}
		if diff := cmp.Diff(step.wantBody, got.body); diff != "" {
			t.Errorf("%s: body mismatch (-want +got):\n%s", step.name, diff)
		}
	}
}

func TestFeatureFlagsUnavailable(t *testing.T) {
	live := liveTarget(t)
	live.postgres.addr = closedAddr(t)
	srv := newAPI(t, live)

	got := get(t, srv, "/api/v1/feature-flags")

	if got.status != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", got.status, http.StatusServiceUnavailable)
	}
	if code := errorCode(t, got); code != "DEPENDENCY_UNAVAILABLE" {
		t.Errorf("error.code = %s, want DEPENDENCY_UNAVAILABLE", code)
	}
}
