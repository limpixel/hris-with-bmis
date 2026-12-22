import { readFile } from 'node:fs/promises';
import { test, expect, type Page } from '@playwright/test';
import { loginAs } from './helpers';

const openApprovalPage = async (page: Page) => {
  await page.goto('/payroll/validasi-approval');
  await expect(
    page.getByRole('heading', { name: 'Validasi & Approval', level: 1 }),
  ).toBeVisible({ timeout: 20_000 });
};

test('admin sees approval summary, table, and activity', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  const breadcrumb = page.locator('nav[aria-label="Breadcrumb Halaman"]');
  await expect(breadcrumb.getByText('Payroll')).toBeVisible();
  await expect(breadcrumb.getByText('Validasi & Approval')).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Validasi & Approval', level: 1 })).toBeVisible();
  await expect(
    page.getByText('Persetujuan admin atas pengajuan cuti, SPKL, dan lembur pegawai.'),
  ).toBeVisible();

  await expect(page.getByTestId('stat-menunggu')).toHaveText('3');
  await expect(page.getByTestId('stat-disetujui')).toHaveText('3');
  await expect(page.getByTestId('stat-ditolak')).toHaveText('2');
  await expect(page.getByTestId('stat-total')).toHaveText('8');

  await expect(page.locator('tbody tr')).toHaveCount(8);
  const andi = page.locator('tbody tr', { hasText: 'Andi Wijaya' });
  await expect(andi.getByText('12345')).toBeVisible();
  await expect(andi.getByText('SPKL')).toBeVisible();
  await expect(andi.getByText('Rp 8.500.000')).toBeVisible();
  await expect(andi.getByRole('cell').nth(4)).toHaveText('5');
  await expect(andi.getByText('Menunggu')).toBeVisible();

  const citra = page.locator('tbody tr', { hasText: 'Citra Dewi' });
  await expect(citra.getByRole('cell').nth(3)).toHaveText('Rp 8.500.000');
  await expect(citra.getByRole('cell').nth(4)).toHaveText('0');
  await expect(citra.getByText('Disetujui')).toBeVisible();

  await expect(page.getByTestId('activity-item')).toHaveCount(3);
  await expect(page.getByTestId('activity-item').first()).toContainText('Citra Dewi');
});

test('search, status, and type filters combine and reset', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  const search = page.getByPlaceholder('Cari nama atau NIP pegawai...');
  await search.fill('budi');
  await expect(page.locator('tbody tr')).toHaveCount(1);
  await expect(page.getByText('Menampilkan 1 dari 8 pengajuan')).toBeVisible();

  await search.fill('');
  await page.getByLabel('Filter status').selectOption('Disetujui');
  await expect(page.locator('tbody tr')).toHaveCount(3);

  await page.getByLabel('Filter jenis').selectOption('Cuti');
  await expect(page.locator('tbody tr')).toHaveCount(2);
  await expect(page.locator('tbody tr', { hasText: 'Citra Dewi' })).toBeVisible();
  await expect(page.locator('tbody tr', { hasText: 'Gita Lestari' })).toBeVisible();

  await page.getByRole('button', { name: 'Hapus filter' }).click();
  await expect(page.locator('tbody tr')).toHaveCount(8);
});

test('empty filter result shows a reset action', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  await page.getByPlaceholder('Cari nama atau NIP pegawai...').fill('zzz');
  await expect(page.getByText('Tidak ada pengajuan yang cocok dengan filter.')).toBeVisible();

  await page.getByRole('button', { name: 'Hapus filter' }).click();
  await expect(page.locator('tbody tr')).toHaveCount(8);
});

for (const rawCorrupt of ['not-json', '{}', 'null']) {
  test(`corrupt approval storage (${rawCorrupt}) shows an error and recovers`, async ({
    page,
  }) => {
    await loginAs(page, 'admin');
    await page.goto('/dashboard');
    await page.evaluate(
      (raw) => localStorage.setItem('bmis_shared_payroll_approval_v1', raw),
      rawCorrupt,
    );
    await openApprovalPage(page);

    const alert = page.getByRole('alert');
    await expect(alert).toContainText('Data pengajuan gagal dimuat.');

    await page.evaluate(() => localStorage.removeItem('bmis_shared_payroll_approval_v1'));
    await alert.getByRole('button', { name: 'Coba lagi' }).click();
    await expect(page.locator('tbody tr', { hasText: 'Andi Wijaya' })).toBeVisible();
  });
}

