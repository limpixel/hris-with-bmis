// Package router assembles every route and middleware into the API's
// http.Handler. It lives outside cmd/api so tests can build the exact handler
// the binary serves.
package router

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	api "gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api"
	apidocshandler "gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/apidocs/handler"
	apidocsroute "gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/apidocs/route"
	healthhandler "gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/health/handler"
	healthroute "gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/health/route"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

const maxRequestBody = 1 << 20

// New returns the API handler. apiDocs adds the Scalar reference at /api/v1/docs.
func New(rdb *redis.Client, db *pgxpool.Pool, logger *slog.Logger, apiDocs bool) http.Handler {
	rs := httpapi.NewResponder(logger)
	healthHandler := healthhandler.NewHandler(map[string]healthhandler.Check{
		"postgres": db.Ping,
		"redis":    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
	}, rs, logger)

	mux := http.NewServeMux()
	healthroute.Register(mux, healthHandler)
	if apiDocs {
		apidocsroute.Register(mux, apidocshandler.NewHandler(api.OpenAPISpec, logger))
	}
	mux.HandleFunc("/", rs.NotFound)

	return httpapi.Chain(mux,
		httpapi.RequestID,
		httpapi.AccessLog(logger),
		httpapi.Recover(rs, logger),
		httpapi.LimitBody(maxRequestBody),
	)
}
