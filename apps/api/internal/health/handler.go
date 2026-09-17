// Package health serves the liveness and readiness probes.
package health

import (
	"context"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"time"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

// Check reports whether a dependency is usable. A nil error means healthy.
type Check func(ctx context.Context) error

// Handler serves the health endpoints.
type Handler struct {
	checks  map[string]Check
	timeout time.Duration
	rs      *httpapi.Responder
	logger  *slog.Logger
}

// NewHandler returns a Handler that runs checks, keyed by dependency name, on
// every readiness request.
func NewHandler(checks map[string]Check, rs *httpapi.Responder, logger *slog.Logger) *Handler {
	return &Handler{
		checks:  checks,
		timeout: 2 * time.Second,
		rs:      rs,
		logger:  logger,
	}
}

type livenessResponse struct {
	Status string `json:"status"`
}

type readinessResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// Live reports that the process is up. It deliberately checks no dependency:
// a Redis outage should stop traffic, not restart the process.
func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	h.rs.JSON(w, r, http.StatusOK, livenessResponse{Status: "ok"})
}

// Ready reports whether every dependency is reachable.
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	passed := make(map[string]string, len(h.checks))
	var failed []httpapi.ErrorDetail
	for _, name := range slices.Sorted(maps.Keys(h.checks)) {
		if err := h.checks[name](ctx); err != nil {
			h.logger.WarnContext(ctx, "readiness check failed", "check", name, "err", err)
			failed = append(failed, httpapi.ErrorDetail{Field: name, Code: "UNAVAILABLE"})
			continue
		}
		passed[name] = "ok"
	}

	if len(failed) > 0 {
		h.rs.Error(w, r, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is not ready", failed...)
		return
	}
	h.rs.JSON(w, r, http.StatusOK, readinessResponse{Status: "ok", Checks: passed})
}
