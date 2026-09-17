package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/domain"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/handler"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

const validBody = `{"title":"Tombol simpan","description":"Tombol simpan tidak merespons","platform":"web"}`

// storedAt is in a non-UTC zone to prove the response is converted to UTC.
var storedAt = time.Date(2026, 9, 17, 15, 4, 5, 0, time.FixedZone("WIB", 7*60*60))

func stored(_ context.Context, s domain.Submission) (domain.BugReport, error) {
	return domain.BugReport{
		ID:          "0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b",
		Title:       s.Title,
		Description: s.Description,
		Platform:    domain.Platform(s.Platform),
		CreatedAt:   storedAt,
	}, nil
}

func errorBody(code, message string, details ...map[string]any) map[string]any {
	body := map[string]any{"code": code, "message": message, "request_id": "test-request"}
	if len(details) > 0 {
		list := make([]any, len(details))
		for i, d := range details {
			list[i] = d
		}
		body["details"] = list
	}
	return map[string]any{"error": body}
}

func TestCreate(t *testing.T) {
	t.Parallel()

	invalidBody := errorBody("INVALID_BODY", "Request body must be a JSON object with string fields")

	tests := []struct {
		name           string
		body           string
		create         handler.CreateFunc
		wantStatus     int
		wantBody       map[string]any
		wantSubmission *domain.Submission
	}{
		{
			name:       "stores a report and returns it",
			body:       validBody,
			create:     stored,
			wantStatus: http.StatusCreated,
			wantBody: map[string]any{
				"id":          "0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b",
				"title":       "Tombol simpan",
				"description": "Tombol simpan tidak merespons",
				"platform":    "web",
				"created_at":  "2026-09-17T08:04:05Z",
			},
			wantSubmission: &domain.Submission{Title: "Tombol simpan", Description: "Tombol simpan tidak merespons", Platform: "web"},
		},
		{
			name:   "ignores fields it does not know",
			body:   `{"title":"Tombol simpan","description":"Tombol simpan tidak merespons","platform":"web","severity":"high"}`,
			create: stored,
			// Only the status matters here; the body is covered above.
			wantStatus: http.StatusCreated,
		},
		{
			name: "lists every invalid field",
			body: `{"title":"Bug","platform":"desktop"}`,
			create: func(context.Context, domain.Submission) (domain.BugReport, error) {
				return domain.BugReport{}, &domain.ValidationError{Fields: []domain.FieldError{
					{Field: "title", Code: domain.CodeTooShort},
					{Field: "description", Code: domain.CodeRequired},
					{Field: "platform", Code: domain.CodeInvalid},
				}}
			},
			wantStatus: http.StatusBadRequest,
			wantBody: errorBody("VALIDATION_FAILED", "Some fields are invalid",
				map[string]any{"field": "title", "code": "TOO_SHORT"},
				map[string]any{"field": "description", "code": "REQUIRED"},
				map[string]any{"field": "platform", "code": "INVALID"},
			),
		},
		{name: "rejects a body that is not JSON", body: `title=Bug`, wantStatus: http.StatusBadRequest, wantBody: invalidBody},
		{name: "rejects an empty body", body: ``, wantStatus: http.StatusBadRequest, wantBody: invalidBody},
		{name: "rejects a JSON array", body: `[]`, wantStatus: http.StatusBadRequest, wantBody: invalidBody},
		{name: "rejects a field of the wrong type", body: `{"title":5}`, wantStatus: http.StatusBadRequest, wantBody: invalidBody},
		{name: "rejects data after the JSON object", body: validBody + `{}`, wantStatus: http.StatusBadRequest, wantBody: invalidBody},
		{
			name: "reports the database as unavailable when the report cannot be stored",
			body: validBody,
			create: func(context.Context, domain.Submission) (domain.BugReport, error) {
				return domain.BugReport{}, errors.New("connection refused")
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   errorBody("DEPENDENCY_UNAVAILABLE", "Service is temporarily unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var submissions []domain.Submission
			create := func(ctx context.Context, s domain.Submission) (domain.BugReport, error) {
				submissions = append(submissions, s)
				if tt.create == nil {
					t.Error("create called for a request that should be rejected first")
					return domain.BugReport{}, errors.New("unexpected call")
				}
				return tt.create(ctx, s)
			}
			logger := slog.New(slog.DiscardHandler)
			h := handler.NewHandler(create, httpapi.NewResponder(logger), logger)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set(httpapi.RequestIDHeader, "test-request")
			rec := httptest.NewRecorder()

			httpapi.RequestID(http.HandlerFunc(h.Create)).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != nil {
				var got map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode body %q: %v", rec.Body.String(), err)
				}
				if diff := cmp.Diff(tt.wantBody, got); diff != "" {
					t.Errorf("body mismatch (-want +got):\n%s", diff)
				}
			}
			if tt.wantSubmission != nil {
				if diff := cmp.Diff([]domain.Submission{*tt.wantSubmission}, submissions); diff != "" {
					t.Errorf("submissions mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}
