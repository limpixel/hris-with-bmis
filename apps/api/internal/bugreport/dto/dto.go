// Package dto holds the JSON bodies of the bug report endpoint, shaped by
// apps/api/openapi.yaml.
package dto

import "time"

// CreateBugReportRequest is the body of POST /api/v1/bug-reports. Only these
// fields are read; anything else in the body is ignored.
type CreateBugReportRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Platform    string `json:"platform"`
}

// BugReportResponse is the body of a successful POST /api/v1/bug-reports.
type BugReportResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Platform    string    `json:"platform"`
	CreatedAt   time.Time `json:"created_at"`
}
