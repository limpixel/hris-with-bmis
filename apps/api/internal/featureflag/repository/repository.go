// Package repository reads feature flags from PostgreSQL.
package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/domain"
)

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
