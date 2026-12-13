import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('admin opens Struktur Unit from the Kepegawaian sidebar', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const sidebar = page.locator('aside');
  const kepegawaian = sidebar.getByRole('button', { name: 'Kepegawaian' });
  await expect(kepegawaian).toHaveAttribute('aria-expanded', 'true');
  await sidebar.getByRole('link', { name: 'Struktur Unit' }).click();

  await expect(page).toHaveURL(/\/kepegawaian\/unit$/);
  await expect(page.getByRole('heading', { name: 'Struktur Unit', level: 1 })).toBeVisible();

  const breadcrumb = page.locator('nav[aria-label="Breadcrumb Halaman"]');
  await expect(breadcrumb.getByText('Kepegawaian')).toBeVisible();
  await expect(breadcrumb.getByText('Struktur Unit')).toBeVisible();

  const tree = page.getByRole('tree', { name: 'Struktur unit organisasi' });
  for (const name of ['Teknologi Informasi', 'Keuangan', 'Divisi Pengembangan Aplikasi']) {
    await expect(tree.getByText(name, { exact: true })).toBeVisible();
  }

  await tree.getByRole('button', { name: 'Pilih unit Teknologi Informasi' }).click();
  const detail = page.getByTestId('unit-detail');
  await expect(detail.getByText('TI', { exact: true })).toBeVisible();
  await expect(detail.getByText('Departemen', { exact: true })).toBeVisible();
  await expect(detail.getByText('Business Analyst', { exact: true })).toBeVisible();
});

test('admin adds a subunit and sees it in the tree', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/unit');

  const tree = page.getByRole('tree', { name: 'Struktur unit organisasi' });
  await tree.getByRole('button', { name: 'Pilih unit Teknologi Informasi' }).click();
  await page.getByRole('button', { name: 'Tambah Subunit' }).click();

  const dialog = page.getByRole('dialog', { name: 'Tambah Subunit' });
  await expect(dialog).toBeVisible();
  await dialog.locator('#u-name').fill('Tim Data');
  await dialog.locator('#u-code').fill('TI-DATA');
  await dialog.locator('#u-type').selectOption({ label: 'Tim' });
  await dialog.getByRole('button', { name: 'Simpan' }).click();

  await expect(page.getByText('Unit berhasil ditambahkan')).toBeVisible();
  await expect(tree.getByText('Tim Data', { exact: true })).toBeVisible();
  await tree.getByRole('button', { name: 'Pilih unit Tim Data' }).click();
  await expect(page.getByTestId('unit-detail').getByText('TI-DATA', { exact: true })).toBeVisible();
});

test('admin edits a unit without losing its parent', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/unit');

  const tree = page.getByRole('tree', { name: 'Struktur unit organisasi' });
  await tree.getByRole('button', { name: 'Pilih unit Divisi Infrastruktur' }).click();
  await page.getByRole('button', { name: 'Ubah' }).click();

  const dialog = page.getByRole('dialog', { name: 'Ubah Unit Organisasi' });
  await dialog.locator('#u-name').fill('Divisi Infrastruktur & Jaringan');
  await dialog.getByRole('button', { name: 'Simpan Perubahan' }).click();

  await expect(page.getByText('Data unit berhasil diperbarui')).toBeVisible();
  await expect(tree.getByText('Divisi Infrastruktur & Jaringan', { exact: true })).toBeVisible();
});

test('deleting a unit with children is refused', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/unit');

  const tree = page.getByRole('tree', { name: 'Struktur unit organisasi' });
  await tree.getByRole('button', { name: 'Pilih unit Teknologi Informasi' }).click();
  await page.getByRole('button', { name: 'Hapus' }).click();

  const dialog = page.getByRole('alertdialog', { name: 'Hapus Unit Organisasi?' });
  await dialog.getByRole('button', { name: 'Hapus' }).click();

  await expect(page.getByText('Unit masih memiliki subunit. Pindahkan atau hapus subunit terlebih dahulu.')).toBeVisible();
  await expect(tree.getByText('Teknologi Informasi', { exact: true })).toBeVisible();
});

test('Escape closes the unit form without saving', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/unit');

  await page.getByRole('button', { name: 'Tambah Unit' }).click();
  const dialog = page.getByRole('dialog', { name: 'Tambah Unit Organisasi' });
  await expect(dialog).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
});

test('editing keeps an inactive current unit type visible and selected', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/unit');

  await page.getByRole('button', { name: 'Tambah Unit' }).click();
  const createDialog = page.getByRole('dialog', { name: 'Tambah Unit Organisasi' });
  await createDialog.locator('#u-name').fill('Tim Uji Inaktif');
  await createDialog.locator('#u-code').fill('TIM-UJI');
  await createDialog.locator('#u-type').selectOption({ label: 'Tim' });
  await createDialog.getByRole('button', { name: 'Simpan' }).click();
  await expect(page.getByText('Unit berhasil ditambahkan')).toBeVisible();

  await page.goto('/kepegawaian/jenis');
  await page.getByRole('button', { name: 'Ubah jenis TIM' }).click();
  const typeDialog = page.getByRole('dialog', { name: 'Ubah jenis unit' });
  await typeDialog.getByRole('switch', { name: 'Jenis aktif' }).click();
  await typeDialog.getByRole('button', { name: 'Simpan Perubahan' }).click();
  await expect(page.getByText('Data berhasil diperbarui')).toBeVisible();

  await page.goto('/kepegawaian/unit');
  const tree = page.getByRole('tree', { name: 'Struktur unit organisasi' });
  await tree.getByRole('button', { name: 'Pilih unit Tim Uji Inaktif' }).click();
  await page.getByRole('button', { name: 'Ubah' }).click();

  const editDialog = page.getByRole('dialog', { name: 'Ubah Unit Organisasi' });
  await expect(editDialog.locator('#u-type')).toHaveValue('type-unit-tim');
  await editDialog.getByRole('button', { name: 'Simpan Perubahan' }).click();
  await expect(page.getByText('Data unit berhasil diperbarui')).toBeVisible();
  await expect(page.getByTestId('unit-detail').getByText('Tim', { exact: true })).toBeVisible();
});
