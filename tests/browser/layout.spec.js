import { test, expect } from "@playwright/test";

test("Drift keeps the empty view inside a short window", async ({ browser }) => {
  const context = await browser.newContext({ viewport: { width: 578, height: 589 } });
  try {
    const page = await context.newPage();
    await page.goto("/");
    await expect(page.locator("#device-name")).toBeEnabled();
    expect(await page.locator(".identity").evaluate((el) => el.getBoundingClientRect().bottom)).toBeLessThanOrEqual(589);
    expect(await page.evaluate(() => document.documentElement.scrollHeight)).toBeLessThanOrEqual(589);
  } finally {
    await context.close();
  }
});

for (const viewport of [
  { width: 320, height: 740 },
  { width: 390, height: 844 },
  { width: 1440, height: 900 },
]) {
  test(`Drift keeps six nearby devices and utility panels usable at ${viewport.width}px`, async ({ browser }) => {
    const context = await browser.newContext({ viewport });
    try {
      await context.addCookies([
        { name: "dropfile_test_ip", value: `203.0.113.${viewport.width === 320 ? 201 : viewport.width === 390 ? 202 : 203}`, url: "http://localhost:8786" },
      ]);
      const pages = [];
      for (let i = 0; i < 8; i++) {
        const page = await context.newPage();
        pages.push(page);
        await page.goto("/");
        await expect(page.locator("#device-name")).toBeEnabled();
        await page.getByLabel("You appear as").fill(`Nearby device ${i}`);
        await page.getByLabel("You appear as").press("Tab");
      }
      const page = pages[0];
      await expect(page).toHaveTitle("Drift · Nearby sharing");
      await expect(page.locator(".device-node")).toHaveCount(6);
      await expect(page.locator("#nearby-title")).toHaveText("7 devices nearby");
      for (const node of await page.locator(".device-node").all()) {
        expect(await node.evaluate((button) => {
          const r = button.querySelector(".device-icon").getBoundingClientRect();
          const hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
          return r.x >= 0 && r.right <= innerWidth && r.y >= 0 && r.bottom <= innerHeight && hit?.closest("button") === button;
        })).toBe(true);
      }
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(viewport.width);
      await page.locator("#additional-devices > summary").click();
      await expect(page.locator(".extra-device")).toHaveCount(1);
      await expect(page.locator(".extra-device")).toBeVisible();
      await page.locator(".extra-device").press("Escape");
      await expect(page.locator("#additional-devices")).not.toHaveAttribute("open");
      await page.locator("#manual > summary").click();
      await expect(page.getByRole("button", { name: "Create a room", exact: true })).toBeVisible();
      expect(await page.locator("#manual .popover-content").evaluate((el) => {
        const r = el.getBoundingClientRect();
        return r.x >= 0 && r.right <= innerWidth;
      })).toBe(true);
      await page.getByLabel("Room code", { exact: true }).press("Escape");
      await expect(page.locator("#manual")).not.toHaveAttribute("open");
      await page.locator(".about > summary").click();
      await expect(page.getByRole("heading", { name: "About Drift" })).toBeVisible();
      await page.locator(".about > summary").press("Escape");
      await expect(page.locator(".about")).not.toHaveAttribute("open");
    } finally {
      await context.close();
    }
  });
}
