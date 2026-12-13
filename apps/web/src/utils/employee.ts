import type { EmploymentStatusRef } from '../types/employee';
import { todayIso } from './organization';

const MONTHS = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
];

export type StatusTone = 'ok' | 'warn' | 'off';

export function formatDate(value: string): string {
  if (!value) return '-';
  const [year, month, day] = value.split('-');
  if (!year || !month || !day) return value;
  return `${day}/${month}/${year}`;
}

export function formatLongDate(value: string): string {
  if (!value) return '-';
  const [year, month, day] = value.split('-');
  const monthName = month ? MONTHS[Number(month) - 1] : undefined;
  if (!year || !day || !monthName) return value;
  return `${day} ${monthName} ${year}`;
}

export function maskLast4(last4: string): string {
  return last4 ? `•••• •••• ${last4}` : '-';
}

export function displayName(person: {
  frontTitle: string;
  fullName: string;
  backTitle: string;
}): string {
  const frontTitle = person.frontTitle.trim();
  const backTitle = person.backTitle.trim();
  const name = [frontTitle, person.fullName.trim()].filter(Boolean).join(' ');
  return backTitle ? `${name}, ${backTitle}` : name;
}

export function orDash(value: string | number | null | undefined): string {
  return value === null || value === undefined || value === '' ? '-' : String(value);
}

export function statusTone(status: EmploymentStatusRef): StatusTone {
  if (status.isTerminal) return 'off';
  if (status.code === 'PROBATION') return 'warn';
  return 'ok';
}

function byLatest<T extends { validFrom: string }>(a: T, b: T): number {
  return b.validFrom.localeCompare(a.validFrom);
}

type AssignmentTiming = { validFrom: string; validTo: string; isPrimary?: boolean };

export function currentAssignment<T extends AssignmentTiming>(assignments: T[]): T | null {
  const today = todayIso();
  const active = assignments.filter(
    (assignment) =>
      (!assignment.validFrom || assignment.validFrom <= today) &&
      (!assignment.validTo || assignment.validTo >= today),
  );
  if (active.length === 0) return null;

  const primary = active.filter((assignment) => assignment.isPrimary);
  const pool = primary.length > 0 ? primary : active;
  return [...pool].sort(byLatest)[0] ?? null;
}

export function displayAssignment<T extends AssignmentTiming>(assignments: T[]): T | null {
  return currentAssignment(assignments) ?? [...assignments].sort(byLatest)[0] ?? null;
}
