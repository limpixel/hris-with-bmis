import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('admin opens Daftar Pegawai and pages through the directory', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');
  const sidebar = page.locator('aside');
  await sidebar.getByRole('link', { name: 'Daftar Pegawai' }).click();

  await expect(page).toHaveURL(/\/kepegawaian\/pegawai$/);
  await expect(page.getByRole('heading', { name: 'Daftar Pegawai', level: 1 })).toBeVisible();
  await expect(page.getByText('Menampilkan 1-10 dari 12 pegawai')).toBeVisible();
  await expect(page.locator('table').getByText('Ahmad Subagja')).toBeVisible();

  await page.getByRole('button', { name: 'Selanjutnya' }).click();
  await expect(page.getByText('Menampilkan 11-12 dari 12 pegawai')).toBeVisible();
  await expect(page.locator('table').getByText('Rizky Pratama')).toBeVisible();
  await expect(page.locator('table').getByText('Siti Rahmawati')).toBeVisible();
});

test('search, empty state, and clear filters', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/pegawai');
  const search = page.getByPlaceholder('Cari nama, nomor pegawai, unit, atau jabatan...');
  await search.fill('Asep');
  await expect(page.locator('table').getByText('Asep Milo')).toBeVisible();
  await expect(page.locator('table').getByText('Budi Raharjo')).toHaveCount(0);

  await search.fill('tidak-ada');
  await expect(page.getByText('Tidak ada pegawai yang cocok dengan filter.')).toBeVisible();
  await page.getByRole('button', { name: 'Hapus filter' }).click();
  await expect(page.locator('table').getByText('Ahmad Subagja')).toBeVisible();
});

test('unit filter includes descendant units', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/pegawai');
  await page.getByLabel('Unit Kerja').selectOption({ label: 'Teknologi Informasi' });

  for (const name of [
    'Ahmad Subagja',
    'Asep Milo',
    'Budi Raharjo',
    'Candra Wijaya',
    'Putri Maharani',
    'Rina Wulandari',
    'Rizky Pratama',
  ]) {
    await expect(page.locator('table').getByText(name)).toBeVisible();
  }
  await expect(page.locator('table').getByText('Fajar Nugroho')).toHaveCount(0);
  await expect(page.getByText('Menampilkan 1-7 dari 7 pegawai')).toBeVisible();
});

test('status and type filters combine', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/pegawai');
  await page.getByLabel('Status').selectOption({ label: 'Masa Percobaan' });
  await expect(page.getByText('Menampilkan 1-2 dari 2 pegawai')).toBeVisible();
  await expect(page.locator('table').getByText('Candra Wijaya')).toBeVisible();
  await expect(page.locator('table').getByText('Dewi Lestari')).toBeVisible();

  await page.getByLabel('Jenis Kepegawaian').selectOption({ label: 'Kontrak' });
  await expect(page.getByText('Menampilkan 1-2 dari 2 pegawai')).toBeVisible();

  await page.getByLabel('Jenis Kepegawaian').selectOption({ label: 'Tetap' });
  await expect(page.getByText('Menampilkan 0 dari 0 pegawai')).toBeVisible();
  await expect(page.getByText('Tidak ada pegawai yang cocok dengan filter.')).toBeVisible();
});

test('employee cannot open Daftar Pegawai', async ({ page }) => {
  await loginAs(page, 'employee');
  await page.goto('/kepegawaian/pegawai');
  await expect(page).toHaveURL(/\/presensi\/user$/);
  await expect(page.getByRole('heading', { name: 'Daftar Pegawai', level: 1 })).toHaveCount(0);
});
