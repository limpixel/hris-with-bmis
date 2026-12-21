package refdata

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestDecodeBody(t *testing.T) {
	t.Parallel()

	table := Table{Name: "payroll_approvals", Fields: []Field{
		{"employee_name", KText},
		{"status", KText},
	}}

	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "valid", body: `{"employee_name":"Rina","status":"Menunggu"}`},
		{name: "malformed json", body: `{`, wantErr: errBadBody.Error()},
		{name: "unknown field", body: `{"unknown":1}`, wantErr: "unknown field: unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequest(http.MethodPost, "/api/ref/payroll_approvals", strings.NewReader(tt.body))
			body, err := decodeBody(r, table)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("decodeBody() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeBody() error = %v", err)
			}
			if string(body["employee_name"]) != `"Rina"` {
				t.Errorf("employee_name = %s, want \"Rina\"", body["employee_name"])
			}
		})
	}
}

func TestDecodeValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    Kind
		raw     string
		want    any
		wantErr bool
	}{
		{name: "null", kind: KText, raw: "null", want: nil},
		{name: "text", kind: KText, raw: `"halo"`, want: "halo"},
		{name: "integer", kind: KInt, raw: "7", want: int64(7)},
		{name: "number", kind: KNum, raw: "12.5", want: 12.5},
		{name: "boolean", kind: KBool, raw: "true", want: true},
		{name: "json", kind: KJSON, raw: `{"x":1}`, want: []byte(`{"x":1}`)},
		{name: "text mismatch", kind: KText, raw: "1", wantErr: true},
		{name: "number mismatch", kind: KNum, raw: `"1"`, wantErr: true},
		{name: "boolean mismatch", kind: KBool, raw: `"true"`, wantErr: true},
		{name: "unsupported kind", kind: Kind(99), raw: `"x"`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := decodeValue(tt.kind, json.RawMessage(tt.raw))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("decodeValue() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeValue() error = %v", err)
			}
			switch want := tt.want.(type) {
			case []byte:
				if string(got.([]byte)) != string(want) {
					t.Errorf("decodeValue() = %s, want %s", got, want)
				}
			default:
				if got != want {
					t.Errorf("decodeValue() = %#v, want %#v", got, want)
				}
			}
		})
	}
}

func TestParseFilter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    Kind
		val     string
		want    any
		wantErr bool
	}{
		{name: "text", kind: KText, val: "2026-01", want: "2026-01"},
		{name: "integer", kind: KInt, val: "12", want: int64(12)},
		{name: "number", kind: KNum, val: "1.5", want: 1.5},
		{name: "boolean", kind: KBool, val: "true", want: true},
		{name: "bad integer", kind: KInt, val: "x", wantErr: true},
		{name: "bad number", kind: KNum, val: "x", wantErr: true},
		{name: "bad boolean", kind: KBool, val: "x", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseFilter(tt.kind, tt.val)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseFilter() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseFilter() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("parseFilter() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestHandlerUnknownTableAndInvalidInput(t *testing.T) {
	t.Parallel()

	unknown := &Handler{tables: map[string]Table{}}
	for _, tc := range []struct {
		name   string
		method string
		body   string
		call   func(*Handler, http.ResponseWriter, *http.Request)
	}{
		{name: "list", method: http.MethodGet, call: (*Handler).List},
		{name: "get", method: http.MethodGet, call: (*Handler).Get},
		{name: "create", method: http.MethodPost, body: `{}`, call: (*Handler).Create},
		{name: "update", method: http.MethodPut, body: `{}`, call: (*Handler).Update},
		{name: "delete", method: http.MethodDelete, call: (*Handler).Delete},
	} {
		t.Run("unknown table "+tc.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequest(tc.method, "/api/ref/unknown", strings.NewReader(tc.body))
			r.SetPathValue("table", "unknown")
			r.SetPathValue("id", "1")
			rec := httptest.NewRecorder()
			tc.call(unknown, rec, r)
			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}
		})
	}

	h := &Handler{
		store:  NewStore(nil),
		tables: map[string]Table{"payroll_approvals": tableByName["payroll_approvals"]},
	}
	t.Run("create malformed json", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/ref/payroll_approvals", strings.NewReader(`{`))
		r.SetPathValue("table", "payroll_approvals")
		rec := httptest.NewRecorder()
		h.Create(rec, r)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
	t.Run("create unknown field", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/ref/payroll_approvals", strings.NewReader(`{"unknown":1}`))
		r.SetPathValue("table", "payroll_approvals")
		rec := httptest.NewRecorder()
		h.Create(rec, r)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
	t.Run("update empty body", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPut, "/api/ref/payroll_approvals/1", strings.NewReader(`{}`))
		r.SetPathValue("table", "payroll_approvals")
		r.SetPathValue("id", "1")
		rec := httptest.NewRecorder()
		h.Update(rec, r)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestRespondErr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "not found", err: pgx.ErrNoRows, wantStatus: http.StatusNotFound, wantBody: "not found"},
		{name: "no fields", err: errNoFields, wantStatus: http.StatusBadRequest, wantBody: "no fields to update"},
		{name: "bad param", err: errBadParam, wantStatus: http.StatusBadRequest, wantBody: "invalid parameter"},
		{name: "bad body", err: errBadBody, wantStatus: http.StatusBadRequest, wantBody: "invalid body"},
		{name: "duplicate", err: &pgconn.PgError{Code: "23505", ConstraintName: "uniq_code"}, wantStatus: http.StatusConflict, wantBody: "duplicate: uniq_code"},
		{name: "constraint", err: &pgconn.PgError{Code: "23514", Message: "check violated"}, wantStatus: http.StatusBadRequest, wantBody: "check violated"},
		{name: "invalid uuid", err: &pgconn.PgError{Code: "22P02", Message: "invalid input syntax"}, wantStatus: http.StatusBadRequest, wantBody: "invalid input syntax"},
		{name: "invalid timestamp", err: &pgconn.PgError{Code: "22007", Message: "invalid datetime"}, wantStatus: http.StatusBadRequest, wantBody: "invalid datetime"},
		{name: "internal", err: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantBody: "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			respondErr(rec, tt.err)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if body := strings.TrimSpace(rec.Body.String()); body != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
		})
	}
}
