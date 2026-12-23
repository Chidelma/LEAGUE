import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: 'tests/browser',
  outputDir: 'dist/test-results',
  reporter: 'list',
  use: { baseURL: 'http://127.0.0.1:18477' },
  webServer: {
    command: 'bun tests/support/serve.ts',
    url: 'http://127.0.0.1:18477',
    timeout: 60000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5000 },
  },
})
