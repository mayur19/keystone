import { defineConfig } from "@playwright/test";

// The harness starts its own server on a generated 10,000-activity schedule.
// Run `make build web` first so bin/keystone and web/dist exist.
export default defineConfig({
  testDir: ".",
  timeout: 120_000,
  workers: 1,
  reporter: [["list"]],
  use: {
    baseURL: "http://127.0.0.1:8099",
    channel: process.env.KEYSTONE_CHROME_CHANNEL ?? "chrome",
    viewport: { width: 1600, height: 900 },
  },
  webServer: {
    command: "../../bin/keystone -generate 10000 -seed 20270104 -addr 127.0.0.1:8099 -web ../../web",
    url: "http://127.0.0.1:8099/api/health",
    reuseExistingServer: false,
    timeout: 60_000,
  },
});
