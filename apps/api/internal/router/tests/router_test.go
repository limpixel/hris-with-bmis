package router_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/router"
)

func TestRoutes(t *testing.T) {
	t.Parallel()

	h := router.New(t.Context(), nil, nil, slog.New(slog.DiscardHandler), time.Hour, "")

	tests := []struct {
		path       string
		wantStatus int
	}{
		{path: "/api/me/employee", wantStatus: http.StatusUnauthorized},
		{path: "/api/master/employees", wantStatus: http.StatusUnauthorized},
		{path: "/api/payroll/payroll_periods", wantStatus: http.StatusUnauthorized},
		{path: "/api/bmis/leave-requests", wantStatus: http.StatusUnauthorized},
		{path: "/api/user-groups", wantStatus: http.StatusUnauthorized},
		{path: "/api/does-not-exist", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("GET %s status = %d, want %d", tt.path, rec.Code, tt.wantStatus)
			}
		})
	}
}
