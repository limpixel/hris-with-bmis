// Package migrations holds the SQL schema migrations and embeds them into the
// binaries that apply them.
package migrations

import "embed"

// FS holds every migration file. The pattern is * rather than *.sql so the
// package builds before the first migration exists; only *.sql files named
// <version>_<name>.sql are treated as migrations.
//
//go:embed *
var FS embed.FS
