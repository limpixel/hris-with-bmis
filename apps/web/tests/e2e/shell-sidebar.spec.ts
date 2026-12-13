import { test, expect } from '@playwright/test';
import { loginAs } from './helpers';

test('admin sidebar uses reference labels and active style', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const sidebar = page.locator('aside');
  for (const label of [
    'Dashboard Utama',
    'Absensi Kehadiran',
    'Perizinan Cuti',
    'Daftar Pegawai',
    'Struktur Unit',
    'Master Jabatan',
    'Kantor & Lokasi',
    'Jenis & Referensi',
    'Jadwal Roster',
    'Monitor Lembur',
  ]) {
    await expect(sidebar.getByText(label, { exact: true })).toBeVisible();
  }

  const dashboardLink = sidebar.getByRole('link', { name: 'Dashboard Utama' });
  await expect(dashboardLink).toHaveCSS('color', 'rgb(0, 88, 190)');
  await expect(dashboardLink).toHaveAttribute('aria-current', 'page');
  await expect(sidebar.getByText('Keluar (Logout)')).toHaveCount(0);
  await expect(sidebar.getByText('Akses: Admin / HR')).toBeVisible();
  await expect(sidebar.getByText('Aktif')).toBeVisible();
});

test('employee sidebar uses employee labels', async ({ page }) => {
  await loginAs(page, 'employee');
  await page.goto('/presensi/user');

  const sidebar = page.locator('aside');
  for (const label of ['Absensi Kehadiran', 'Perizinan Cuti', 'Jadwal Roster', 'Monitor Lembur']) {
    await expect(sidebar.getByText(label, { exact: true })).toBeVisible();
  }
  await expect(sidebar.getByText('Keluar (Logout)')).toHaveCount(0);
});

test('sidebar does not overflow at 1280', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
  expect(overflow).toBe(false);
});

test('admin sidebar groups modules under section headings', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const sidebar = page.locator('aside');
  await expect(sidebar.getByRole('heading')).toHaveText([
    'Utama',
    'Kepegawaian',
    'Roster',
    'Lembur & Payroll',
  ]);
  await expect(sidebar.locator('nav')).toHaveAttribute('aria-label', 'Navigasi utama');
});

test('employee sidebar groups modules under employee section headings', async ({ page }) => {
  await loginAs(page, 'employee');
  await page.goto('/presensi/user');

  const sidebar = page.locator('aside');
  await expect(sidebar.getByRole('heading')).toHaveText(['Utama', 'Roster', 'Lembur']);
  await expect(sidebar.getByText('Dashboard Utama')).toHaveCount(0);
  await expect(sidebar.getByText('Pengaturan Payroll')).toHaveCount(0);
  await expect(sidebar.getByText('Kepegawaian', { exact: true })).toHaveCount(0);
});

test('kepegawaian accordion shows all five links and toggles', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const sidebar = page.locator('aside');
  const kepegawaianLinks = sidebar.locator('a[href^="/kepegawaian/"]');
  await expect(kepegawaianLinks).toHaveCount(5);
  await expect(kepegawaianLinks).toHaveText([
    'Daftar Pegawai',
    'Struktur Unit',
    'Master Jabatan',
    'Kantor & Lokasi',
    'Jenis & Referensi',
  ]);
  await expect(sidebar.getByRole('link', { name: 'Profil Saya' })).toHaveCount(0);

  const kepegawaian = sidebar.getByRole('button', { name: 'Kepegawaian' });
  await expect(kepegawaian).toHaveAttribute('aria-expanded', 'true');
  await kepegawaian.click();
  await expect(kepegawaian).toHaveAttribute('aria-expanded', 'false');
  await expect(sidebar.getByRole('link', { name: 'Struktur Unit' })).toBeHidden();
  await kepegawaian.click();
  await expect(sidebar.getByRole('link', { name: 'Struktur Unit' })).toBeVisible();
});

test('admin roster accordion still toggles after grouping', async ({ page }) => {
  await loginAs(page, 'admin');
  await page.goto('/dashboard');

  const sidebar = page.locator('aside');
  const rosterButton = sidebar.getByRole('button', { name: 'Jadwal Roster' });

  await expect(rosterButton).toHaveAttribute('aria-expanded', 'true');
  await rosterButton.click();
  await expect(rosterButton).toHaveAttribute('aria-expanded', 'false');
  await expect(sidebar.getByRole('link', { name: 'Jadwal Kerja' })).toBeHidden();
  await rosterButton.click();
  await expect(sidebar.getByRole('link', { name: 'Jadwal Kerja' })).toBeVisible();
});