test('admin link is active inside the settings accordion', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  const link = page.locator('aside').getByRole('link', { name: 'Validasi & Approval' });
  await expect(link).toBeVisible();
  await expect(link).toHaveCSS('color', 'rgb(0, 88, 190)');
  const accordion = page.locator('aside').getByRole('button', { name: 'Pengaturan Payroll' });
  await expect(accordion).toHaveAttribute('aria-current', 'page');
  await expect(accordion).toHaveAttribute('aria-expanded', 'true');
});

test('employee cannot see the link or open the page', async ({ page }) => {
  await loginAs(page, 'employee');
  await page.goto('/payroll/validasi-approval');

  await expect(page).toHaveURL(/\/presensi\/user/, { timeout: 20_000 });
  await expect(page.locator('aside').getByText('Validasi & Approval')).toHaveCount(0);
});

test('admin approves a pending request and the decision persists', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  const row = page.locator('tbody tr', { hasText: 'Andi Wijaya' });
  await row.getByRole('button', { name: 'Setujui pengajuan Andi Wijaya' }).click();

  const dialog = page.getByRole('alertdialog');
  await expect(dialog).toContainText('Andi Wijaya - SPKL akan disetujui.');
  await dialog.getByRole('button', { name: 'Setujui' }).click();

  await expect(page.getByText('Pengajuan Andi Wijaya disetujui.')).toBeVisible();
  await expect(row.getByText('Disetujui')).toBeVisible();
  await expect(row.getByRole('button')).toHaveCount(0);
  await expect(page.getByTestId('stat-menunggu')).toHaveText('2');
  await expect(page.getByTestId('stat-disetujui')).toHaveText('4');
  await expect(
    page.getByTestId('activity-item').filter({ hasText: 'Andi Wijaya' }),
  ).toContainText('SPKL disetujui');

  await page.reload();
  await expect(page.locator('tbody tr', { hasText: 'Andi Wijaya' })).toContainText(
    'Disetujui',
  );
});

test('admin rejects a pending request', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  const row = page.locator('tbody tr', { hasText: 'Budi Santoso' });
  await row.getByRole('button', { name: 'Tolak pengajuan Budi Santoso' }).click();

  const dialog = page.getByRole('alertdialog');
  await expect(dialog).toContainText('Budi Santoso - SPKL akan ditolak.');
  await dialog.getByRole('button', { name: 'Tolak' }).click();

  await expect(page.getByText('Pengajuan Budi Santoso ditolak.')).toBeVisible();
  await expect(row.getByText('Ditolak')).toBeVisible();
  await expect(row.getByRole('button')).toHaveCount(0);
  await expect(page.getByTestId('stat-menunggu')).toHaveText('2');
  await expect(page.getByTestId('stat-ditolak')).toHaveText('3');
});

test('export downloads the filtered approvals as CSV', async ({ page }) => {
  await loginAs(page, 'admin');
  await openApprovalPage(page);

  await page.getByLabel('Filter status').selectOption('Ditolak');

  const downloadPromise = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Ekspor Data' }).click();
  const download = await downloadPromise;

  expect(download.suggestedFilename()).toBe('validasi-approval-payroll.csv');
  const filePath = await download.path();
  expect(filePath).not.toBeNull();
  const content = await readFile(filePath!, 'utf8');

  expect(content).toContain(
    'No,Nama Pegawai,NIP,Jenis,Gaji Pokok,Lembur (Jam),Tanggal Pengajuan,Status',
  );
  expect(content).toContain('Dedi Pramana');
  expect(content).toContain('Hendra Saputra');
  expect(content).not.toContain('Andi Wijaya');
});
