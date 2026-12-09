-- Bank account numbers and holder names are encrypted at rest. The secure
-- endpoints fill these columns; the generic master CRUD must not accept them.

-- +goose Up
ALTER TABLE master.employee_bank_accounts
  ADD COLUMN IF NOT EXISTS bank_id uuid,
  ADD COLUMN IF NOT EXISTS account_number_ciphertext bytea,
  ADD COLUMN IF NOT EXISTS account_number_fingerprint bytea,
  ADD COLUMN IF NOT EXISTS account_holder_name_ciphertext bytea;
