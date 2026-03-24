import { defineConfig } from "@playwright/test";

const site = process.env.WEB_ORIGIN ?? "http://localhost:3000";

// Needs a migrated, seeded database. Starts the API and website if they aren't running.
export default defineConfig({
  testDir: "e2e",
  workers: 1,
  use: {
    baseURL: site,
    channel: process.env.CI ? undefined : process.platform === "win32" ? "msedge" : "chrome",
    trace: "retain-on-failure",
  },
  webServer: [
    { command: "go -C ../api run . serve", url: "http://127.0.0.1:8080/api/health", reuseExistingServer: true, timeout: 120_000 },
    { command: process.env.CI ? "pnpm start" : `pnpm dev --port ${new URL(site).port || 3000}`, url: `${site}/login`, reuseExistingServer: true },
  ],
});
