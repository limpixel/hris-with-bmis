// Package route registers the health endpoints.
package route

import (
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/health/handler"
)

// Register adds the liveness and readiness probes to mux. They stay outside
// /api/v1 so probe URLs do not change when the API version does (ADR-0002).
func Register(mux *http.ServeMux, h *handler.Handler) {
	mux.HandleFunc("GET /api/healthz", h.Live)
	mux.HandleFunc("GET /api/readyz", h.Ready)
}
