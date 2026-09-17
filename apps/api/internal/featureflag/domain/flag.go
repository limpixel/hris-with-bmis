// Package domain names the feature flags the API knows about.
package domain

// Key identifies a feature flag. It is the primary key of feature_flags.
type Key string

// BugReport gates the bug report form and POST /api/v1/bug-reports.
const BugReport Key = "bug_report"

// Known returns every flag the API reports and checks. A new flag is added
// here, to the FeatureFlags schema in openapi.yaml, and to a migration that
// inserts its row disabled.
func Known() []Key {
	return []Key{BugReport}
}
