// Package repository reads feature flags from PostgreSQL.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/domain"
)

// Flag is one feature_flags row for the admin screen.
type Flag struct {
	Key         string    `json:"key"`
	Enabled     bool      `json:"enabled"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ListAll returns every stored flag, including flags not compiled into domain.Known.
func (r *Repository) ListAll(ctx context.Context) ([]Flag, error) {
	rows, err := r.db.Query(ctx, "SELECT key, enabled, description, updated_at FROM feature_flags ORDER BY key")
	if err != nil {
		return nil, fmt.Errorf("query all feature flags: %w", err)
	}
	defer rows.Close()

	var flags []Flag
	for rows.Next() {
		var f Flag
		if err := rows.Scan(&f.Key, &f.Enabled, &f.Description, &f.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan feature flag: %w", err)
		}
		flags = append(flags, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read all feature flags: %w", err)
	}
	return flags, nil
}

// Upsert inserts a new flag or updates enabled/description of an existing one.
// An empty description keeps the existing description on update.
func (r *Repository) Upsert(ctx context.Context, key, description string, enabled bool) (Flag, error) {
	var f Flag
	err := r.db.QueryRow(ctx, `
		INSERT INTO feature_flags (key, enabled, description, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (key) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			description = CASE WHEN EXCLUDED.description <> '' THEN EXCLUDED.description ELSE feature_flags.description END,
			updated_at = now()
		RETURNING key, enabled, description, updated_at`, key, enabled, description).
		Scan(&f.Key, &f.Enabled, &f.Description, &f.UpdatedAt)
	if err != nil {
		return Flag{}, fmt.Errorf("upsert feature flag: %w", err)
	}
	return f, nil
}

// Repository reads the feature_flags table.
type Repository struct {
	db *pgxpool.Pool
}

// New returns a Repository backed by db.
func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// States returns the stored state of each key that has a row. Keys without a
// row are absent from the result.
func (r *Repository) States(ctx context.Context, keys []domain.Key) (map[domain.Key]bool, error) {
	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = string(key)
	}
	rows, err := r.db.Query(ctx, "SELECT key, enabled FROM feature_flags WHERE key = ANY($1)", names)
	if err != nil {
		return nil, fmt.Errorf("query feature flags: %w", err)
	}
	defer rows.Close()

	states := make(map[domain.Key]bool, len(keys))
	for rows.Next() {
		var (
			key     string
			enabled bool
		)
		if err := rows.Scan(&key, &enabled); err != nil {
			return nil, fmt.Errorf("scan feature flag: %w", err)
		}
		states[domain.Key(key)] = enabled
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read feature flags: %w", err)
	}
	return states, nil
}
