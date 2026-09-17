-- Forward only. Once merged, never edit this file: write a new migration.
-- One change per file. See apps/api/migrations/README.md.

-- +goose Up
-- Flags are toggled with SQL until an authenticated admin screen exists. A missing row counts as
-- disabled, so a flag the code knows about stays off until someone inserts and enables it.
CREATE TABLE feature_flags (
  key text PRIMARY KEY CHECK (key ~ '^[a-z][a-z0-9_]{0,62}$'),
  enabled boolean NOT NULL DEFAULT false,
  description text NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
