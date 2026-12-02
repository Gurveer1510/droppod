import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./tests/browser",
  timeout: 45000,
  workers: 1,
  fullyParallel: false,
  reporter: "list",
  use: {
    baseURL: "http://localhost:8786",
    browserName: "chromium",
    headless: true,
    acceptDownloads: true,
  },
  webServer: [
    {
      command: "go run ./cmd",
      url: "http://localhost:8787/healthz",
      timeout: 60000,
      reuseExistingServer: false,
      env: {
        LISTEN_ADDR: "127.0.0.1:8787",
        PUBLIC_ORIGIN: "http://localhost:8786",
        ADMIN_ADDR: "127.0.0.1:9098",
        TRUSTED_PROXIES: "127.0.0.1/32,::1/128",
        MAX_PER_IP: "100",
        MAX_FILE_BYTES: "104857600",
        MAX_BATCH_BYTES: "524288000",
        MAX_FILES: "20",
      },
    },
    {
      command: "node tests/support/proxy.js",
      url: "http://localhost:8786/healthz",
      timeout: 60000,
      reuseExistingServer: false,
    },
  ],
});
