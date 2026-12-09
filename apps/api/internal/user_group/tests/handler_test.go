package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/user_group"
)

func TestHandlerValidation(t *testing.T) {
	t.Parallel()

	h := user_group.NewHandler(nil)

	tests := []struct {
		name   string
		method string
		body   string
		id     string
		call   func(http.ResponseWriter, *http.Request)
		want   int
	}{
		{name: "get with non-numeric id", method: http.MethodGet, id: "abc", call: h.Get, want: http.StatusBadRequest},
		{name: "update with non-numeric id", method: http.MethodPut, id: "abc", call: h.Update, want: http.StatusBadRequest},
		{name: "delete with non-numeric id", method: http.MethodDelete, id: "abc", call: h.Delete, want: http.StatusBadRequest},
		{name: "create without nama_group", method: http.MethodPost, body: `{}`, call: h.Create, want: http.StatusBadRequest},
		{name: "update without nama_group", method: http.MethodPut, id: "1", body: `{}`, call: h.Update, want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(tt.method, "/api/user-groups", strings.NewReader(tt.body))
			req.SetPathValue("id", tt.id)
			rec := httptest.NewRecorder()

			tt.call(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
