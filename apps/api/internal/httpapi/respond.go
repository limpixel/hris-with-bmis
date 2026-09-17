// Package httpapi holds the HTTP plumbing shared by every feature handler:
// response encoding, the error envelope, middleware, and server settings.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorDetail points at the specific part of a request or dependency that
// caused an error.
type ErrorDetail struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Details   []ErrorDetail `json:"details,omitempty"`
	RequestID string        `json:"request_id"`
}

// Responder writes JSON responses in the shape defined by
// apps/api/openapi.yaml.
type Responder struct {
	logger *slog.Logger
}

// NewResponder returns a Responder that reports write failures to logger.
func NewResponder(logger *slog.Logger) *Responder {
	return &Responder{logger: logger}
}

// JSON writes v as the response body with the given status.
func (rs *Responder) JSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		rs.logger.ErrorContext(r.Context(), "encode response", "err", err)
		rs.Error(w, r, http.StatusInternalServerError, "INTERNAL", "Something went wrong")
		return
	}
	rs.write(w, r, status, body)
}

// Error writes the uniform error envelope. message must be safe to show to
// end users; internal detail belongs in the server log instead.
func (rs *Responder) Error(w http.ResponseWriter, r *http.Request, status int, code, message string, details ...ErrorDetail) {
	body, err := json.Marshal(errorEnvelope{Error: errorBody{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: RequestIDFrom(r.Context()),
	}})
	if err != nil {
		// The envelope contains only strings, so this is unreachable in
		// practice; fall back to a status-only response rather than recurse.
		rs.logger.ErrorContext(r.Context(), "encode error response", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	rs.write(w, r, status, body)
}

// NotFound is the catch-all handler for unregistered routes.
func (rs *Responder) NotFound(w http.ResponseWriter, r *http.Request) {
	rs.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Resource not found")
}

func (rs *Responder) write(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		// Usually the client went away; the status is already sent, so logging
		// is the only thing left to do.
		rs.logger.WarnContext(r.Context(), "write response body", "err", err)
	}
}
