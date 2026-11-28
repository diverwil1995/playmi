import { defineConfig, devices } from "@playwright/test";

// The tests drive the real stack: the Go server on 18080 proxies pages to `next dev` on 13000, exactly as a
// phone sees it in development. Ports differ from the usual ones so a running dev setup does not interfere.
export default defineConfig({
  testDir: "e2e",
  timeout: 60_000,
  fullyParallel: false,
  workers: 1,
  reporter: [["list"]],
  use: { baseURL: "http://localhost:18080", trace: "retain-on-failure" },
  projects: [
    { name: "iphone", use: { ...devices["iPhone 13"] } },
    { name: "android", use: { ...devices["Pixel 7"] } },
  ],
  webServer: [
    {
      command: "npx next dev --port 13000",
      env: { NEXT_DIST_DIR: ".next-e2e" },
      url: "http://localhost:13000",
      reuseExistingServer: false,
      timeout: 120_000,
    },
    {
      command: "go run ./cmd/server",
      cwd: "../backend",
      url: "http://localhost:18080/livez",
      env: { PORT: "18080", INSECURE_COOKIES: "1", FRONTEND_DEV_URL: "http://localhost:13000" },
      reuseExistingServer: false,
      timeout: 120_000,
    },
  ],
});
