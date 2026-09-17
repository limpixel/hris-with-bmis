// Package handler serves the feature flag list and gates other modules' routes
// behind a flag.
package handler

import (
	"context"
	"log/slog"
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/domain"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/dto"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

// ListFunc reports the state of every known flag.
type ListFunc func(ctx context.Context) (map[domain.Key]bool, error)

// EnabledFunc reports whether one flag is enabled.
type EnabledFunc func(ctx context.Context, key domain.Key) (bool, error)

// Handler serves GET /api/v1/feature-flags.
type Handler struct {
	list   ListFunc
	rs     *httpapi.Responder
	logger *slog.Logger
}

// NewHandler returns a Handler that reads flags through list.
func NewHandler(list ListFunc, rs *httpapi.Responder, logger *slog.Logger) *Handler {
	return &Handler{list: list, rs: rs, logger: logger}
}

// List reports every known flag so clients can hide menus of disabled features.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	flags, err := h.list(r.Context())
	if err != nil {
		h.logger.WarnContext(r.Context(), "list feature flags", "err", err)
		h.rs.Error(w, r, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is temporarily unavailable")
		return
	}
	body := dto.FeatureFlagsResponse{Flags: make(map[string]bool, len(flags))}
	for key, enabled := range flags {
		body.Flags[string(key)] = enabled
	}
	h.rs.JSON(w, r, http.StatusOK, body)
}

// Gate rejects requests to features whose flag is disabled. It is the only
// place a flag is enforced; clients hide menus only for convenience.
type Gate struct {
	enabled EnabledFunc
	rs      *httpapi.Responder
	logger  *slog.Logger
}

// NewGate returns a Gate that reads flags through enabled.
func NewGate(enabled EnabledFunc, rs *httpapi.Responder, logger *slog.Logger) *Gate {
	return &Gate{enabled: enabled, rs: rs, logger: logger}
}

// Require returns middleware that serves next only while key is enabled. The
// flag is read on every request, so switching it off takes effect at once on
// every API instance.
func (g *Gate) Require(key domain.Key) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			enabled, err := g.enabled(r.Context(), key)
			if err != nil {
				// Serving a feature whose flag is unknown could expose one that
				// was switched off, so fail closed.
				g.logger.WarnContext(r.Context(), "read feature flag", "flag", string(key), "err", err)
				g.rs.Error(w, r, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is temporarily unavailable")
				return
			}
			if !enabled {
				g.rs.Error(w, r, http.StatusNotFound, "FEATURE_DISABLED", "This feature is not available")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
