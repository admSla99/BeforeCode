import { defineConfig } from "@playwright/test";

// Starts the built app (npm run build first); needs no browser of Playwright.
export default defineConfig({
  testDir: "e2e",
  timeout: 60_000,
  expect: { timeout: 15_000 },
  forbidOnly: !!process.env.CI,
  workers: 1,
  reporter: "list",
});
