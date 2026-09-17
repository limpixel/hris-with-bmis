package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/domain"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/handler"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

var errDatabase = errors.New("connection refused")

func serve(t *testing.T, h http.Handler) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header.Set(httpapi.RequestIDHeader, "test-request")
	rec := httptest.NewRecorder()

	httpapi.RequestID(h).ServeHTTP(rec, req)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func errorBody(code, message string) map[string]any {
	return map[string]any{"error": map[string]any{
		"code":       code,
		"message":    message,
		"request_id": "test-request",
	}}
}

func TestList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		list       handler.ListFunc
		wantStatus int
		wantBody   map[string]any
	}{
		{
			name: "reports every flag by key",
			list: func(context.Context) (map[domain.Key]bool, error) {
				return map[domain.Key]bool{domain.BugReport: true}, nil
			},
			wantStatus: http.StatusOK,
			wantBody:   map[string]any{"flags": map[string]any{"bug_report": true}},
		},
		{
			name:       "reports the database as unavailable when flags cannot be read",
			list:       func(context.Context) (map[domain.Key]bool, error) { return nil, errDatabase },
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   errorBody("DEPENDENCY_UNAVAILABLE", "Service is temporarily unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			logger := slog.New(slog.DiscardHandler)
			h := handler.NewHandler(tt.list, httpapi.NewResponder(logger), logger)

			status, body := serve(t, http.HandlerFunc(h.List))

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if diff := cmp.Diff(tt.wantBody, body); diff != "" {
				t.Errorf("body mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGateRequire(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		enabled    bool
		err        error
		wantStatus int
		wantBody   map[string]any
	}{
		{
			name:       "serves the feature while its flag is enabled",
			enabled:    true,
			wantStatus: http.StatusOK,
			wantBody:   map[string]any{"served": true},
		},
		{
			name:       "rejects the feature while its flag is disabled",
			enabled:    false,
			wantStatus: http.StatusNotFound,
			wantBody:   errorBody("FEATURE_DISABLED", "This feature is not available"),
		},
		{
			name:       "fails closed when the flag cannot be read",
			err:        errDatabase,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   errorBody("DEPENDENCY_UNAVAILABLE", "Service is temporarily unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var checked []domain.Key
			enabled := func(_ context.Context, key domain.Key) (bool, error) {
				checked = append(checked, key)
				return tt.enabled, tt.err
			}
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if _, err := io.WriteString(w, `{"served":true}`); err != nil {
					t.Errorf("write body: %v", err)
				}
			})
			logger := slog.New(slog.DiscardHandler)
			gate := handler.NewGate(enabled, httpapi.NewResponder(logger), logger)

			status, body := serve(t, gate.Require(domain.BugReport)(next))

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if diff := cmp.Diff(tt.wantBody, body); diff != "" {
				t.Errorf("body mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff([]domain.Key{domain.BugReport}, checked); diff != "" {
				t.Errorf("checked flags mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
