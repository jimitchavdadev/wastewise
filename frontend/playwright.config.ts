import fs from 'node:fs';
import { defineConfig } from '@playwright/test';

const chromePath =
  process.env.CHROME_BIN ||
  '/home/zoro/.cache/ms-playwright/chromium_headless_shell-1243/chrome-headless-shell-linux64/chrome-headless-shell';

export default defineConfig({
  testDir: './e2e',
  timeout: 30000,
  use: {
    baseURL: process.env.E2E_BASE_URL || 'http://127.0.0.1:13106',
    headless: true,
    launchOptions: fs.existsSync(chromePath) ? { executablePath: chromePath, args: ['--no-sandbox'] } : undefined,
  },
});
