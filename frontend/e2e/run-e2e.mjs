import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { chromium } from '/home/zoro/Roger/Projects/All-Stack/Urban/civicos/frontend/node_modules/playwright/index.mjs';

const BASE_URL = process.env.E2E_WEB_URL || 'http://127.0.0.1:13106';
const OUT_DIR = path.resolve(process.cwd(), '../test-results');
fs.mkdirSync(OUT_DIR, { recursive: true });

const browser = await chromium.launch({
  executablePath: '/home/zoro/.cache/ms-playwright/chromium-1243/chrome-linux64/chrome',
  args: ['--no-sandbox', '--disable-gpu'],
});

const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
const consoleErrors = [];
const pageErrors = [];
page.on('console', (m) => {
  if (m.type() === 'error') consoleErrors.push(m.text());
});
page.on('pageerror', (e) => pageErrors.push(e.message));

try {
  await page.goto(BASE_URL, { waitUntil: 'networkidle' });
  await page.getByRole('heading', { name: 'WasteWise Smart Waste Management' }).waitFor();
  await page.locator('text=BIN-101').first().waitFor();

  // 1. Update BIN-102 fill to 82%
  await page.locator('#report-bin').selectOption('BIN-102');
  await page.locator('#report-fill').fill('82');
  await page.getByRole('button', { name: 'Update Fill' }).click();
  await page.locator('[role="status"]', { hasText: 'Updated BIN-102 to 82%' }).waitFor();

  await page.reload({ waitUntil: 'networkidle' });
  await page.locator('text=BIN-102 (Mission · LANDFILL)').waitFor();
  await page.locator('text=Fill: 82% · PICKUP_DUE').waitFor();

  // 2. Optimize route
  await page.getByRole('button', { name: 'Optimize Route' }).click();
  await page.locator('[role="status"]', { hasText: 'Planned ' }).waitFor();

  // 3. Collect BIN-102
  await page.getByRole('button', { name: 'Collect BIN-102' }).click();
  await page.locator('[role="status"]', { hasText: 'Collected BIN-102' }).waitFor();
  await page.reload({ waitUntil: 'networkidle' });
  await page.getByRole('button', { name: 'Collect BIN-102' }).waitFor();
  const isEmptyDisabled = await page.getByRole('button', { name: 'Collect BIN-102' }).isDisabled();
  assert.equal(isEmptyDisabled, true, 'BIN-102 Collect button should be disabled after collection');

  // 4. Blank missed pickup validation
  await page.getByRole('button', { name: 'Report' }).click();
  await page.locator('[role="alert"]', { hasText: 'Please enter a missed pickup reason' }).waitFor();

  // 5. Submit valid missed pickup & resolve it
  const note = `Gate locked E2E ${Date.now()}`;
  await page.getByLabel('Missed pickup bin').selectOption('BIN-101');
  await page.getByLabel('Missed pickup reason').fill(note);
  await page.getByRole('button', { name: 'Report' }).click();
  await page.locator(`text=${note}`).waitFor();

  await page.reload({ waitUntil: 'networkidle' });
  const missedRow = page.locator('div', { hasText: note }).filter({ has: page.getByRole('button', { name: /Resolve missed pickup/ }) }).last();
  await missedRow.getByRole('button', { name: /Resolve missed pickup/ }).click();
  await page.locator('[role="status"]', { hasText: 'resolved' }).waitFor();
  await page.reload({ waitUntil: 'networkidle' });
  await page.locator(`text=${note} [RESOLVED]`).waitFor();

  // Restore BIN-102 to 42%
  await page.locator('#report-bin').selectOption('BIN-102');
  await page.locator('#report-fill').fill('42');
  await page.getByRole('button', { name: 'Update Fill' }).click();
  await page.locator('[role="status"]', { hasText: 'Updated BIN-102 to 42%' }).waitFor();

  // 6. Responsive checks
  for (const vp of [
    { name: 'desktop', width: 1280, height: 800 },
    { name: 'tablet', width: 768, height: 1024 },
    { name: 'mobile', width: 375, height: 812 },
  ]) {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await page.waitForTimeout(150);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
    assert.equal(overflow, false, `Horizontal overflow detected at ${vp.name} (${vp.width}px)`);
    await page.screenshot({ path: path.join(OUT_DIR, `wastewise-${vp.name}.png`), fullPage: true });
  }

  assert.deepEqual(consoleErrors, [], `Console errors: ${consoleErrors.join('; ')}`);
  assert.deepEqual(pageErrors, [], `Page errors: ${pageErrors.join('; ')}`);
  console.log('WASTEWISE E2E PASSED (desktop, tablet, mobile, persistence, validation, zero console errors)');
} finally {
  await browser.close();
}
