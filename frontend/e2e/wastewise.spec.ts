import { expect, test } from '@playwright/test';

test('WasteWise reports missed pickup, optimizes route, persists across reload, and supports mobile layout', async ({ page }) => {
  const consoleErrors: string[] = [];
  const pageErrors: string[] = [];
  page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
  page.on('pageerror', (e) => pageErrors.push(e.message));

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/');
  await expect(page.getByRole('heading', { name: /WasteWise Smart Waste Management/ })).toBeVisible();
  await expect(page.getByText(/Smart Bins/)).toBeVisible();
  await page.screenshot({ path: '../docs/assets/screenshots/e2e-dashboard.png', fullPage: true });

  await page.getByRole('button', { name: 'Optimize Route' }).click();
  await expect(page.getByRole('status')).toBeVisible();

  const reason = `E2E Blocked Alley ${Date.now().toString().slice(-4)}`;
  await page.getByLabel('Missed pickup reason').fill(reason);
  await page.getByRole('button', { name: 'Report', exact: true }).click();
  await expect(page.getByText(reason)).toBeVisible();
  await page.screenshot({ path: '../docs/assets/screenshots/e2e-workflow.png', fullPage: true });

  await page.reload();
  await expect(page.getByText(reason)).toBeVisible();

  await page.setViewportSize({ width: 390, height: 844 });
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 2);
  expect(overflow).toBe(false);
  await page.screenshot({ path: '../docs/assets/screenshots/e2e-mobile.png', fullPage: true });

  expect(consoleErrors).toEqual([]);
  expect(pageErrors).toEqual([]);
});
