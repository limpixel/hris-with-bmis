// Package config loads and validates the API process configuration.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
)

// Config is the validated configuration for the API process.
type Config struct {
	Env           string
	HTTPAddr      string
	LogLevel      slog.Level
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	// DatabaseURL is a PostgreSQL connection string. It holds the database
	// password, so it must never be logged.
	DatabaseURL      string
	DatabaseMaxConns int32
	// APIDocsEnabled serves the Scalar reference and the OpenAPI document. It
	// defaults to on only in development, because the spec maps every endpoint.
	APIDocsEnabled bool
}

var allowedEnvs = map[string]bool{
	"development": true,
	"staging":     true,
	"production":  true,
}

// Load builds a Config from getenv. It takes a lookup function instead of
// calling os.Getenv so tests do not have to mutate the process environment.
// Every problem is reported at once so a misconfigured deploy fails in one go.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Env:           valueOr(getenv("APP_ENV"), "development"),
		HTTPAddr:      valueOr(getenv("HTTP_ADDR"), ":8080"),
		RedisAddr:     getenv("REDIS_ADDR"),
		RedisPassword: getenv("REDIS_PASSWORD"),
	}

	var errs []error
	if !allowedEnvs[cfg.Env] {
		errs = append(errs, fmt.Errorf("APP_ENV %q must be development, staging, or production", cfg.Env))
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(valueOr(getenv("LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	if cfg.RedisAddr == "" {
		errs = append(errs, errors.New("REDIS_ADDR is required"))
	}
	// An unauthenticated Redis outside a developer machine is an open door to
	// session and cache data.
	if cfg.Env != "development" && cfg.RedisPassword == "" {
		errs = append(errs, errors.New("REDIS_PASSWORD is required outside development"))
	}
	db, err := strconv.Atoi(valueOr(getenv("REDIS_DB"), "0"))
	if err != nil || db < 0 {
		errs = append(errs, errors.New("REDIS_DB must be a non-negative integer"))
	}
	cfg.RedisDB = db

	cfg.DatabaseURL = getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	maxConns, err := strconv.ParseInt(valueOr(getenv("DATABASE_MAX_CONNS"), "10"), 10, 32)
	if err != nil || maxConns < 1 {
		errs = append(errs, errors.New("DATABASE_MAX_CONNS must be a positive integer"))
	}
	cfg.DatabaseMaxConns = int32(maxConns)

	docs, err := strconv.ParseBool(valueOr(getenv("API_DOCS_ENABLED"), strconv.FormatBool(cfg.Env == "development")))
	if err != nil {
		errs = append(errs, errors.New("API_DOCS_ENABLED must be true or false"))
	}
	cfg.APIDocsEnabled = docs

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

// MigrationConfig is the validated configuration for the migrate command,
// which needs only the database.
type MigrationConfig struct {
	DatabaseURL string
}

// LoadMigration builds a MigrationConfig from getenv.
func LoadMigration(getenv func(string) string) (MigrationConfig, error) {
	cfg := MigrationConfig{DatabaseURL: getenv("DATABASE_URL")}
	if cfg.DatabaseURL == "" {
		return MigrationConfig{}, errors.New("load config: DATABASE_URL is required")
	}
	return cfg, nil
}
