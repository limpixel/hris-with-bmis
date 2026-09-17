// Package route registers the bug report endpoint.
package route

import (
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/handler"
)

// Register adds the bug report endpoint to mux, wrapped in gated. router.New
// decides which feature flag gated checks, so this module does not import the
// featureflag module.
func Register(mux *http.ServeMux, h *handler.Handler, gated func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/bug-reports", gated(http.HandlerFunc(h.Create)))
}
