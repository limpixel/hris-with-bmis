// Package route registers the feature flag endpoints.
package route

import (
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/handler"
)

// Register adds the feature flag list to mux.
func Register(mux *http.ServeMux, h *handler.Handler) {
	mux.HandleFunc("GET /api/v1/feature-flags", h.List)
}
