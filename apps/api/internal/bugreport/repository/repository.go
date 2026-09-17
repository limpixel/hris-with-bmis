// Package repository stores bug reports in PostgreSQL.
package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/domain"
)

// Repository writes the bug_reports table.
type Repository struct {
	db *pgxpool.Pool
}

// New returns a Repository backed by db.
func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Insert stores d. The database assigns the ID and creation time.
func (r *Repository) Insert(ctx context.Context, d domain.Draft) (domain.BugReport, error) {
	report := domain.BugReport{Title: d.Title, Description: d.Description, Platform: d.Platform}
	err := r.db.QueryRow(ctx,
		"INSERT INTO bug_reports (title, description, platform) VALUES ($1, $2, $3) RETURNING id::text, created_at",
		d.Title, d.Description, string(d.Platform),
	).Scan(&report.ID, &report.CreatedAt)
	if err != nil {
		return domain.BugReport{}, fmt.Errorf("insert bug report: %w", err)
	}
	return report, nil
}
