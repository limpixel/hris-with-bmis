import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('admin opens Kantor & Lokasi and sees the seeded offices', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');
  const sidebar = page.locator('aside');
  await sidebar.getByRole('link', { name: 'Kantor & Lokasi' }).click();

  await expect(page).toHaveURL(/\/kepegawaian\/kantor$/);
  await expect(page.getByRole('heading', { name: 'Kantor & Lokasi', level: 1 })).toBeVisible();

  const table = page.locator('table');
  await expect(table.getByRole('cell', { name: 'KP-BDG', exact: true })).toBeVisible();
  await expect(table.getByText('Kantor Pusat Bandung')).toBeVisible();
  await expect(table.getByText('Kantor Pusat', { exact: true })).toBeVisible();
  await expect(table.getByText('Kota Bandung')).toBeVisible();
});

test('admin creates an office with a cascading region', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/kantor');

  await page.getByRole('button', { name: 'Tambah Kantor' }).click();
  const dialog = page.getByRole('dialog', { name: 'Tambah Kantor' });
  await dialog.locator('#o-name').fill('Kantor Perwakilan Bandung Timur');
  await dialog.locator('#o-code').fill('KP-BDG-TIM');
  await dialog.locator('#o-type').selectOption({ label: 'Kantor Cabang' });
  await dialog.locator('#o-addr').fill('Jl. Ahmad Yani No. 12');
  await dialog.locator('#o-prov').selectOption({ label: 'Jawa Barat' });
  await dialog.locator('#o-city').selectOption({ label: 'Kota Bekasi' });
  await dialog.locator('#o-dist').selectOption({ label: 'Bekasi Barat' });
  await dialog.locator('#o-vil').selectOption({ label: 'Bintara' });
  await expect(dialog.locator('#o-postal')).toHaveValue('17136');
  await dialog.locator('#o-phone').fill('021 8899 1122');
  await dialog.getByRole('button', { name: 'Simpan' }).click();

  await expect(page.getByText('Kantor berhasil ditambahkan')).toBeVisible();
  await page.getByPlaceholder('Cari nama, kode, atau kota kantor...').fill('KP-BDG-TIM');
  await expect(page.locator('table').getByText('Kantor Perwakilan Bandung Timur')).toBeVisible();
});

test('changing the province clears the office city and district', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/kantor');

  await page.getByRole('button', { name: 'Ubah kantor KP-BDG' }).click();
  const dialog = page.getByRole('dialog', { name: 'Ubah Kantor' });
  await expect(dialog.locator('#o-city')).toHaveValue('city-bandung');
  await dialog.locator('#o-prov').selectOption({ label: 'DKI Jakarta' });
  await expect(dialog.locator('#o-city')).toHaveValue('');
  await expect(dialog.locator('#o-dist')).toBeDisabled();

  await dialog.locator('#o-city').selectOption({ label: 'Kota Jakarta Selatan' });
  await dialog.locator('#o-dist').selectOption({ label: 'Setiabudi' });
  await dialog.locator('#o-vil').selectOption({ label: 'Setiabudi' });
  await expect(dialog.locator('#o-postal')).toHaveValue('12910');
});

test('deleting an office with child offices is refused', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/kantor');

  await page.getByRole('button', { name: 'Hapus kantor KP-BDG' }).click();
  const dialog = page.getByRole('alertdialog', { name: 'Hapus Kantor?' });
  await dialog.getByRole('button', { name: 'Hapus' }).click();

  await expect(page.getByText('Kantor ini masih menjadi induk kantor lain.')).toBeVisible();
  await expect(page.locator('table').getByText('Kantor Pusat Bandung')).toBeVisible();
});
