-- Forward only. Once merged, never edit this file: write a new migration.
-- One change per file. See apps/api/migrations/README.md.

-- +goose Up
-- The API validates the same limits; the checks keep scripts and manual inserts honest too.
-- Lengths are in characters, matching the API's rune count.
CREATE TABLE bug_reports (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  title text NOT NULL CHECK (char_length(title) BETWEEN 5 AND 120),
  description text NOT NULL CHECK (char_length(description) BETWEEN 10 AND 5000),
  platform text NOT NULL CHECK (platform IN ('web', 'mobile')),
  created_at timestamptz NOT NULL DEFAULT now()
);
