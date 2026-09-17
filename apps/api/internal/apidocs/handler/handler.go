// Package handler serves the Scalar API reference and the OpenAPI document it
// renders.
package handler

import (
	"crypto/sha256"
	"encoding/base64"
	"log/slog"
	"net/http"
)

// SpecPath is where the OpenAPI document is served.
const SpecPath = "/api/v1/openapi.yaml"

// The build is pinned and checked with subresource integrity: an unpinned CDN
// URL would run whatever version is published next, on the same origin as the
// API. To upgrade, take the sha384 of dist/browser/standalone.js from the npm
// tarball of the new version.
const (
	scalarScript    = "https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.69.0/dist/browser/standalone.js"
	scalarIntegrity = "sha384-UL+pt9bcR3hCuzEybA1bAyu6yv9qkzJuYCP5N+HZPOo9ZkUXcMflxqBjC1vfDzfe"
)

// initScript turns off every feature that contacts scalar.com: the AI agent
// uploads the spec on first message, "Generate MCP" hands it to their service,
// and the default fonts come from their CDN.
const initScript = `
      Scalar.createApiReference('#app', {
        url: '` + SpecPath + `',
        withDefaultFonts: false,
        telemetry: false,
        agent: { disabled: true },
        mcp: { disabled: true },
        showDeveloperTools: 'never',
      })
    `

var page = []byte(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>HRIS API Reference</title>
  </head>
  <body>
    <div id="app"></div>
    <script src="` + scalarScript + `" integrity="` + scalarIntegrity + `" crossorigin="anonymous"></script>
    <script>` + initScript + `</script>
  </body>
</html>
`)

// contentSecurityPolicy hashes initScript at startup, so editing the script
// cannot leave a stale hash behind. Scalar injects its styles at runtime, which
// is why style-src needs 'unsafe-inline'.
var contentSecurityPolicy = func() string {
	sum := sha256.Sum256([]byte(initScript))
	return "default-src 'none'; " +
		"script-src " + scalarScript + " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'; " +
		"style-src 'unsafe-inline'; " +
		"connect-src 'self'; " +
		"img-src 'self' data:; " +
		"font-src 'self' data:; " +
		"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
}()

// Handler serves the API documentation.
type Handler struct {
	spec   []byte
	logger *slog.Logger
}

// NewHandler returns a Handler that serves spec as the OpenAPI document.
func NewHandler(spec []byte, logger *slog.Logger) *Handler {
	return &Handler{spec: spec, logger: logger}
}

// Page serves the Scalar reference page.
func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
	h.write(w, r, "text/html; charset=utf-8", page)
}

// Spec serves the OpenAPI document.
func (h *Handler) Spec(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, "application/yaml", h.spec)
}

func (h *Handler) write(w http.ResponseWriter, r *http.Request, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Revalidate so a changed spec shows up after the API restarts.
	w.Header().Set("Cache-Control", "no-cache")
	if _, err := w.Write(body); err != nil {
		h.logger.WarnContext(r.Context(), "write api docs response", "err", err)
	}
}
