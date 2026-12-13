import { describe, expect, it } from 'vitest';
import type { Assignment } from '../../types/employee';
import {
  currentAssignment,
  displayAssignment,
  displayName,
  formatDate,
  formatLongDate,
  maskLast4,
  orDash,
  statusTone,
} from '../employee';

const assignment = (overrides: Partial<Assignment> = {}): Assignment => ({
  id: 'asg-1',
  positionId: 'pos-frontend',
  positionName: 'Frontend Developer',
  unitName: 'Divisi Pengembangan Aplikasi',
  parentUnitName: 'Teknologi Informasi',
  officeId: 'office-kp-bdg',
  officeName: 'Kantor Pusat Bandung',
  reportsToEmployeeId: 'emp-lucia',
  reportsToName: 'Lucia Maria',
  validFrom: '2022-08-01',
  validTo: '',
  isPrimary: true,
  note: '',
  ...overrides,
});

describe('employee utilities', () => {
  it('formats ISO dates in the BMIS display format', () => {
    expect(formatDate('2022-08-01')).toBe('01/08/2022');
    expect(formatLongDate('2022-08-01')).toBe('01 Agustus 2022');
  });

  it('masks identifiers and bank accounts to the last four digits', () => {
    expect(maskLast4('5678')).toBe('•••• •••• 5678');
  });

  it('builds a display name with optional titles', () => {
    expect(displayName({ frontTitle: 'Dr.', fullName: 'Asep Milo', backTitle: 'S.Kom.' })).toBe(
      'Dr. Asep Milo, S.Kom.',
    );
    expect(displayName({ frontTitle: '', fullName: 'Asep Milo', backTitle: '' })).toBe('Asep Milo');
  });

  it('renders blank values as a dash but keeps zero', () => {
    expect(orDash('')).toBe('-');
    expect(orDash(null)).toBe('-');
    expect(orDash(0)).toBe('0');
  });

  it('maps employment status to a badge tone', () => {
    expect(statusTone({ id: '1', code: 'ACTIVE', name: 'Aktif', isTerminal: false })).toBe('ok');
    expect(statusTone({ id: '2', code: 'PROBATION', name: 'Masa Percobaan', isTerminal: false })).toBe(
      'warn',
    );
    expect(statusTone({ id: '3', code: 'RESIGNED', name: 'Mengundurkan Diri', isTerminal: true })).toBe(
      'off',
    );
  });

  it('selects the current assignment and prefers a primary row', () => {
    const current = assignment({ id: 'current', validFrom: '2022-08-01', validTo: '' });
    const past = assignment({ id: 'past', validFrom: '2020-01-06', validTo: '2022-07-31' });
    const primary = assignment({ id: 'primary', validFrom: '2023-01-01', validTo: '', isPrimary: true });

    expect(currentAssignment([past, current])?.id).toBe('current');
    expect(currentAssignment([current, primary])?.id).toBe('primary');
    expect(displayAssignment([past, current])?.id).toBe('current');
  });

  it('falls back to the latest past assignment when none is current', () => {
    const older = assignment({ id: 'older', validFrom: '2018-01-01', validTo: '2019-12-31' });
    const newer = assignment({ id: 'newer', validFrom: '2020-01-01', validTo: '2021-12-31' });

    expect(currentAssignment([older, newer])).toBeNull();
    expect(displayAssignment([older, newer])?.id).toBe('newer');
  });
});
