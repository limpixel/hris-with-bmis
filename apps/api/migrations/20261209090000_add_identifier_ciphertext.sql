-- Full NIK/NPWP values are stored encrypted; only last4 stays readable.
-- The secure endpoints fill these columns. Existing rows keep NULL until
-- an admin re-saves the value.

-- +goose Up
ALTER TABLE master.person_identifiers
  ADD COLUMN IF NOT EXISTS identifier_ciphertext bytea,
  ADD COLUMN IF NOT EXISTS identifier_fingerprint bytea;
