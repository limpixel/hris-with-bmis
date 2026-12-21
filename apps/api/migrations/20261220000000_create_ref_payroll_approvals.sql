-- Forward only. Once merged, never edit this file: write a new migration.
-- One change per file. See apps/api/migrations/README.md.

-- +goose Up
CREATE TABLE ref.payroll_approvals (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  employee_id uuid,
  employee_number text,
  employee_name text,
  type text,
  basic_salary numeric,
  overtime_hours numeric,
  request_date date,
  status text,
  decided_at timestamptz,
  decided_by uuid,
  notes text,
  created_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_by uuid,
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  deleted_by uuid
);
