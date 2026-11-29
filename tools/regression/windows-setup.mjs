import assert from "node:assert/strict";
import { chromium } from "playwright";
import { blockExternalRequests, closeBrowser } from "./browser-network.mjs";

let text = "";
for await (const part of process.stdin) text += part;
const input = JSON.parse(text);
const origin = new URL(input.base);
assert.equal(origin.hostname, "127.0.0.1");
assert.equal(origin.protocol, "http:");

const browser = await chromium.launch({ headless: true });
try {
  const context = await browser.newContext();
  await blockExternalRequests(context, origin);
  await context.addInitScript(() => localStorage.setItem("railkeeper.settings.language", "de"));
  const page = await context.newPage();
  await page.goto(input.base);
  await page.getByRole("heading", { name: "Ersteinrichtung", exact: true }).waitFor();
  const name = page.getByLabel("Benutzername", { exact: true });
  const code = page.getByLabel("Einrichtungscode", { exact: true });
  if (input.mode === "loopback") {
    assert.equal(await code.count(), 0);
    assert.equal(await page.getByText(/setup-code\.txt/).count(), 0);
    for (const [theme, width] of [["light", 1280], ["dark", 390]]) {
      await page.evaluate((theme) => { document.documentElement.dataset.theme = theme; }, theme);
      await page.setViewportSize({ width, height: 900 });
      await name.focus();
      assert.ok(await name.evaluate((element) => element === document.activeElement));
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth));
      await page.screenshot({ path: `${input.output}/setup-${theme}-${width}.png` });
    }
    const denied = await page.request.post(input.base + "/api/v1/setup/admin", {
      headers: { Origin: input.base, "X-Forwarded-For": "127.0.0.1" }, data: input.credentials,
    });
    assert.equal(denied.status(), 403);
    assert.equal((await denied.json()).error, "local_setup_only");
  } else {
    await code.fill(input.setupCode);
  }
  await name.fill(input.credentials.username);
  await page.getByLabel("E-Mail-Adresse", { exact: true }).fill(input.credentials.email);
  await page.getByLabel("Passwort", { exact: true }).fill(input.credentials.password);
  await page.getByLabel("Passwort wiederholen", { exact: true }).fill(input.credentials.password);
  const created = page.waitForResponse((response) => response.url().endsWith("/api/v1/setup/admin"));
  await page.getByRole("button", { name: "Admin erstellen", exact: true }).click();
  assert.equal((await created).status(), 201);
  await page.getByRole("button", { name: "Anmelden", exact: true }).waitFor();
} finally {
  await closeBrowser(browser);
}
