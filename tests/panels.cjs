const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
async function main() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROME || "/usr/bin/chromium",
    headless: true,
  });
  try {
    const page = await browser.newPage({
      viewport: { width: 1000, height: 760 },
    });
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.route("http://127.0.0.1/**", (route) =>
      route.fulfill({
        path: "dist/Simulator.html",
        contentType: "text/html; charset=utf-8",
      }),
    );
    await page.goto("http://127.0.0.1/");
    await page.fill("[name=nick]", "Tester");
    await page.click("#profileForm button");
    await page.evaluate(() => {
      window.samples = [];
      const tick = (t) => {
        samples.push(t);
        if (samples.at(-1) - samples[0] < 700) requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    });
    await page.click("#civil");
    await page.waitForSelector("#fuel");
    await page.waitForTimeout(450);
    console.log(
      "Headless animation rAF cadence",
      await page.evaluate(() =>
        Math.round(
          ((samples.length - 1) * 1000) / (samples.at(-1) - samples[0]),
        ),
      ),
    );
    for (const [id, key] of [
      ["fuel", "F2"],
      ["garage", "F3"],
      ["storage", "F4"],
    ]) {
      if (id === "garage") {
        await page.click("#garage .summary");
        await page.fill("#fleet input", "Test car");
        await page.click("#fleet form button");
        await page.click("#fleet [data-star]");
        await page.click("#examples");
        await page.fill("#fleet input[type=search]", "Pulse");
        assert.equal(await page.locator(".model").count(), 1);
        await page.fill("#fleet input[type=search]", "");
        await page
          .locator(".showroom")
          .screenshot({
            path: "dist/garage.png",
            style: "#hud,#island{visibility:hidden}",
          });
      }
      if (id === "storage") {
        await page.click("#storage .summary");
        await page.selectOption("#homeType", "24");
        await page.fill("#storage [name=used]", "22");
        await page.fill("#storage [name=quantity]", "2");
      }
      await page.click("#" + id + " .head input");
      await page.keyboard.press(key);
      await page.waitForFunction((i) => app.mods[i].state === "Completed", id, {
        timeout: 12000,
      });
      if (id === "storage") {
        assert.equal(await page.locator(".bins i").count(), 36);
        await page
          .locator(".armory")
          .screenshot({
            path: "dist/armory.png",
            style: "#hud,#island{visibility:hidden}",
          });
      }
      await page.click("#" + id + " .x");
    }
    await page.click("#hubOpen");
    await page.click("[data-tab=dev]");
    await page.getByText("Потеря соединения", { exact: true }).click();
    assert.match(await page.textContent("#devLog"), /Потеря соединения/);
    await page.click("#hub .x");
    await page.reload();
    assert.equal(await page.evaluate(() => p.storage.capacity), 24);
    assert.equal(await page.evaluate(() => p.garage.car), "Test car");
    assert.equal(await page.evaluate(() => p.garage.cars[0].star), true);
    assert.deepEqual(errors, []);
    console.log("Services, developer events and persistence OK");
  } finally {
    await browser.close();
  }
}
main().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
