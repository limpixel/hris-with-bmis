-- Forward only. Once merged, never edit this file: write a new migration.
-- One change per file. See apps/api/migrations/README.md.

-- +goose Up
-- Disabled on purpose: POST /api/v1/bug-reports is anonymous and has no rate limit, so it must not
-- be enabled outside development before authentication exists.
INSERT INTO feature_flags (key, description)
VALUES ('bug_report', 'Formulir pelaporan bug sistem di web dan mobile');
