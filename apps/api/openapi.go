// Package api embeds the OpenAPI document so the binary serves the exact
// contract it was built from.
package api

import _ "embed"

// OpenAPISpec is the content of openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
