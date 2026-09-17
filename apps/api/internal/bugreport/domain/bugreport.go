// Package domain holds bug reports and the rules a report must follow.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Platform is the client app a report was sent from.
type Platform string

// Platforms a report can come from. bug_reports.platform checks the same set.
const (
	PlatformWeb    Platform = "web"
	PlatformMobile Platform = "mobile"
)

// Length limits in characters. The bug_reports check constraints use the same
// values, so a report that passes here is never rejected by the database.
const (
	MinTitleLength       = 5
	MaxTitleLength       = 120
	MinDescriptionLength = 10
	MaxDescriptionLength = 5000
)

// Field error codes, sent to clients in error.details.
const (
	CodeRequired = "REQUIRED"
	CodeTooShort = "TOO_SHORT"
	CodeTooLong  = "TOO_LONG"
	CodeInvalid  = "INVALID"
)

// FieldError names a field that breaks a rule.
type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists every field that breaks a rule, so a client can show
// all of them at once.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "invalid bug report"
}

// Submission is a report as the client sent it, before validation.
type Submission struct {
	Title       string
	Description string
	Platform    string
}

// Draft is a report that follows every rule and is not stored yet.
type Draft struct {
	Title       string
	Description string
	Platform    Platform
}

// BugReport is a stored report.
type BugReport struct {
	ID          string
	Title       string
	Description string
	Platform    Platform
	CreatedAt   time.Time
}

// NewDraft trims the text fields and checks every rule. It returns a
// *ValidationError listing each field that breaks one.
func NewDraft(s Submission) (Draft, error) {
	d := Draft{
		Title:       strings.TrimSpace(s.Title),
		Description: strings.TrimSpace(s.Description),
		Platform:    Platform(s.Platform),
	}

	var fields []FieldError
	if code := checkText(d.Title, MinTitleLength, MaxTitleLength); code != "" {
		fields = append(fields, FieldError{Field: "title", Code: code})
	}
	if code := checkText(d.Description, MinDescriptionLength, MaxDescriptionLength); code != "" {
		fields = append(fields, FieldError{Field: "description", Code: code})
	}
	switch d.Platform {
	case PlatformWeb, PlatformMobile:
	case "":
		fields = append(fields, FieldError{Field: "platform", Code: CodeRequired})
	default:
		fields = append(fields, FieldError{Field: "platform", Code: CodeInvalid})
	}

	if len(fields) > 0 {
		return Draft{}, &ValidationError{Fields: fields}
	}
	return d, nil
}

// checkText returns the code of the first rule s breaks, or "" when it breaks none.
func checkText(s string, minLength, maxLength int) string {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return CodeRequired
	case strings.ContainsRune(s, 0):
		// PostgreSQL text cannot hold NUL, so the insert would fail as a server error.
		return CodeInvalid
	case n < minLength:
		return CodeTooShort
	case n > maxLength:
		return CodeTooLong
	default:
		return ""
	}
}
