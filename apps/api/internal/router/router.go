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

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/health"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

const maxRequestBody = 1 << 20

// New returns the API handler.
func New(rdb *redis.Client, db *pgxpool.Pool, logger *slog.Logger) http.Handler {
	rs := httpapi.NewResponder(logger)
	healthHandler := health.NewHandler(map[string]health.Check{
		"postgres": db.Ping,
		"redis":    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
	}, rs, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", healthHandler.Live)
	mux.HandleFunc("GET /api/readyz", healthHandler.Ready)
	mux.HandleFunc("/", rs.NotFound)

	return httpapi.Chain(mux,
		httpapi.RequestID,
		httpapi.AccessLog(logger),
		httpapi.Recover(rs, logger),
		httpapi.LimitBody(maxRequestBody),
	)
}
