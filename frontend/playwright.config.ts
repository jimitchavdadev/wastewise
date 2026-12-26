import fs from 'node:fs';
import { defineConfig } from '@playwright/test';

const chromePath =
  process.env.CHROME_BIN ||
  process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH || undefined;

export default defineConfig({
  testDir: './e2e',
  timeout: 30000,
  use: {
    baseURL: process.env.E2E_BASE_URL || 'http://127.0.0.1:13106',
    headless: true,
    launchOptions: fs.existsSync(chromePath) ? { executablePath: chromePath, args: ['--no-sandbox'] } : undefined,
  },
});
