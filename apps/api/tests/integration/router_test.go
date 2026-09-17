//go:build integration

// Package integration_test runs the real API handler against a real Redis.
//
// Start Redis first (pnpm infra:up), then run: pnpm test:integration
package integration_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/router"
)

// rootEnvFile is the repo-root .env that docker compose reads, so the tests
// use the same Redis password as the container.
const rootEnvFile = "../../../../.env"

type redisTarget struct {
	addr     string
	password string
}

func liveRedis(t *testing.T) redisTarget {
	t.Helper()
	if err := godotenv.Load(rootEnvFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("load %s: %v", rootEnvFile, err)
	}
	target := redisTarget{addr: os.Getenv("REDIS_ADDR"), password: os.Getenv("REDIS_PASSWORD")}
	if target.addr == "" {
		target.addr = "localhost:6379"
	}
	if target.password == "" {
		t.Fatal("REDIS_PASSWORD is not set: fill in the repo-root .env or export it, then run pnpm infra:up")
	}
	return target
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

func newAPI(t *testing.T, target redisTarget) *httptest.Server {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{
		Addr:        target.addr,
		Password:    target.password,
		DialTimeout: time.Second,
		MaxRetries:  -1,
	})
	t.Cleanup(func() {
		if err := rdb.Close(); err != nil {
			t.Errorf("close redis: %v", err)
		}
	})
	srv := httptest.NewServer(router.New(rdb, slog.New(slog.DiscardHandler)))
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
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()

	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("GET %s: decode body: %v", path, err)
	}
	return response{status: res.StatusCode, requestID: res.Header.Get(httpapi.RequestIDHeader), body: body}
}

func TestReadiness(t *testing.T) {
	live := liveRedis(t)

	tests := []struct {
		name       string
		target     redisTarget
		wantStatus int
		wantBody   func(requestID string) map[string]any
	}{
		{
			name:       "ready when redis accepts the password",
			target:     live,
			wantStatus: http.StatusOK,
			wantBody: func(string) map[string]any {
				return map[string]any{"status": "ok", "checks": map[string]any{"redis": "ok"}}
			},
		},
		{
			name:       "not ready when redis rejects the password",
			target:     redisTarget{addr: live.addr, password: "wrong-password"},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   redisUnavailable,
		},
		{
			name:       "not ready when redis is unreachable",
			target:     redisTarget{addr: closedAddr(t), password: live.password},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   redisUnavailable,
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
	srv := newAPI(t, liveRedis(t))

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

func redisUnavailable(requestID string) map[string]any {
	return map[string]any{"error": map[string]any{
		"code":       "DEPENDENCY_UNAVAILABLE",
		"message":    "Service is not ready",
		"details":    []any{map[string]any{"field": "redis", "code": "UNAVAILABLE"}},
		"request_id": requestID,
	}}
}
