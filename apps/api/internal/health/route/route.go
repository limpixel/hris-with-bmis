// Package route registers the health endpoints.
package route

import (
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/health/handler"
)

// Register adds the liveness and readiness probes to mux.
func Register(mux *http.ServeMux, h *handler.Handler) {
	mux.HandleFunc("GET /api/healthz", h.Live)
	mux.HandleFunc("GET /api/readyz", h.Ready)
}
