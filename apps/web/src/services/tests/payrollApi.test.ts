import { describe, expect, it } from 'vitest';

import { gradeFromApi, gradeToApi, komponenFromApi, komponenToApi } from '../payrollApi';

const komponenRow = {
  id: 'c1',
  component_code: 'TUNJ',
  component_name: 'Tunjangan',
  component_type: 'EARNING',
  calculation_method: 'PERCENTAGE',
  payment_nature: 'FIXED',
  is_taxable: true,
  is_active: true,
};

describe('pemetaan komponen gaji', () => {
  it('maps API rows to the UI shape', () => {
    expect(komponenFromApi(komponenRow)).toEqual({
      kode: 'TUNJ',
      nama: 'Tunjangan',
      tipe: 'Penghasilan',
      sifat: 'Tetap',
      metode: 'Persentase',
      kenaPajak: true,
      status: 'Aktif',
    });
  });

  it('maps deductions and unknown calculation methods safely', () => {
    const mapped = komponenFromApi({
      ...komponenRow,
      component_type: 'DEDUCTION',
      calculation_method: 'FORMULA',
      payment_nature: 'TEMPORARY',
      is_active: false,
    });

    expect(mapped.tipe).toBe('Potongan');
    expect(mapped.metode).toBe('Nominal Tetap');
    expect(mapped.sifat).toBe('Sementara');
    expect(mapped.status).toBe('Nonaktif');
  });

  it('adds effective_from only on create', () => {
    const item = komponenFromApi(komponenRow);
    const created = komponenToApi(item, true);
    const updated = komponenToApi({ status: 'Nonaktif' }, false);

    expect(created.component_type).toBe('EARNING');
    expect(created.calculation_method).toBe('PERCENTAGE');
    expect(created.effective_from).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(updated).toEqual({ is_active: false });
  });
});

describe('pemetaan grade pegawai', () => {
  it('maps rows and payloads both ways', () => {
    const mapped = gradeFromApi({
      id: 'g1',
      grade_code: 'G1',
      grade_name: 'Grade 1',
      grade_order: 3,
      is_active: false,
    });

    expect(mapped).toEqual({
      kode: 'G1',
      nama: 'Grade 1',
      urutan: 3,
      golonganAsn: '-',
      status: 'Nonaktif',
    });
    expect(gradeToApi({ kode: 'G2', nama: 'Grade 2', urutan: 4, status: 'Aktif' }, false)).toEqual({
      grade_code: 'G2',
      grade_name: 'Grade 2',
      grade_order: 4,
      is_active: true,
    });
  });
});
