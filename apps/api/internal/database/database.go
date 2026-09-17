// Package database opens connections to PostgreSQL.
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// Server-side limits applied to every API connection unless the connection
// string already sets them. A runaway query or a transaction left open by a
// crashed request would otherwise hold locks and block VACUUM indefinitely.
var apiRuntimeParams = map[string]string{
	"statement_timeout":                   "30s",
	"idle_in_transaction_session_timeout": "60s",
}

// Migrations may legitimately run for a long time (a backfill, an index
// build), so they get no statement timeout. They must not queue for a lock
// instead: DDL waiting on a busy table blocks every query that arrives after
// it, which stalls the API for as long as the wait lasts.
var migrationRuntimeParams = map[string]string{
	"statement_timeout": "0",
	"lock_timeout":      "10s",
}

// errInvalidURL replaces pgx's parse error, which redacts the password from
// the connection string only on a best-effort basis.
var errInvalidURL = errors.New("DATABASE_URL is not a valid PostgreSQL connection string")

// NewPool returns a pool for the PostgreSQL database at url. It does not
// connect: connections open on first use, so the API can start and report
// the database as not ready instead of refusing to boot.
func NewPool(url string, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errInvalidURL
	}
	cfg.MaxConns = maxConns
	cfg.MaxConnIdleTime = 5 * time.Minute
	applyDefaults(cfg.ConnConfig, apiRuntimeParams)

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	return pool, nil
}

// OpenForMigrations returns the database/sql handle the migration tool needs,
// with session settings suited to schema changes. Like NewPool, it does not
// connect.
func OpenForMigrations(url string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, errInvalidURL
	}
	applyDefaults(cfg, migrationRuntimeParams)
	return stdlib.OpenDB(*cfg), nil
}

func applyDefaults(cfg *pgx.ConnConfig, params map[string]string) {
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}
	for name, value := range params {
		if _, set := cfg.RuntimeParams[name]; !set {
			cfg.RuntimeParams[name] = value
		}
	}
}
