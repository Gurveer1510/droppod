import { test, expect } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { createHash } from "node:crypto";
let ip = 1;
async function devices(browser) {
  const context = await browser.newContext({
    acceptDownloads: true,
  });
  await context.addCookies([
    {
      name: "dropfile_test_ip",
      value: `198.18.0.${ip++}`,
      url: "http://localhost:8786",
    },
  ]);
  const a = await context.newPage(),
    b = await context.newPage();
  const errors = [],
    frames = [];
  for (const p of [a, b])
    p.on("websocket", (socket) =>
      socket.on("framesent", (frame) => frames.push(String(frame.payload))),
    );
  for (const p of [a, b]) p.on("pageerror", (e) => errors.push(e.message));
  await Promise.all([a.goto("/"), b.goto("/")]);
  return { a, b, context, errors, frames };
}
async function pair(a, b) {
  await a.locator("#manual > summary").click();
  await a.getByRole("button", { name: "Create a room", exact: true }).click();
  await expect(a.locator("#room-code")).toHaveText(/^[0-9]{6}$/);
  const code = await a.locator("#room-code").textContent();
  await expect(a.locator("#qr svg")).toBeVisible();
  await b.locator("#manual > summary").click();
  await b.getByLabel("Room code", { exact: true }).fill(code);
  await b.getByRole("button", { name: "Join", exact: true }).click();
  await a
    .getByRole("button", { name: "Accept connection", exact: true })
    .click();
  await expect(b.locator("#phrase")).toHaveText(/\S/);
  await expect(a.locator("#phrase")).toHaveText(
    await b.locator("#phrase").textContent(),
  );
  await expect(a.locator("#connection")).toContainText("Connected", {
    timeout: 20000,
  });
  await expect(b.locator("#connection")).toContainText("Connected", {
    timeout: 20000,
  });
  return code;
}
test("real WebRTC transfers boundary files with consent, digest and explicit release", async ({
  browser,
}) => {
  test.setTimeout(150000);
  const { a, b, context, errors, frames } = await devices(browser);
  await pair(a, b);
  expect(frames.some(frame => JSON.parse(frame).type === "ice_config_request")).toBe(false);
  const payloads = [
    Buffer.alloc(0),
    Buffer.from([0, 255, 128, 1]),
    Buffer.alloc(16384, 71),
    Buffer.alloc(16385, 33),
    Buffer.alloc(1048576, 57),
    Buffer.alloc(10485760, 91),
  ];
  await a.locator("#files").setInputFiles(
    payloads.map((buffer, i) => ({
      name: `fixture-${i}.bin`,
      mimeType: "application/octet-stream",
      buffer,
    })),
  );
  for (let i = 0; i < payloads.length; i++) {
    await expect(b.locator("#offer-name")).toHaveText(`fixture-${i}.bin`);
    await expect(b.locator("#offer")).toBeVisible();
    await expect(b.locator("#download")).toBeHidden();
    await b.getByRole("button", { name: "Accept file", exact: true }).click();
    await expect(b.locator("#download")).toBeVisible({ timeout: 100000 });
    await expect(a.locator("#transfer-state")).toContainText(
      "Verified by receiver",
    );
    const downloadPromise = b.waitForEvent("download");
    await b.getByRole("link", { name: "Download file", exact: true }).click();
    const download = await downloadPromise;
    const actual = await readFile(await download.path());
    expect(createHash("sha256").update(actual).digest("hex")).toBe(
      createHash("sha256").update(payloads[i]).digest("hex"),
    );
    await b
      .getByRole("button", {
        name: "Release this file & continue",
        exact: true,
      })
      .click();
  }
  expect(errors).toEqual([]);
  expect(
    frames.some(
      (frame) =>
        frame.includes("fixture-") ||
        frame.includes("sha256") ||
        frame.includes("file_offer"),
    ),
  ).toBe(false);
  await context.close();
});
test("cancelling an active real transfer leaves the room reusable", async ({
  browser,
}) => {
  const { a, b, context, errors } = await devices(browser);
  await pair(a, b);
  await a.locator("#files").setInputFiles({
    name: "cancel-large.bin",
    mimeType: "application/octet-stream",
    buffer: Buffer.alloc(10485760, 5),
  });
  await expect(b.locator("#offer")).toBeVisible();
  await b.getByRole("button", { name: "Accept file", exact: true }).click();
  await b.getByRole("button", { name: "Cancel transfer", exact: true }).click();
  await expect(a.locator("#transfer-state")).toHaveText("Transfer cancelled");
  await expect(b.locator("#transfer-state")).toHaveText("Transfer cancelled");
  await a.locator("#files").setInputFiles({
    name: "after-cancel.txt",
    mimeType: "text/plain",
    buffer: Buffer.from("still connected"),
  });
  await expect(b.locator("#offer-name")).toHaveText("after-cancel.txt");
  await b.getByRole("button", { name: "Accept file", exact: true }).click();
  await expect(b.locator("#download")).toBeVisible();
  expect(errors).toEqual([]);
  await context.close();
});
test("invite fragment is consumed, join requires confirmation, and rejection permits retry", async ({
  browser,
}) => {
  const { a, b, context, errors } = await devices(browser);
  await a.locator("#manual > summary").click();
  await a.getByRole("button", { name: "Create a room", exact: true }).click();
  // Obtain the invite by exercising Copy invite link with a clipboard permission.
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await a
    .getByRole("button", { name: "Copy invite link", exact: true })
    .click();
  const invite = await a.evaluate(() => navigator.clipboard.readText());
  await b.goto(invite);
  await expect(b.locator("#waiting")).toBeVisible();
  expect(new URL(b.url()).hash).toBe("");
  await expect(a.locator("#confirmation")).toBeVisible();
  await expect(a.locator("#invite")).toBeHidden();
  await a
    .getByRole("button", { name: "Decline connection", exact: true })
    .click();
  await expect(b.locator("#pairing")).toBeVisible();
  await expect(a.locator("#invite")).toBeVisible();
  await b.goto(invite);
  await expect(b.locator("#waiting")).toBeVisible();
  await a
    .getByRole("button", { name: "Accept connection", exact: true })
    .click();
  await expect(b.locator("#paired")).toBeVisible();
  expect(errors).toEqual([]);
  await context.close();
});
test("decline, oversize, malicious filename rendering and peer loss are visible", async ({
  browser,
}) => {
  const { a, b, context, errors } = await devices(browser);
  await pair(a, b);
  await a.locator("#files").setInputFiles({
    name: "<img onerror=alert(1)>.txt",
    mimeType: "text/plain",
    buffer: Buffer.from("hello"),
  });
  await expect(b.locator("#offer")).toBeVisible();
  await expect(b.locator("#offer-name")).toHaveText(
    "<img onerror=alert(1)>.txt",
  );
  await expect(b.locator("#offer-name img")).toHaveCount(0);
  await b.getByRole("button", { name: "Decline file", exact: true }).click();
  await expect(a.locator("#transfer-state")).toContainText("declined");
  await a.locator("#files").evaluate((input) => {
    Object.defineProperty(input, "files", {
      configurable: true,
      value: [{ name: "too-big.bin", size: 104857601 }],
    });
    input.dispatchEvent(new Event("change", { bubbles: true }));
  });
  await expect(a.locator("#error")).toContainText("at most");
  await a.getByRole("button", { name: "Disconnect", exact: true }).click();
  await expect(b.locator("#pairing")).toBeVisible();
  expect(errors).toEqual([]);
  await context.close();
});
test("mobile layout keeps the primary controls inside the viewport", async ({
  browser,
}) => {
  const context = await browser.newContext({
      viewport: { width: 390, height: 844 },
    }),
    page = await context.newPage();
  await page.goto("/");
  await expect(page.locator("#device-name")).toBeVisible();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  await context.close();
});
