// Package dto holds the JSON bodies of the health endpoints, shaped by
// apps/api/openapi.yaml.
package dto

// LivenessResponse is the body of GET /api/healthz.
type LivenessResponse struct {
	Status string `json:"status"`
}

// ReadinessResponse is the body of a successful GET /api/readyz.
type ReadinessResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}
