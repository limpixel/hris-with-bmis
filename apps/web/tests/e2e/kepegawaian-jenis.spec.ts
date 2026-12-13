import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('admin opens Jenis & Referensi and sees unit types', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');
  const sidebar = page.locator('aside');
  await sidebar.getByRole('link', { name: 'Jenis & Referensi' }).click();

  await expect(page).toHaveURL(/\/kepegawaian\/jenis$/);
  await expect(page.getByRole('heading', { name: 'Jenis & Referensi', level: 1 })).toBeVisible();
  await expect(page.getByRole('tab', { name: 'Jenis Unit' })).toHaveAttribute('aria-selected', 'true');

  const table = page.locator('table');
  await expect(table.getByRole('cell', { name: 'DIREKTORAT', exact: true })).toBeVisible();
  await expect(table.getByRole('cell', { name: 'DEPARTEMEN', exact: true })).toBeVisible();
  await expect(table.getByRole('row', { name: /DEPARTEMEN/ })).toContainText('5');
});

test('admin switches between the three type tabs', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jenis');

  await page.getByRole('tab', { name: 'Jenis Kantor' }).click();
  await expect(page).toHaveURL(/jenis=kantor/);
  await expect(page.locator('table').getByRole('cell', { name: 'PUSAT', exact: true })).toBeVisible();
  await expect(page.locator('table').getByRole('cell', { name: 'CABANG', exact: true })).toBeVisible();

  await page.getByRole('tab', { name: 'Jenis Jabatan' }).click();
  await expect(page).toHaveURL(/jenis=jabatan/);
  await expect(page.locator('table').getByRole('cell', { name: 'STRUKTURAL', exact: true })).toBeVisible();
  await expect(page.locator('table').getByRole('cell', { name: 'FUNGSIONAL', exact: true })).toBeVisible();
  await expect(page.locator('table').getByRole('cell', { name: 'PELAKSANA', exact: true })).toBeVisible();
});

test('admin creates a unit type', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jenis');

  await page.getByRole('button', { name: 'Tambah Jenis' }).click();
  const dialog = page.getByRole('dialog', { name: 'Tambah jenis unit' });
  await dialog.locator('#t-name').fill('Proyek');
  await dialog.locator('#t-code').fill('PROYEK');
  await dialog.locator('#t-desc').fill('Unit kerja berbasis proyek');
  await dialog.getByRole('button', { name: 'Simpan' }).click();

  await expect(page.getByText('Data berhasil disimpan')).toBeVisible();
  await expect(page.locator('table').getByRole('cell', { name: 'PROYEK', exact: true })).toBeVisible();
});

test('deleting a type still in use is refused', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jenis');

  await page.getByRole('button', { name: 'Hapus jenis DIVISI' }).click();
  const dialog = page.getByRole('alertdialog', { name: 'Hapus jenis unit?' });
  await dialog.getByRole('button', { name: 'Hapus' }).click();

  await expect(page.getByText('Jenis ini masih dipakai. Nonaktifkan saja jika tidak dipakai lagi.')).toBeVisible();
  await expect(page.locator('table').getByRole('cell', { name: 'DIVISI', exact: true })).toBeVisible();
});

test('admin edits an unused type', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jenis');

  await page.getByRole('button', { name: 'Ubah jenis TIM' }).click();
  const dialog = page.getByRole('dialog', { name: 'Ubah jenis unit' });
  await dialog.locator('#t-name').fill('Tim Kerja');
  await dialog.getByRole('button', { name: 'Simpan Perubahan' }).click();

  await expect(page.getByText('Data berhasil diperbarui')).toBeVisible();
  await expect(page.locator('table').getByText('Tim Kerja')).toBeVisible();
});
