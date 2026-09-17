// Package service validates and stores bug reports.
package service

import (
	"context"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/domain"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/repository"
)

// Service creates bug reports.
type Service struct {
	repo *repository.Repository
}

// New returns a Service backed by repo.
func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// Create validates s and stores it. It returns a *domain.ValidationError when
// s breaks a rule, without touching the database.
func (s *Service) Create(ctx context.Context, submission domain.Submission) (domain.BugReport, error) {
	draft, err := domain.NewDraft(submission)
	if err != nil {
		return domain.BugReport{}, err
	}
	return s.repo.Insert(ctx, draft)
}
