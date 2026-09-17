package database_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

func TestNewPool(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		url             string
		wantParams      map[string]string
		wantConnTimeout time.Duration
	}{
		{
			name: "applies server-side timeouts by default",
			url:  "postgres://hris@localhost:5432/hris",
			wantParams: map[string]string{
				"statement_timeout":                   "30s",
				"idle_in_transaction_session_timeout": "60s",
			},
			wantConnTimeout: 5 * time.Second,
		},
		{
			name: "keeps values set in the connection string",
			url:  "postgres://hris@localhost:5432/hris?statement_timeout=5s&connect_timeout=2",
			wantParams: map[string]string{
				"statement_timeout":                   "5s",
				"idle_in_transaction_session_timeout": "60s",
			},
			wantConnTimeout: 2 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pool, err := database.NewPool(tt.url, 7)
			if err != nil {
				t.Fatalf("NewPool() unexpected error: %v", err)
			}
			t.Cleanup(pool.Close)

			cfg := pool.Config()
			if cfg.MaxConns != 7 {
				t.Errorf("MaxConns = %d, want 7", cfg.MaxConns)
			}
			if cfg.ConnConfig.ConnectTimeout != tt.wantConnTimeout {
				t.Errorf("ConnectTimeout = %v, want %v", cfg.ConnConfig.ConnectTimeout, tt.wantConnTimeout)
			}
			if diff := cmp.Diff(tt.wantParams, cfg.ConnConfig.RuntimeParams); diff != "" {
				t.Errorf("RuntimeParams mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewPoolRejectsInvalidURLWithoutLeakingIt(t *testing.T) {
	t.Parallel()

	secret := "leak-canary"
	_, err := database.NewPool("postgres://hris:"+secret+"@localhost:notaport/hris", 1)

	if err == nil {
		t.Fatal("NewPool() error = nil, want error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("NewPool() error %q contains the password", err)
	}
}
