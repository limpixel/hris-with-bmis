package config_test

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/config"
)

func TestLoadMigration(t *testing.T) {
	t.Parallel()

	t.Run("reads the database url", func(t *testing.T) {
		t.Parallel()

		got, err := config.LoadMigration(func(key string) string {
			return map[string]string{"DATABASE_URL": "postgres://hris@localhost:5432/hris"}[key]
		})
		if err != nil {
			t.Fatalf("LoadMigration() unexpected error: %v", err)
		}
		if diff := cmp.Diff(config.MigrationConfig{DatabaseURL: "postgres://hris@localhost:5432/hris"}, got); diff != "" {
			t.Errorf("LoadMigration() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("does not require redis", func(t *testing.T) {
		t.Parallel()

		_, err := config.LoadMigration(func(string) string { return "" })
		if err == nil || !strings.Contains(err.Error(), "DATABASE_URL is required") {
			t.Errorf("LoadMigration() error = %v, want DATABASE_URL is required", err)
		}
	})
}

func TestLoad(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		env     map[string]string
		want    config.Config
		wantErr []string
	}{
		{
			name: "applies defaults when only required values are set",
			env: map[string]string{
				"REDIS_ADDR":   "localhost:6379",
				"DATABASE_URL": "postgres://hris@localhost:5432/hris",
			},
			want: config.Config{
				Env:              "development",
				HTTPAddr:         ":8080",
				LogLevel:         slog.LevelInfo,
				RedisAddr:        "localhost:6379",
				DatabaseURL:      "postgres://hris@localhost:5432/hris",
				DatabaseMaxConns: 10,
				APIDocsEnabled:   true,
			},
		},
		{
			name: "reads every value",
			env: map[string]string{
				"APP_ENV":            "production",
				"HTTP_ADDR":          ":9000",
				"LOG_LEVEL":          "debug",
				"REDIS_ADDR":         "redis:6379",
				"REDIS_PASSWORD":     "secret",
				"REDIS_DB":           "2",
				"DATABASE_URL":       "postgres://hris@db:5432/hris?sslmode=require",
				"DATABASE_MAX_CONNS": "25",
				"API_DOCS_ENABLED":   "true",
			},
			want: config.Config{
				Env:              "production",
				HTTPAddr:         ":9000",
				LogLevel:         slog.LevelDebug,
				RedisAddr:        "redis:6379",
				RedisPassword:    "secret",
				RedisDB:          2,
				DatabaseURL:      "postgres://hris@db:5432/hris?sslmode=require",
				DatabaseMaxConns: 25,
				APIDocsEnabled:   true,
			},
		},
		{
			name: "disables api docs by default outside development",
			env: map[string]string{
				"APP_ENV":        "staging",
				"REDIS_ADDR":     "redis:6379",
				"REDIS_PASSWORD": "secret",
				"DATABASE_URL":   "postgres://hris@db:5432/hris",
			},
			want: config.Config{
				Env:              "staging",
				HTTPAddr:         ":8080",
				LogLevel:         slog.LevelInfo,
				RedisAddr:        "redis:6379",
				RedisPassword:    "secret",
				DatabaseURL:      "postgres://hris@db:5432/hris",
				DatabaseMaxConns: 10,
			},
		},
		{
			name: "lets development turn api docs off",
			env: map[string]string{
				"REDIS_ADDR":       "localhost:6379",
				"DATABASE_URL":     "postgres://hris@localhost:5432/hris",
				"API_DOCS_ENABLED": "false",
			},
			want: config.Config{
				Env:              "development",
				HTTPAddr:         ":8080",
				LogLevel:         slog.LevelInfo,
				RedisAddr:        "localhost:6379",
				DatabaseURL:      "postgres://hris@localhost:5432/hris",
				DatabaseMaxConns: 10,
			},
		},
		{
			name:    "rejects missing redis address and database url",
			env:     map[string]string{},
			wantErr: []string{"REDIS_ADDR is required", "DATABASE_URL is required"},
		},
		{
			name:    "rejects unknown environment",
			env:     map[string]string{"APP_ENV": "prod", "REDIS_ADDR": "x", "REDIS_PASSWORD": "y"},
			wantErr: []string{`APP_ENV "prod"`},
		},
		{
			name:    "requires redis password outside development",
			env:     map[string]string{"APP_ENV": "staging", "REDIS_ADDR": "x"},
			wantErr: []string{"REDIS_PASSWORD is required"},
		},
		{
			name:    "reports every invalid value together",
			env:     map[string]string{"LOG_LEVEL": "loud", "REDIS_DB": "-1", "DATABASE_MAX_CONNS": "0", "API_DOCS_ENABLED": "yes"},
			wantErr: []string{"LOG_LEVEL", "REDIS_ADDR is required", "REDIS_DB must be", "DATABASE_MAX_CONNS must be", "API_DOCS_ENABLED must be"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := config.Load(func(key string) string { return tt.env[key] })

			if len(tt.wantErr) > 0 {
				if err == nil {
					t.Fatalf("Load() error = nil, want error containing %q", tt.wantErr)
				}
				for _, fragment := range tt.wantErr {
					if !strings.Contains(err.Error(), fragment) {
						t.Errorf("Load() error = %q, want it to contain %q", err, fragment)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Load() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
