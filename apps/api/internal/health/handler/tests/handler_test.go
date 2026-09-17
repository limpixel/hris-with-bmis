package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/health/handler"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

func healthy(context.Context) error   { return nil }
func unhealthy(context.Context) error { return errors.New("connection refused") }

func TestHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		checks     map[string]handler.Check
		route      func(*handler.Handler) http.HandlerFunc
		wantStatus int
		wantBody   map[string]any
	}{
		{
			name:       "liveness ignores failing dependencies",
			checks:     map[string]handler.Check{"redis": unhealthy},
			route:      func(h *handler.Handler) http.HandlerFunc { return h.Live },
			wantStatus: http.StatusOK,
			wantBody:   map[string]any{"status": "ok"},
		},
		{
			name:       "readiness passes when every check passes",
			checks:     map[string]handler.Check{"redis": healthy},
			route:      func(h *handler.Handler) http.HandlerFunc { return h.Ready },
			wantStatus: http.StatusOK,
			wantBody:   map[string]any{"status": "ok", "checks": map[string]any{"redis": "ok"}},
		},
		{
			name:       "readiness lists every failing dependency",
			checks:     map[string]handler.Check{"redis": unhealthy, "cache": healthy, "queue": unhealthy},
			route:      func(h *handler.Handler) http.HandlerFunc { return h.Ready },
			wantStatus: http.StatusServiceUnavailable,
			wantBody: map[string]any{"error": map[string]any{
				"code":    "DEPENDENCY_UNAVAILABLE",
				"message": "Service is not ready",
				"details": []any{
					map[string]any{"field": "queue", "code": "UNAVAILABLE"},
					map[string]any{"field": "redis", "code": "UNAVAILABLE"},
				},
				"request_id": "test-request",
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			logger := slog.New(slog.DiscardHandler)
			h := handler.NewHandler(tt.checks, httpapi.NewResponder(logger), logger)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.Header.Set(httpapi.RequestIDHeader, "test-request")
			rec := httptest.NewRecorder()

			httpapi.RequestID(tt.route(h)).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body.String(), err)
			}
			if diff := cmp.Diff(tt.wantBody, got); diff != "" {
				t.Errorf("body mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
