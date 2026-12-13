import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('admin opens Master Jabatan from the Kepegawaian sidebar', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');
  const sidebar = page.locator('aside');
  await sidebar.getByRole('link', { name: 'Master Jabatan' }).click();

  await expect(page).toHaveURL(/\/kepegawaian\/jabatan$/);
  await expect(page.getByRole('heading', { name: 'Master Jabatan', level: 1 })).toBeVisible();

  const table = page.locator('table');
  await expect(table.getByRole('cell', { name: 'POS-001', exact: true })).toBeVisible();
  await expect(table.getByText('Frontend Developer')).toBeVisible();
  await expect(table.getByText('Teknologi Informasi / Divisi Pengembangan Aplikasi').first()).toBeVisible();
  await expect(table.getByText('Fungsional', { exact: true }).first()).toBeVisible();
});

test('filters combine with AND and unit filters include descendants', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jabatan');

  const search = page.getByPlaceholder('Cari nama atau kode jabatan...');
  await search.fill('developer');
  await page.getByRole('combobox', { name: 'Filter unit' }).selectOption({ label: 'Teknologi Informasi' });
  await page.getByRole('combobox', { name: 'Filter jenis jabatan' }).selectOption({ label: 'Fungsional' });

  const table = page.locator('table');
  await expect(table.getByText('Frontend Developer')).toBeVisible();
  await expect(table.getByText('Backend Developer')).toBeVisible();
  await expect(table.getByText('Akuntan')).toHaveCount(0);

  await search.fill('');
  await expect(table.getByText('Administrator Jaringan')).toBeVisible();
});

test('admin creates a position and finds it by search', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jabatan');

  await page.getByRole('button', { name: 'Tambah Jabatan' }).click();
  const dialog = page.getByRole('dialog', { name: 'Tambah Jabatan' });
  await dialog.locator('#p-name').fill('Data Engineer');
  await dialog.locator('#p-code').fill('POS-099');
  await dialog.locator('#p-unit').selectOption({ label: 'Teknologi Informasi / Divisi Pengembangan Aplikasi' });
  await dialog.locator('#p-type').selectOption({ label: 'Fungsional' });
  await dialog.getByRole('button', { name: 'Simpan' }).click();

  await expect(page.getByText('Jabatan berhasil ditambahkan')).toBeVisible();
  await page.getByPlaceholder('Cari nama atau kode jabatan...').fill('POS-099');
  await expect(page.locator('table').getByText('Data Engineer')).toBeVisible();
});

test('deleting a position with children is refused', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jabatan');

  await page.getByPlaceholder('Cari nama atau kode jabatan...').fill('Kepala Departemen SDM');
  await page.getByRole('button', { name: 'Hapus jabatan POS-009' }).click();
  const dialog = page.getByRole('alertdialog', { name: 'Hapus Jabatan?' });
  await dialog.getByRole('button', { name: 'Hapus' }).click();

  await expect(page.getByText('Jabatan ini masih menjadi atasan jabatan lain.')).toBeVisible();
  await expect(page.locator('table').getByText('Kepala Departemen SDM')).toBeVisible();
});

test('unit query pre-filters the position list', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jabatan?unit=unit-ti-app');

  const table = page.locator('table');
  await expect(table.getByText('Frontend Developer')).toBeVisible();
  await expect(table.getByText('Backend Developer')).toBeVisible();
  await expect(table.getByText('QA Engineer')).toBeVisible();
  await expect(table.getByText('Akuntan')).toHaveCount(0);
});

test('deleting the last rows on page two returns to page one', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/jabatan');

  await page.getByRole('button', { name: 'Selanjutnya' }).click();
  await expect(page.locator('table').getByText('Staf Rekrutmen')).toBeVisible();

  await page.getByRole('button', { name: 'Hapus jabatan POS-011' }).click();
  await page.getByRole('alertdialog', { name: 'Hapus Jabatan?' }).getByRole('button', { name: 'Hapus' }).click();
  await expect(page.getByText('Jabatan berhasil dihapus')).toBeVisible();
  await expect(page.locator('table').getByText('Social Media Specialist')).toBeVisible();

  await page.getByRole('button', { name: 'Hapus jabatan POS-012' }).click();
  await page.getByRole('alertdialog', { name: 'Hapus Jabatan?' }).getByRole('button', { name: 'Hapus' }).click();
  await expect(page.getByText('Jabatan berhasil dihapus').last()).toBeVisible();

  await expect(page.getByText('Halaman 1 dari 1')).toBeVisible();
  await expect(page.locator('table').getByText('Frontend Developer')).toBeVisible();
});
