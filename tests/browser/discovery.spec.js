import { test, expect } from "@playwright/test";
async function pageOnNetwork(browser, ip, name) {
  const context = await browser.newContext({ acceptDownloads: true });
  await context.addCookies([
    { name: "dropfile_test_ip", value: ip, url: "http://localhost:8786" },
  ]);
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto("/");
  await expect(page.locator("#device-name")).toBeEnabled();
  await page.getByLabel("You appear as").fill(name);
  await page.getByLabel("You appear as").press("Tab");
  return { page, context, errors };
}
test("radar discovers only its network and connects with receiver approval", async ({
  browser,
}) => {
  const a = await pageOnNetwork(browser, "203.0.113.77", "My Laptop"),
    b = await pageOnNetwork(browser, "203.0.113.77", "My Phone"),
    outside = await pageOnNetwork(browser, "203.0.113.88", "Other Network");
  await expect(
    a.page.getByRole("button", { name: "Connect to My Phone", exact: true }),
  ).toBeVisible();
  await expect(
    a.page.getByRole("button", {
      name: "Connect to Other Network",
      exact: true,
    }),
  ).toHaveCount(0);
  await expect(outside.page.locator(".device-node")).toHaveCount(0);
  await a.page
    .getByRole("button", { name: "Connect to My Phone", exact: true })
    .click();
  await expect(a.page.locator("#waiting")).toBeVisible();
  await expect(b.page.locator("#request-name")).toHaveText(
    "My Laptop wants to connect",
  );
  await expect(a.page.locator("#files")).toBeHidden();
  await b.page
    .getByRole("button", { name: "Accept connection", exact: true })
    .click();
  await expect(a.page.locator("#files")).toBeEnabled();
  await expect(a.page.locator("#peer-name")).toHaveText("My Phone");
  await a.page
    .locator("#files")
    .setInputFiles({
      name: "from-radar.txt",
      mimeType: "text/plain",
      buffer: Buffer.from("radar connection works"),
    });
  await expect(b.page.locator("#offer-name")).toHaveText("from-radar.txt");
  await b.page
    .getByRole("button", { name: "Accept file", exact: true })
    .click();
  await expect(b.page.locator("#download")).toBeVisible();
  await a.page.getByRole("button", { name: "Disconnect", exact: true }).click();
  await expect(b.page.locator("#pairing")).toBeVisible();
  await expect(
    a.page.getByRole("button", { name: "Connect to My Phone", exact: true }),
  ).toBeVisible();
  for (const device of [a, b, outside]) {
    expect(device.errors).toEqual([]);
    await device.context.close();
  }
});
test("visibility and closing a device remove its radar node", async ({
  browser,
}) => {
  const a = await pageOnNetwork(browser, "203.0.113.90", "Visible Laptop"),
    b = await pageOnNetwork(browser, "203.0.113.90", "Visible Phone");
  const node = a.page.getByRole("button", {
    name: "Connect to Visible Phone",
    exact: true,
  });
  await expect(node).toBeVisible();
  await b.page.getByLabel("Visible", { exact: true }).uncheck();
  await expect(node).toHaveCount(0);
  await b.page.getByLabel("Visible", { exact: true }).check();
  await expect(node).toBeVisible();
  await b.context.close();
  await expect(node).toHaveCount(0);
  expect(a.errors).toEqual([]);
  await a.context.close();
});
