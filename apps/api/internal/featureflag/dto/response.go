// Package dto holds the JSON bodies of the feature flag endpoints, shaped by
// apps/api/openapi.yaml.
package dto

// FeatureFlagsResponse is the body of GET /api/v1/feature-flags.
type FeatureFlagsResponse struct {
	Flags map[string]bool `json:"flags"`
}
