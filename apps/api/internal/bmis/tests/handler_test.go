package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bmis"
)

func TestAttendanceRecapValidation(t *testing.T) {
	t.Parallel()

	h := bmis.NewHandler(nil)

	tests := []struct {
		name string
		url  string
		want int
	}{
		{name: "missing period", url: "/api/bmis/attendance-recap", want: http.StatusBadRequest},
		{name: "invalid period", url: "/api/bmis/attendance-recap?period=2026-13", want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.AttendanceRecap(rec, httptest.NewRequest(http.MethodGet, tt.url, nil))

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
