// Package route registers the API documentation endpoints.
package route

import (
	"net/http"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/apidocs/handler"
)

// Register adds the Scalar reference page and the OpenAPI document to mux. Both
// sit under /api/v1 because the document describes version 1 (ADR-0002).
func Register(mux *http.ServeMux, h *handler.Handler) {
	mux.HandleFunc("GET /api/v1/docs", h.Page)
	mux.HandleFunc("GET "+handler.SpecPath, h.Spec)
}
