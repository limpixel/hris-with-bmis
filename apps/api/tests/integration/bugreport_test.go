//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestBugReports(t *testing.T) {
	srv, db := migratedAPI(t)
	const path = "/api/v1/bug-reports"
	const valid = `{"title":"  Tombol simpan ","description":"Tombol simpan tidak merespons","platform":"web"}`

	t.Run("rejects reports while the flag is disabled", func(t *testing.T) {
		got := send(t, srv, http.MethodPost, path, valid)

		if got.status != http.StatusNotFound {
			t.Errorf("status = %d, want %d", got.status, http.StatusNotFound)
		}
		if code := errorCode(t, got); code != "FEATURE_DISABLED" {
			t.Errorf("error.code = %s, want FEATURE_DISABLED", code)
		}
	})

	mustExec(t, db, "UPDATE feature_flags SET enabled = true WHERE key = 'bug_report'")

	t.Run("stores a report once the flag is enabled, without a restart", func(t *testing.T) {
		got := send(t, srv, http.MethodPost, path, valid)

		if got.status != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body %v", got.status, http.StatusCreated, got.body)
		}
		id, _ := got.body["id"].(string)
		var title, description, platform string
		err := db.QueryRow(t.Context(), "SELECT title, description, platform FROM bug_reports WHERE id = $1", id).
			Scan(&title, &description, &platform)
		if err != nil {
			t.Fatalf("read stored report %q: %v", id, err)
		}
		want := []string{"Tombol simpan", "Tombol simpan tidak merespons", "web"}
		if diff := cmp.Diff(want, []string{title, description, platform}); diff != "" {
			t.Errorf("stored report mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("lists invalid fields", func(t *testing.T) {
		got := send(t, srv, http.MethodPost, path, `{"title":"Bug","description":"Tombol simpan tidak merespons","platform":"web"}`)

		if got.status != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", got.status, http.StatusBadRequest)
		}
		if code := errorCode(t, got); code != "VALIDATION_FAILED" {
			t.Errorf("error.code = %s, want VALIDATION_FAILED", code)
		}
	})

	mustExec(t, db, "UPDATE feature_flags SET enabled = false WHERE key = 'bug_report'")

	t.Run("rejects reports again once the flag is disabled", func(t *testing.T) {
		got := send(t, srv, http.MethodPost, path, valid)

		if got.status != http.StatusNotFound {
			t.Errorf("status = %d, want %d", got.status, http.StatusNotFound)
		}
	})

	t.Run("stores only the report sent while the flag was enabled", func(t *testing.T) {
		var count int
		if err := db.QueryRow(t.Context(), "SELECT count(*) FROM bug_reports").Scan(&count); err != nil {
			t.Fatalf("count reports: %v", err)
		}
		if count != 1 {
			t.Errorf("bug_reports has %d rows, want 1", count)
		}
	})
}
