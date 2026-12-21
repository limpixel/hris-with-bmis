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

	h := router.New(t.Context(), nil, nil, slog.New(slog.DiscardHandler), time.Hour)

	tests := []struct {
		path       string
		wantStatus int
	}{
		{path: "/api/me/employee", wantStatus: http.StatusNotFound},
		{path: "/api/master/employees", wantStatus: http.StatusUnauthorized},
		{path: "/api/payroll/payroll_periods", wantStatus: http.StatusUnauthorized},
		{path: "/api/bmis/leave-requests", wantStatus: http.StatusUnauthorized},
		{path: "/api/bmis/attendances", wantStatus: http.StatusUnauthorized},
		{path: "/api/bmis/attendance-recap?period=2026-01", wantStatus: http.StatusUnauthorized},
		{path: "/api/user-groups", wantStatus: http.StatusNotFound},
		{path: "/api/users", wantStatus: http.StatusUnauthorized},
		{path: "/api/users/1/roles", wantStatus: http.StatusUnauthorized},
		{path: "/api/roles", wantStatus: http.StatusUnauthorized},
		{path: "/api/roles/1/permissions", wantStatus: http.StatusUnauthorized},
		{path: "/api/permissions", wantStatus: http.StatusUnauthorized},
		{path: "/api/menus", wantStatus: http.StatusUnauthorized},
		{path: "/api/salary-components", wantStatus: http.StatusUnauthorized},
		{path: "/api/salary-component-categories", wantStatus: http.StatusUnauthorized},
		{path: "/api/salary-component-rules", wantStatus: http.StatusUnauthorized},
		{path: "/api/admin/feature-flags", wantStatus: http.StatusUnauthorized},
		{path: "/api/ref/pay_schemes", wantStatus: http.StatusUnauthorized},
		{path: "/api/ref/payroll_approvals", wantStatus: http.StatusUnauthorized},
		{path: "/api/master/offices", wantStatus: http.StatusUnauthorized},
		{path: "/api/payroll/employee_pay_assignments", wantStatus: http.StatusUnauthorized},
		{path: "/api/payroll/payroll_runs", wantStatus: http.StatusUnauthorized},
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

	methodRoutes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/ref/pay_schemes"},
		{http.MethodPost, "/api/ref/pay_schemes"},
		{http.MethodPut, "/api/ref/pay_schemes/1"},
		{http.MethodDelete, "/api/ref/pay_schemes/1"},
		{http.MethodGet, "/api/master/employees"},
		{http.MethodPost, "/api/master/employees"},
		{http.MethodPut, "/api/master/employees/1"},
		{http.MethodDelete, "/api/master/employees/1"},
		{http.MethodGet, "/api/payroll/payroll_runs"},
		{http.MethodPost, "/api/payroll/payroll_runs"},
		{http.MethodPut, "/api/payroll/payroll_runs/1"},
		{http.MethodDelete, "/api/payroll/payroll_runs/1"},
		{http.MethodPost, "/api/payroll/runs/1/calculate"},
		{http.MethodGet, "/api/bmis/leave-requests"},
		{http.MethodPost, "/api/bmis/leave-requests"},
		{http.MethodPut, "/api/bmis/leave-requests/1"},
		{http.MethodDelete, "/api/bmis/leave-requests/1"},
		{http.MethodPost, "/api/bmis/leave-requests/1/approve"},
		{http.MethodPost, "/api/bmis/overtime-assignments/1/verify"},
		{http.MethodPost, "/api/bmis/overtime-assignments/1/lock"},
		{http.MethodGet, "/api/users"},
		{http.MethodPost, "/api/users"},
		{http.MethodPut, "/api/users/1"},
		{http.MethodDelete, "/api/users/1"},
		{http.MethodGet, "/api/roles"},
		{http.MethodPost, "/api/roles"},
		{http.MethodPut, "/api/roles/1"},
		{http.MethodDelete, "/api/roles/1"},
		{http.MethodGet, "/api/permissions"},
		{http.MethodPost, "/api/permissions"},
		{http.MethodPut, "/api/permissions/1"},
		{http.MethodDelete, "/api/permissions/1"},
		{http.MethodGet, "/api/menus"},
		{http.MethodPost, "/api/menus"},
		{http.MethodPut, "/api/menus/1"},
		{http.MethodDelete, "/api/menus/1"},
		{http.MethodGet, "/api/admin/feature-flags"},
		{http.MethodPost, "/api/admin/feature-flags"},
		{http.MethodPut, "/api/admin/feature-flags/test"},
	}
	for _, tt := range methodRoutes {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s status = %d, want %d", tt.method, tt.path, rec.Code, http.StatusUnauthorized)
			}
		})
	}
}
