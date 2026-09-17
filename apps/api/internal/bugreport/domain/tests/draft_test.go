package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bugreport/domain"
)

const (
	validTitle       = "Tombol simpan"
	validDescription = "Tombol simpan tidak merespons"
)

func TestNewDraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		submission domain.Submission
		want       domain.Draft
		wantFields []domain.FieldError
	}{
		{
			name:       "accepts a valid web report",
			submission: domain.Submission{Title: validTitle, Description: validDescription, Platform: "web"},
			want:       domain.Draft{Title: validTitle, Description: validDescription, Platform: domain.PlatformWeb},
		},
		{
			name:       "accepts a valid mobile report",
			submission: domain.Submission{Title: validTitle, Description: validDescription, Platform: "mobile"},
			want:       domain.Draft{Title: validTitle, Description: validDescription, Platform: domain.PlatformMobile},
		},
		{
			name:       "trims surrounding whitespace before checking length",
			submission: domain.Submission{Title: "  Bug x \n", Description: "\t0123456789  ", Platform: "web"},
			want:       domain.Draft{Title: "Bug x", Description: "0123456789", Platform: domain.PlatformWeb},
		},
		{
			name:       "accepts the upper limits counted in characters, not bytes",
			submission: domain.Submission{Title: strings.Repeat("é", 120), Description: strings.Repeat("日", 5000), Platform: "web"},
			want:       domain.Draft{Title: strings.Repeat("é", 120), Description: strings.Repeat("日", 5000), Platform: domain.PlatformWeb},
		},
		{
			name:       "requires every field",
			submission: domain.Submission{Title: "   ", Description: "", Platform: ""},
			wantFields: []domain.FieldError{
				{Field: "title", Code: domain.CodeRequired},
				{Field: "description", Code: domain.CodeRequired},
				{Field: "platform", Code: domain.CodeRequired},
			},
		},
		{
			name:       "rejects text one character below the minimum",
			submission: domain.Submission{Title: "Bugx", Description: "012345678", Platform: "web"},
			wantFields: []domain.FieldError{
				{Field: "title", Code: domain.CodeTooShort},
				{Field: "description", Code: domain.CodeTooShort},
			},
		},
		{
			name:       "rejects text one character above the maximum",
			submission: domain.Submission{Title: strings.Repeat("a", 121), Description: strings.Repeat("a", 5001), Platform: "web"},
			wantFields: []domain.FieldError{
				{Field: "title", Code: domain.CodeTooLong},
				{Field: "description", Code: domain.CodeTooLong},
			},
		},
		{
			name:       "rejects NUL characters, which PostgreSQL text cannot store",
			submission: domain.Submission{Title: "Bug\x00 title", Description: "Deskripsi\x00 bug", Platform: "web"},
			wantFields: []domain.FieldError{
				{Field: "title", Code: domain.CodeInvalid},
				{Field: "description", Code: domain.CodeInvalid},
			},
		},
		{
			name:       "rejects an unknown platform",
			submission: domain.Submission{Title: validTitle, Description: validDescription, Platform: "Web"},
			wantFields: []domain.FieldError{{Field: "platform", Code: domain.CodeInvalid}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewDraft(tt.submission)

			if tt.wantFields == nil {
				if err != nil {
					t.Fatalf("NewDraft() unexpected error: %v", err)
				}
				if diff := cmp.Diff(tt.want, got); diff != "" {
					t.Errorf("NewDraft() mismatch (-want +got):\n%s", diff)
				}
				return
			}
			var invalid *domain.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("NewDraft() error = %v, want *domain.ValidationError", err)
			}
			if diff := cmp.Diff(tt.wantFields, invalid.Fields); diff != "" {
				t.Errorf("field errors mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
