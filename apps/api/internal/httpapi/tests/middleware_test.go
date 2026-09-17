package httpapi_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

func TestRequestID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		incoming string
		wantSame bool
	}{
		{name: "reuses a well-formed incoming id", incoming: "01J8XQ-abc_1.2", wantSame: true},
		{name: "generates an id when none is sent", incoming: ""},
		{name: "replaces an id with unsafe characters", incoming: "abc\ninjected: 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var seen string
			h := httpapi.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				seen = httpapi.RequestIDFrom(r.Context())
			}))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if tt.incoming != "" {
				req.Header.Set(httpapi.RequestIDHeader, tt.incoming)
			}
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			got := rec.Header().Get(httpapi.RequestIDHeader)
			if got == "" {
				t.Fatal("response has no request id header")
			}
			if got != seen {
				t.Errorf("header id = %q, context id = %q, want equal", got, seen)
			}
			if tt.wantSame && got != tt.incoming {
				t.Errorf("request id = %q, want incoming %q", got, tt.incoming)
			}
			if !tt.wantSame && got == tt.incoming {
				t.Errorf("request id = %q, want a newly generated id", got)
			}
		})
	}
}

func TestRecover(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)
	h := httpapi.Chain(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }),
		httpapi.RequestID,
		httpapi.Recover(httpapi.NewResponder(logger), logger),
	)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "INTERNAL" {
		t.Errorf("error code = %q, want INTERNAL", body.Error.Code)
	}
	if body.Error.RequestID != rec.Header().Get(httpapi.RequestIDHeader) {
		t.Errorf("body request_id = %q, want header value %q", body.Error.RequestID, rec.Header().Get(httpapi.RequestIDHeader))
	}
}
