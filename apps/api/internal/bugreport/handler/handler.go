// Package handler serves the bug report endpoint.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/domain"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/dto"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

// CreateFunc validates and stores a report. It returns a
// *domain.ValidationError when the submission breaks a rule.
type CreateFunc func(ctx context.Context, s domain.Submission) (domain.BugReport, error)

// Handler serves POST /api/v1/bug-reports.
type Handler struct {
	create CreateFunc
	rs     *httpapi.Responder
	logger *slog.Logger
}

// NewHandler returns a Handler that stores reports through create.
func NewHandler(create CreateFunc, rs *httpapi.Responder, logger *slog.Logger) *Handler {
	return &Handler{create: create, rs: rs, logger: logger}
}

// Create stores a bug report.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateBugReportRequest
	if err := decodeObject(r.Body, &req); err != nil {
		h.rs.Error(w, r, http.StatusBadRequest, "INVALID_BODY", "Request body must be a JSON object with string fields")
		return
	}

	report, err := h.create(r.Context(), domain.Submission{
		Title:       req.Title,
		Description: req.Description,
		Platform:    req.Platform,
	})
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		details := make([]httpapi.ErrorDetail, len(invalid.Fields))
		for i, f := range invalid.Fields {
			details[i] = httpapi.ErrorDetail{Field: f.Field, Code: f.Code}
		}
		h.rs.Error(w, r, http.StatusBadRequest, "VALIDATION_FAILED", "Some fields are invalid", details...)
		return
	case err != nil:
		// Only the error is logged: the report text may hold personal data.
		h.logger.ErrorContext(r.Context(), "create bug report", "err", err)
		h.rs.Error(w, r, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is temporarily unavailable")
		return
	}

	h.rs.JSON(w, r, http.StatusCreated, dto.BugReportResponse{
		ID:          report.ID,
		Title:       report.Title,
		Description: report.Description,
		Platform:    string(report.Platform),
		CreatedAt:   report.CreatedAt.UTC(),
	})
}

// decodeObject decodes exactly one JSON value from body into v.
func decodeObject(body io.Reader, v any) error {
	dec := json.NewDecoder(body)
	if err := dec.Decode(v); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after the JSON value")
	}
	return nil
}
