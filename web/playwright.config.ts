import { defineConfig, devices } from "@playwright/test";

const port = 3016;
const baseURL = `http://localhost:${port}`;

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  use: {
    baseURL,
    trace: "on-first-retry",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: "sh e2e/start-server.sh",
    url: `${baseURL}/ping`,
    reuseExistingServer: false,
    timeout: 120_000,
  },
});
