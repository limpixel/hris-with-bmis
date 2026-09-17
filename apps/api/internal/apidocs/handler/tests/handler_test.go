package handler_test

import (
	"crypto/sha256"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/apidocs/handler"
)

func newHandler() *handler.Handler {
	return handler.NewHandler([]byte("openapi: 3.1.0\n"), slog.New(slog.DiscardHandler))
}

func TestPage(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	newHandler().Page(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/docs", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	body := rec.Body.String()

	t.Run("loads a pinned scalar build with subresource integrity", func(t *testing.T) {
		t.Parallel()

		if !regexp.MustCompile(`<script src="https://cdn\.jsdelivr\.net/npm/@scalar/api-reference@\d+\.\d+\.\d+/[^"]+" integrity="sha384-[^"]+" crossorigin="anonymous"></script>`).MatchString(body) {
			t.Errorf("body has no pinned scalar script with integrity:\n%s", body)
		}
	})

	t.Run("points scalar at the served spec", func(t *testing.T) {
		t.Parallel()

		if !strings.Contains(body, "url: '/api/v1/openapi.yaml'") {
			t.Errorf("body does not load /api/v1/openapi.yaml:\n%s", body)
		}
	})

	t.Run("allows only its own inline script", func(t *testing.T) {
		t.Parallel()

		csp := rec.Header().Get("Content-Security-Policy")
		inline := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindStringSubmatch(body)
		if inline == nil {
			t.Fatalf("body has no inline script:\n%s", body)
		}
		sum := sha256.Sum256([]byte(inline[1]))
		want := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
		for _, directive := range []string{"default-src 'none'", "connect-src 'self'", "frame-ancestors 'none'", want} {
			if !strings.Contains(csp, directive) {
				t.Errorf("Content-Security-Policy = %q, want it to contain %q", csp, directive)
			}
		}
	})
}

func TestSpec(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	newHandler().Spec(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/openapi.yaml", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/yaml" {
		t.Errorf("Content-Type = %q, want application/yaml", got)
	}
	if got := rec.Body.String(); got != "openapi: 3.1.0\n" {
		t.Errorf("body = %q, want the spec passed to NewHandler", got)
	}
}
