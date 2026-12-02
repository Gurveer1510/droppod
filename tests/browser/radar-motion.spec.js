import { test, expect } from "@playwright/test";

async function transform(page) {
  return page
    .locator(".radar-sweep")
    .evaluate((el) => getComputedStyle(el).transform);
}
async function expectRotation(page) {
  const before = await transform(page);
  await expect.poll(() => transform(page), { timeout: 2500 }).not.toBe(before);
}
test("radar rotates, pauses and remembers the page motion setting", async ({
  browser,
}) => {
  const context = await browser.newContext({ reducedMotion: "no-preference" });
  const page = await context.newPage();
  await page.goto("/");
  await expect(page.locator("#device-name")).toBeEnabled();
  await expect(
    page.getByRole("button", { name: "Pause radar animation", exact: true }),
  ).toBeVisible();
  await expectRotation(page);
  await page
    .getByRole("button", { name: "Pause radar animation", exact: true })
    .click();
  await expect
    .poll(() =>
      page
        .locator(".radar-sweep")
        .evaluate((el) =>
          el.getAnimations().every((a) => a.playState === "paused"),
        ),
    )
    .toBe(true);
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Start radar animation", exact: true }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: "Start radar animation", exact: true })
    .click();
  await expectRotation(page);
  await context.close();
});
test("reduced-motion defaults to still and allows an explicit start on mobile", async ({
  browser,
}) => {
  const context = await browser.newContext({
    reducedMotion: "reduce",
    viewport: { width: 390, height: 844 },
  });
  const page = await context.newPage();
  await page.goto("/");
  await expect(
    page.getByRole("button", { name: "Start radar animation", exact: true }),
  ).toBeVisible();
  expect(
    await page
      .locator(".radar-sweep")
      .evaluate((el) =>
        el.getAnimations().every((a) => a.playState !== "running"),
      ),
  ).toBe(true);
  await page
    .getByRole("button", { name: "Start radar animation", exact: true })
    .click();
  await expectRotation(page);
  await context.close();
});
