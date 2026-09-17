// Package service decides whether features are enabled.
package service

import (
	"context"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/domain"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/repository"
)

// Service answers flag questions from the database on every call. There is no
// in-memory cache, so every API instance agrees as soon as a row changes.
type Service struct {
	repo *repository.Repository
}

// New returns a Service backed by repo.
func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// Enabled reports whether key is enabled. A flag without a row is disabled, so
// a feature stays dark until someone enables it on purpose.
func (s *Service) Enabled(ctx context.Context, key domain.Key) (bool, error) {
	states, err := s.repo.States(ctx, []domain.Key{key})
	if err != nil {
		return false, err
	}
	return states[key], nil
}

// List reports every known flag, disabled when its row is missing. Rows the
// code does not know about are left out.
func (s *Service) List(ctx context.Context) (map[domain.Key]bool, error) {
	known := domain.Known()
	states, err := s.repo.States(ctx, known)
	if err != nil {
		return nil, err
	}
	flags := make(map[domain.Key]bool, len(known))
	for _, key := range known {
		flags[key] = states[key]
	}
	return flags, nil
}
