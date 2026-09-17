package router_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	api "gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/router"
)

func TestAPIDocs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		enabled    bool
		path       string
		wantStatus int
	}{
		{name: "serves the reference page when enabled", enabled: true, path: "/api/v1/docs", wantStatus: http.StatusOK},
		{name: "serves the spec when enabled", enabled: true, path: "/api/v1/openapi.yaml", wantStatus: http.StatusOK},
		{name: "hides the reference page when disabled", enabled: false, path: "/api/v1/docs", wantStatus: http.StatusNotFound},
		{name: "hides the spec when disabled", enabled: false, path: "/api/v1/openapi.yaml", wantStatus: http.StatusNotFound},
		{name: "keeps health probes outside the version prefix", enabled: false, path: "/api/healthz", wantStatus: http.StatusOK},
		{name: "does not version health probes", enabled: false, path: "/api/v1/healthz", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// The docs routes never touch Redis or PostgreSQL, so no clients are needed.
			h := router.New(nil, nil, slog.New(slog.DiscardHandler), tt.enabled)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("GET %s status = %d, want %d", tt.path, rec.Code, tt.wantStatus)
			}
		})
	}

	t.Run("serves the embedded openapi.yaml", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(router.New(nil, nil, slog.New(slog.DiscardHandler), true))
		t.Cleanup(srv.Close)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/api/v1/openapi.yaml", nil)
		if err != nil {
			t.Fatalf("build request: %v", err)
		}
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("GET /api/v1/openapi.yaml: %v", err)
		}
		defer func() {
			if err := res.Body.Close(); err != nil {
				t.Errorf("close body: %v", err)
			}
		}()
		got, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if string(got) != string(api.OpenAPISpec) {
			t.Errorf("body does not match the embedded openapi.yaml")
		}
	})
}
