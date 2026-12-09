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
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	// DataEncryptionKey protects NIK, NPWP, and bank account values. The
	// secure endpoints return 503 when it is empty instead of storing secrets
	// in plain text.
	DataEncryptionKey string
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
	var errs []error

	cfg := Config{
		Env:               valueOr(getenv("APP_ENV"), "development"),
		HTTPAddr:          valueOr(getenv("HTTP_ADDR"), ":8080"),
		RedisAddr:         getenv("REDIS_ADDR"),
		RedisPassword:     getenv("REDIS_PASSWORD"),
		DBHost:            getenv("DB_HOST"),
		DBPort:            getenv("DB_PORT"),
		DBUser:            getenv("DB_USER"),
		DBPassword:        getenv("DB_PASSWORD"),
		DBName:            getenv("DB_NAME"),
		DataEncryptionKey: getenv("DATA_ENCRYPTION_KEY"),
	}

	// Parse LogLevel dari env ke slog.Level
	logLevelStr := valueOr(getenv("LOG_LEVEL"), "info")
	if err := cfg.LogLevel.UnmarshalText([]byte(logLevelStr)); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}

	// Validasi environment
	if !allowedEnvs[cfg.Env] {
		errs = append(errs, fmt.Errorf("APP_ENV %q must be development, staging, or production", cfg.Env))
	}

	// Redis konfigurasi
	if cfg.RedisAddr == "" {
		errs = append(errs, errors.New("REDIS_ADDR is required"))
	}
	// An unauthenticated Redis outside a developer machine is an open door to
	// session and cache data.
	if cfg.Env != "development" && cfg.RedisPassword == "" {
		errs = append(errs, errors.New("REDIS_PASSWORD is required outside development"))
	}

	// REDIS_DB
	redisDB, err := strconv.Atoi(valueOr(getenv("REDIS_DB"), "0"))
	if err != nil {
		errs = append(errs, fmt.Errorf("REDIS_DB: %w", err))
	} else if redisDB < 0 {
		errs = append(errs, errors.New("REDIS_DB must be a non-negative integer"))
	}
	cfg.RedisDB = redisDB

	// DB CONNECTION
	// Validasi DBHost, DBUser, DBName bukan kosong di production
	if cfg.Env != "development" && (cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "") {
		errs = append(errs, errors.New("DB_HOST, DB_USER, and DBName are required outside development"))
	}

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
