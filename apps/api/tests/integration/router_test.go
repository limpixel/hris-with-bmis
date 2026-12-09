//go:build integration

// Package integration_test runs the real API handler against a real Redis and
// PostgreSQL.
//
// Start both first (pnpm infra:up), then run: pnpm test:integration
package integration_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/router"
)

// rootEnvFile is the repo-root .env that docker compose reads, so the tests
// use the same passwords as the containers.
const rootEnvFile = "../../../../.env"

type redisTarget struct {
	addr     string
	password string
}

type postgresTarget struct {
	addr     string
	user     string
	password string
	database string
}

func (p postgresTarget) url() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.user, p.password),
		Host:     p.addr,
		Path:     p.database,
		RawQuery: "sslmode=disable&connect_timeout=1",
	}
	return u.String()
}

type target struct {
	redis    redisTarget
	postgres postgresTarget
}

func liveTarget(t *testing.T) target {
	t.Helper()
	if err := godotenv.Load(rootEnvFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("load %s: %v", rootEnvFile, err)
	}
	live := target{
		redis: redisTarget{
			addr:     envOr("REDIS_ADDR", "localhost:6379"),
			password: os.Getenv("REDIS_PASSWORD"),
		},
		postgres: postgresTarget{
			addr:     "localhost:" + envOr("POSTGRES_PORT", "5432"),
			user:     envOr("POSTGRES_USER", "hris"),
			password: os.Getenv("POSTGRES_PASSWORD"),
			database: envOr("POSTGRES_DB", "hris"),
		},
	}
	for name, value := range map[string]string{"REDIS_PASSWORD": live.redis.password, "POSTGRES_PASSWORD": live.postgres.password} {
		if value == "" {
			t.Fatalf("%s is not set: fill in the repo-root .env or export it, then run pnpm infra:up", name)
		}
	}
	return live
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// closedAddr returns a loopback address that refuses connections.
func closedAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatalf("release port: %v", err)
	}
	return addr
}

func newAPI(t *testing.T, target target) *httptest.Server {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{
		Addr:        target.redis.addr,
		Password:    target.redis.password,
		DialTimeout: time.Second,
		MaxRetries:  -1,
	})
	t.Cleanup(func() {
		if err := rdb.Close(); err != nil {
			t.Errorf("close redis: %v", err)
		}
	})
	db, err := database.NewPool(target.postgres.url(), 2)
	if err != nil {
		t.Fatalf("create postgres pool: %v", err)
	}
	t.Cleanup(db.Close)
	srv := httptest.NewServer(router.New(t.Context(), rdb, db, slog.New(slog.DiscardHandler), time.Hour, ""))
	t.Cleanup(srv.Close)
	return srv
}

type response struct {
	status    int
	requestID string
	body      map[string]any
}

func get(t *testing.T, srv *httptest.Server, path string) response {
	t.Helper()
	return send(t, srv, http.MethodGet, path, "")
}

// send makes a request with body as JSON, or without a body when it is empty.
func send(t *testing.T, srv *httptest.Server, method, path, body string) response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()

	var decoded map[string]any
	if err := json.NewDecoder(res.Body).Decode(&decoded); err != nil {
		t.Fatalf("%s %s: decode body: %v", method, path, err)
	}
	return response{status: res.StatusCode, requestID: res.Header.Get(httpapi.RequestIDHeader), body: decoded}
}

// errorCode returns error.code from an error envelope.
func errorCode(t *testing.T, got response) string {
	t.Helper()
	errBody, ok := got.body["error"].(map[string]any)
	if !ok {
		t.Fatalf("body %v has no error object", got.body)
	}
	code, _ := errBody["code"].(string)
	return code
}

func TestReadiness(t *testing.T) {
	live := liveTarget(t)
	with := func(change func(*target)) target {
		changed := live
		change(&changed)
		return changed
	}

	tests := []struct {
		name       string
		target     target
		wantStatus int
		wantBody   func(requestID string) map[string]any
	}{
		{
			name:       "ready when redis and postgres accept the credentials",
			target:     live,
			wantStatus: http.StatusOK,
			wantBody: func(string) map[string]any {
				return map[string]any{"status": "ok", "checks": map[string]any{"postgres": "ok", "redis": "ok"}}
			},
		},
		{
			name:       "not ready when redis rejects the password",
			target:     with(func(tt *target) { tt.redis.password = "wrong-password" }),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   unavailable("redis"),
		},
		{
			name:       "not ready when redis is unreachable",
			target:     with(func(tt *target) { tt.redis.addr = closedAddr(t) }),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   unavailable("redis"),
		},
		{
			name:       "not ready when postgres rejects the password",
			target:     with(func(tt *target) { tt.postgres.password = "wrong-password" }),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   unavailable("postgres"),
		},
		{
			name:       "not ready when postgres is unreachable",
			target:     with(func(tt *target) { tt.postgres.addr = closedAddr(t) }),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   unavailable("postgres"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newAPI(t, tt.target)

			got := get(t, srv, "/api/readyz")

			if got.status != tt.wantStatus {
				t.Errorf("status = %d, want %d", got.status, tt.wantStatus)
			}
			if diff := cmp.Diff(tt.wantBody(got.requestID), got.body); diff != "" {
				t.Errorf("body mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRoutes(t *testing.T) {
	srv := newAPI(t, liveTarget(t))

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantCode   string
	}{
		{name: "liveness responds", path: "/api/healthz", wantStatus: http.StatusOK},
		{name: "unknown route uses the error envelope", path: "/api/does-not-exist", wantStatus: http.StatusNotFound, wantCode: "NOT_FOUND"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := get(t, srv, tt.path)

			if got.status != tt.wantStatus {
				t.Errorf("status = %d, want %d", got.status, tt.wantStatus)
			}
			if got.requestID == "" {
				t.Error("response has no X-Request-ID header")
			}
			if tt.wantCode == "" {
				return
			}
			errBody, ok := got.body["error"].(map[string]any)
			if !ok {
				t.Fatalf("body %v has no error object", got.body)
			}
			if errBody["code"] != tt.wantCode {
				t.Errorf("error.code = %v, want %s", errBody["code"], tt.wantCode)
			}
			if errBody["request_id"] != got.requestID {
				t.Errorf("error.request_id = %v, want header value %s", errBody["request_id"], got.requestID)
			}
		})
	}
}

func unavailable(dependency string) func(requestID string) map[string]any {
	return func(requestID string) map[string]any {
		return map[string]any{"error": map[string]any{
			"code":       "DEPENDENCY_UNAVAILABLE",
			"message":    "Service is not ready",
			"details":    []any{map[string]any{"field": dependency, "code": "UNAVAILABLE"}},
			"request_id": requestID,
		}}
	}
}

func TestDatabaseSessionTimeouts(t *testing.T) {
	db, err := database.NewPool(liveTarget(t).postgres.url(), 1)
	if err != nil {
		t.Fatalf("create postgres pool: %v", err)
	}
	t.Cleanup(db.Close)

	for setting, want := range map[string]string{
		"statement_timeout":                   "30s",
		"idle_in_transaction_session_timeout": "1min",
	} {
		t.Run(setting, func(t *testing.T) {
			var got string
			// SHOW takes no parameters; setting comes from the fixed map above.
			if err := db.QueryRow(t.Context(), "SHOW "+setting).Scan(&got); err != nil {
				t.Fatalf("SHOW %s: %v", setting, err)
			}
			if got != want {
				t.Errorf("%s = %q, want %q", setting, got, want)
			}
		})
	}
}
