import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('employee opens Profil Saya from the topbar and sees real identity data', async ({ page }) => {
  await loginAs(page, 'employee');
  await page.goto('/presensi/user');

  const header = page.locator('header');
  await header.getByRole('button', { name: /Asep Milo/ }).click();
  await header.getByRole('link', { name: 'Profil Saya' }).click();
  await expect(page).toHaveURL(/\/kepegawaian\/profil$/);

  const main = page.locator('main');
  await expect(main.getByRole('heading', { name: 'Profil Saya', level: 1 })).toBeVisible();
  await expect(main.locator('nav[aria-label="Breadcrumb Halaman"]').getByText('Pegawai')).toBeVisible();
  await expect(main.getByText('Asep Milo', { exact: true }).first()).toBeVisible();
  await expect(main.getByText('EMP-2022-0012').first()).toBeVisible();
  await expect(main.getByText('Frontend Developer').first()).toBeVisible();
  await expect(main.getByText('Divisi Pengembangan Aplikasi').first()).toBeVisible();
  await expect(main.getByText('•••• •••• 0001')).toBeVisible();
  await expect(main.getByText('Jl. Merdeka No. 1')).toBeVisible();
});

test('profile tabs keep state in the URL and show seeded data', async ({ page }) => {
  await loginAs(page, 'employee');
  await page.goto('/kepegawaian/profil');

  const main = page.locator('main');
  await main.getByRole('tab', { name: 'Riwayat Jabatan/Pekerjaan' }).click();
  await expect(page).toHaveURL(/tab=jabatan/);

  const placements = main.locator('section', { hasText: 'Riwayat Penempatan' });
  await expect(placements.getByRole('cell', { name: 'QA Engineer', exact: true })).toBeVisible();
  await expect(placements.getByText('06/01/2020 - 31/07/2022')).toBeVisible();

  const previousWork = main.locator('section', { hasText: 'Riwayat Pekerjaan Sebelumnya' });
  await expect(previousWork.getByText('PT Solusi Digital Nusantara')).toBeVisible();

  await main.getByRole('tab', { name: 'Riwayat Pendidikan' }).click();
  await expect(page).toHaveURL(/tab=pendidikan/);
  await expect(main.getByText('Universitas Padjadjaran')).toBeVisible();

  await main.getByRole('tab', { name: 'Data Keluarga' }).click();
  await expect(page).toHaveURL(/tab=keluarga/);
  await expect(main.getByText('Aulia Rahma')).toBeVisible();

  await main.getByRole('tab', { name: 'Rekening Bank' }).click();
  await expect(page).toHaveURL(/tab=rekening/);
  await expect(main.getByText('•••• •••• 5678')).toBeVisible();
  await expect(main.getByText('•••• •••• 4109')).toBeVisible();
});

test('admin opens Profil Saya from the topbar', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const header = page.locator('header');
  await header.getByRole('button', { name: /Lucia Maria/ }).click();
  await header.getByRole('link', { name: 'Profil Saya' }).click();
  await expect(page).toHaveURL(/\/kepegawaian\/profil$/);

  const main = page.locator('main');
  await expect(main.getByText('Lucia Maria', { exact: true }).first()).toBeVisible();
  await expect(main.getByText('Kepala Departemen SDM').first()).toBeVisible();
  await expect(main.locator('nav[aria-label="Breadcrumb Halaman"]').getByText('Kepegawaian')).toBeVisible();
});

test('switching demo account refreshes the profile identity', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/kepegawaian/profil');

  const main = page.locator('main');
  await expect(main.getByText('EMP-2018-0001').first()).toBeVisible();

  const header = page.locator('header');
  await header.getByRole('button', { name: /Lucia Maria/ }).click();
  await header.getByRole('button', { name: /Ganti akun demo: Pegawai/ }).click();
  await expect(page).toHaveURL(/\/presensi\/user$/);

  await header.getByRole('button', { name: /Asep Milo/ }).click();
  await header.getByRole('link', { name: 'Profil Saya' }).click();
  await expect(page).toHaveURL(/\/kepegawaian\/profil$/);

  await expect(main.getByText('Asep Milo', { exact: true }).first()).toBeVisible();
  await expect(main.getByText('EMP-2022-0012').first()).toBeVisible();
  await expect(main.getByText('EMP-2018-0001')).toHaveCount(0);
});

test('unlinked account gets an explicit empty state', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('authenticated', 'true');
    localStorage.setItem('bmis_user', JSON.stringify({
      id: 'usr-unlinked',
      name: 'Tanpa Tautan',
      nama: 'Tanpa Tautan',
      email: 'unlinked@bmis.id',
      nip: 'UNLINKED-1',
      role: 'employee',
      roleLabel: 'Pegawai',
      divisi: 'Operasional',
      jabatan: 'Pegawai',
      kantor: 'Kantor Pusat',
    }));
  });
  await page.goto('/kepegawaian/profil');

  const main = page.locator('main');
  await expect(main.getByText('Data pegawai belum tertaut')).toBeVisible();
  await expect(main.getByText('Tanpa Tautan', { exact: true })).toHaveCount(0);
});
