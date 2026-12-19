import { test, expect } from "@playwright/test";

test("Drift is installable and recovers from an offline launch", async ({ page, context }) => {
  await page.goto("/");
  await expect(page.locator("#device-name")).toBeEnabled();
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
    if (!navigator.serviceWorker.controller)
      await new Promise(resolve => navigator.serviceWorker.addEventListener("controllerchange", resolve, { once: true }));
  });
  const chrome = await context.newCDPSession(page);
  const manifest = await chrome.send("Page.getAppManifest");
  expect(manifest.errors).toEqual([]);
  expect(JSON.parse(manifest.data).display).toBe("standalone");
  expect((await chrome.send("Page.getInstallabilityErrors")).installabilityErrors).toEqual([]);
  const cached = await page.evaluate(async () => {
    const cache = await caches.open("drift-offline-v1");
    return (await cache.keys()).map(req => new URL(req.url).pathname).sort();
  });
  expect(cached).toEqual(["/icons/drift-192.png", "/offline.css", "/offline.html", "/offline.js"]);
  await context.setOffline(true);
  const launch = await context.newPage();
  await context.setOffline(true);
  await launch.goto("/");
  await expect(launch.getByRole("heading", { name: "Drift is offline" })).toBeVisible();
  await expect(launch.locator("img")).toHaveJSProperty("naturalWidth", 192);
  await launch.getByRole("button", { name: "Try again" }).click();
  await expect(launch.locator("p")).toContainText("Still offline");
  await context.setOffline(false);
  await expect(launch.locator("#device-name")).toBeEnabled({ timeout: 15000 });
  await expect(launch.locator("#connection")).toContainText("Ready");
});

test("install action requires a click and disappears after installation", async ({ page }) => {
  await page.goto("/");
  await page.locator(".about summary").click();
  await page.evaluate(() => {
    window.prompts = 0;
    const event = new Event("beforeinstallprompt", { cancelable: true });
    event.prompt = () => window.prompts++;
    event.userChoice = Promise.resolve({ outcome: "accepted" });
    window.dispatchEvent(event);
  });
  expect(await page.evaluate(() => window.prompts)).toBe(0);
  await page.getByRole("button", { name: "Install Drift" }).click();
  expect(await page.evaluate(() => window.prompts)).toBe(1);
  await expect(page.locator("#install-options")).toBeHidden();
});
