const { chromium } = require("playwright-core");
const http = require("node:http");
const { readFileSync } = require("node:fs");
const assert = require("node:assert/strict");
const { existsSync, mkdirSync } = require("node:fs");
async function run() {
  mkdirSync("dist", { recursive: true });
  const browser = await chromium.launch({
    executablePath: process.env.CHROME || "/usr/bin/chromium",
    headless: true,
  });
  let server;
  try {
    const context = await browser.newContext({
      viewport: { width: 1034, height: 750 },
    });
    const page = await context.newPage();
    const errors = [];
    page.on("pageerror", (e) => {
      console.log(e);
      errors.push(e.message);
    });
    page.on("console", (m) => {
      if (m.type() === "error") console.log(m.text());
    });
    page.setDefaultTimeout(5000);
    const file = process.argv[2] || "ui/index.html";
    assert(existsSync(file));
    server = http.createServer((req, res) => {
      const name = req.url.slice(1);
      if (name === "") {
        res.setHeader("Content-Type", "text/html; charset=utf-8");
        return res.end(readFileSync(file));
      }
      if (
        [
          "app.js",
          "route.js",
          "live.js",
          "hub.js",
          "engine.js",
          "style.css",
          "roles.webp",
          "icon.svg",
        ].includes(name)
      ) {
        res.setHeader(
          "Content-Type",
          {
            js: "text/javascript",
            css: "text/css",
            svg: "image/svg+xml",
            webp: "image/webp",
          }[name.split(".")[1]],
        );
        return res.end(readFileSync("ui/" + name));
      }
      res.writeHead(204);
      res.end();
    });
    await new Promise((r) => server.listen(0, "127.0.0.1", r));
    await page.goto("http://127.0.0.1:" + server.address().port);
    const click = (s) => page.click(s),
      press = (s) => page.keyboard.press(s);
    const status = (id, value) =>
      page.waitForFunction(
        ([id, v]) => app.role === catalog[id].role && app.mods[id].state === v,
        [id, value],
      );
    await page.waitForSelector("#profileForm");
    await page.screenshot({ path: "dist/profile.png" });
    await page.fill("[name=nick]", "TestPlayer");
    await page.fill("[name=kills]", "30");
    await page.fill("[name=deaths]", "12");
    assert.equal(await page.textContent("#ratio"), "2.50");
    await click("#profileForm button");
    await page.waitForSelector("#civil");
    await click("#hubOpen");
    await click("[data-tab=widgets]");
    for (const k of ["fps", "ping", "session"])
      await click("[data-widget=" + k + "]");
    await click("#addOwned");
    await click("[data-owned='0']");
    await click("[data-owned='2']");
    assert.equal(
      await page.evaluate(
        () => settings(JSON.parse(JSON.stringify(p))).widgets.mask,
      ),
      5,
    );
    assert.equal(
      await page.evaluate(() =>
        widgetText(p.widgets, { FPS: "53.3", RTT: "129.9" }, { Seconds: 61 }),
      ),
      "FPS  53.3    ·    RTT  129.9 мс    ·    Сессия  00:01:01",
    );
    await page.check("#moveWidgets");
    assert.deepEqual(
      await page.evaluate(() => {
        saveWidgetPosition(1, 8700, 3500);
        return settings(JSON.parse(JSON.stringify(p))).widgets.positions;
      }),
      [-1, -1, 8700, 3500],
    );
    await click("#resetWidgets");
    await page.uncheck("#moveWidgets");
    assert.equal(await page.evaluate(() => p.widgets.positions), undefined);
    await page.locator("#hub").screenshot({ path: "dist/widgets.png" });
    await click("[data-tab=homes]");
    await page.fill("#newHome input", "Test house");
    await click("#newHome button");
    await page.selectOption("[data-house]", { index: 1 });
    await click("[data-tab=season]");
    await page.fill("[name=start]", "2025-01-01T12:00");
    await page.check("#newSeason [name=premium]");
    await click("#newSeason button");
    assert.deepEqual(
      await page.evaluate(() => {
        const realNow = Date.now,
          realHUD = hud,
          ev = p.event,
          counts = [];
        try {
          let count = 0;
          hud = () => count++;
          p.event = structuredClone(ev);
          for (const [day, h, m] of [
            [1, 2, 59],
            [1, 3, 0],
            [1, 3, 59],
            [1, 4, 0],
            [1, 5, 0],
            [2, 3, 0],
          ]) {
            Date.now = () => new Date(2025, 0, day, h, m).getTime();
            if (h === 5) p.event.days[0] = p.event.premium[0] = Date.now();
            scheduleRewards();
            counts.push(count);
          }
          return counts;
        } finally {
          Date.now = realNow;
          hud = realHUD;
          p.event = ev;
          save();
          scheduleRewards();
        }
      }),
      [0, 1, 1, 2, 2, 3],
    );
    await click("[data-row='0'][data-day='0']");
    assert.equal(await page.isEnabled("[data-row='1'][data-day='0']"), true);
    await click("[data-row='1'][data-day='0']");
    assert.ok(await page.evaluate(() => p.event.premium[0] && p.event.days[0]));
    await click("#hub .x");
    await click("#pull");
    await page.waitForSelector("#island.expanded");
    await click("#pull");
    await page.screenshot({ path: "dist/roles.png" });
    await click("#civil");
    await click("#free .summary");
    await click("#free .bind");
    await press("F7");
    assert.match(await page.textContent("#warning"), /уже назначено/);
    await click("#free .bind");
    await press("Control+KeyB");
    assert.equal(await page.textContent("#free .bind"), "Ctrl+B");
    await click("#free .head input");
    await page.waitForSelector("#hud canvas");
    assert.equal(
      await page
        .locator("#hud")
        .evaluate((e) => getComputedStyle(e).pointerEvents),
      "none",
    );
    await press("Control+KeyB");
    await status("free", "Running");
    await press("Control+KeyB");
    await status("free", "Stopped");
    await click("#prefs");
    await page.fill("[name=duration]", "1");
    await click("#preview");
    await click("#modal .x");
    await page.waitForSelector("#hud canvas", { state: "detached" });
    await page.reload();
    await click("#civil");
    await status("free", "Standby");
    assert.equal(await page.textContent("#free .bind"), "Ctrl+B");
    await click("#border .summary");
    await page.fill("#border [name=delay]", "650");
    await click("#border .summary");
    await click("#border .head input");
    await press("F7");
    await click("[data-do=plus]");
    await click("[data-do=minus]");
    await click("[data-do=offer]");
    await page.waitForFunction(
      () => app.mods.border.note === "Approved",
      null,
      { timeout: 14000 },
    );
    await click("#border .x");
    await click("#cargo .head input");
    await press("F8");
    await status("cargo", "Waiting");
    await click("[data-do=pause]");
    await page.waitForTimeout(1100);
    await page.screenshot({ path: "dist/cargo.png", fullPage: true });
    await click("#cargo .x");
    await status("cargo", "Stopped");
    await press("Control+KeyB");
    await click("#back");
    await click("#police");
    await click("#hold .head input");
    await press("F9");
    await status("hold", "Running");
    await press("Control+Shift+KeyX");
    await status("hold", "Stopped");
    await page.waitForTimeout(1450);
    const session = await page.context().newCDPSession(page);
    await session.send("Performance.enable");
    const metrics = async () =>
      Object.fromEntries(
        (await session.send("Performance.getMetrics")).metrics.map((m) => [
          m.name,
          m.value,
        ]),
      );
    const start = await metrics();
    await page.waitForTimeout(3000);
    const end = await metrics();
    console.log(
      "Idle 3s, renderer task ms:",
      ((end.TaskDuration - start.TaskDuration) * 1000).toFixed(2),
      "JS heap MiB:",
      (end.JSHeapUsedSize / 1048576).toFixed(2),
    );
    assert(end.TaskDuration - start.TaskDuration < 0.3);
    // Exercise the desktop JS adapter without asserting that Win32 ran.
    await page.addInitScript(() => {
      const timeouts = new Map();
      window.ops = [];
      window.garageOps = [];
      window.sdGarage = async (action) => {
        garageOps.push(action);
        return { State: "Гараж открыт" };
      };
      window.sdLive = async (...args) => {
        window.ops.push(args);
        return args[2]
          ? { State: "Ожидание" }
          : { Done: true, State: "Проверено" };
      };
      window.sdLearn = async (key, id) => {
        window.sample = [key, id];
        return "";
      };
      window.sdHomes = async () => [1];
      window.sdSession = async () => ({
        Started: 1000,
        Seconds: 50,
        Duration: "50s",
      });
      window.sdRoute = async (action, key, raw) => {
        window.rc = JSON.parse(raw || "{}");
        let saved = false;
        if (action === "landmark") {
          window.mark = [key, rc.Name, rc.Mode];
          saved = true;
        }
        if (action === "toggle") {
          window.routeActive = !window.routeActive;
          if (!window.routeActive && rc.Mode === "record") {
            window.walkName = rc.Name;
            saved = true;
          }
        }
        if (action === "disable" || action === "cancel")
          window.routeActive = false;
        return {
          Draft: window.mark?.[2] === "record" ? window.mark[1] : "",
          Running: !!window.routeActive,
          Success: saved,
          Stage: window.routeActive ? "Повтор · " + rc.Name : "Готово",
          Seconds: 12,
          Count: 18,
          Percent: 42,
          Routes: window.walkName
            ? [
                {
                  Name: window.walkName,
                  Duration: 28500,
                  Camera: !!window.mark,
                },
              ]
            : [],
        };
      };
      window.sdProbe = async () => "Кнопка Windows получила клик";
      window.sdAct = async (...args) => {
        window.sent = args;
        return { State: "Нажата E" };
      };
      window.sdBorder = async (key, delay, budget, start) => {
        if (!key) return {};
        window.limit = budget;
        return start
          ? { State: "Проверяю сумму" }
          : { Done: true, State: "Меню закрыто" };
      };
      window.sdCompartments = async (reset) => {
        if (reset) window.cleared = true;
        return [!window.cleared, false, !window.cleared, false, false, false];
      };
      window.sdTrunk = async (key, delay, start) => {
        if (!key) return {};
        return start
          ? { State: "Жду загрузку" }
          : { Error: "Коробки закончились" };
      };
      window.sdObserve = async (id, w) =>
        w
          ? { Error: "Фокус Roblox потерян" }
          : { Window: 7, State: "Активная клавиша" };
      window.sdLoad = async () =>
        JSON.stringify({
          player: { nick: "TestPlayer" },
          free: { delay: 65, enabled: true },
        });
      window.sdSave = async (s) => {
        window.saved = JSON.parse(s);
      };
      window.sdKeys = async (list) => {
        window.bound = list;
        return "";
      };
      window.sdHud = (png, ms, opacity) => {
        window.toast = { png, ms, opacity };
      };
      window.sdTimer = (id, ms) => {
        if (ms)
          timeouts.set(
            id,
            setTimeout(() => {
              timeouts.delete(id);
              window.tick(id);
            }, ms),
          );
        else {
          clearTimeout(timeouts.get(id));
          timeouts.delete(id);
        }
      };
    });
    await page.reload();
    await click("#civil");
    await status("free", "Standby");
    assert.deepEqual(await page.evaluate(() => window.bound), [
      "Ctrl+Shift+X",
      "F6",
    ]);
    await page.evaluate(() => window.hot("F6"));
    const other = await page.context().newPage();
    await other.bringToFront();
    await status("free", "Completed");
    assert(
      await page.evaluate(
        () => window.toast.png.startsWith("iVBOR") && tasks.size === 0,
      ),
    );
    await other.close();
    await click("#prefs");
    await click("#probe");
    await page.waitForFunction(
      () =>
        document.querySelector("#probeResult").textContent ===
        "Кнопка Windows получила клик",
    );
    await click("#modal .x");
    await click("#mode");
    await status("free", "Standby");
    await page.evaluate(() => window.hot("F6"));
    await status("free", "Running");
    assert.equal(
      await page.textContent("#free .status"),
      "Просмотр · без ввода",
    );
    await status("free", "Stopped");
    assert.equal(
      await page.textContent("#free .status"),
      "Фокус Roblox потерян",
    );
    await page.selectOption("#free select", "letter");
    await page.evaluate(() => window.hot("F6"));
    await status("free", "Completed");
    assert.deepEqual(await page.evaluate(() => window.sent), [
      "free",
      7,
      "letter",
      "F6",
    ]);
    await click("#mode");
    await click("#live");
    assert.equal(await page.inputValue("#cargo select"), "trunk");
    await page.getByText("Заполнены · 1, 3").waitFor();
    await click("#cargo .picker button");
    await page.getByText("Нет заполненных отсеков").waitFor();
    assert.equal(await page.inputValue("#border select"), "auto");
    await click("#border .head input");
    await page.evaluate(() => window.hot("F7"));
    await status("border", "Completed");
    assert.equal(await page.evaluate(() => window.limit), 500);
    await click("#cargo .head input");
    await page.evaluate(() => window.hot("F8"));
    await status("cargo", "Stopped");
    assert.equal(
      await page.textContent("#cargo .status"),
      "Коробки закончились",
    );
    await click("#mode");
    await status("free", "Standby");
    assert.deepEqual(errors, []);
    await click("#mode");
    await click("#fuel .summary");
    await page.check("#fuel [name=execute]");
    await page.fill("#fuel [name=goal]", "77");
    await click("#fuel .head input");
    await page.evaluate(() => hot("F2"));
    await status("fuel", "Completed");
    assert.deepEqual(await page.evaluate(() => ops[0]), [
      "fuel",
      "F2",
      true,
      77,
      false,
      false,
    ]);
    await click("#garage .summary");
    await click("[data-sample=garage]");
    await page.evaluate(() => hot("F5"));
    assert.deepEqual(await page.evaluate(() => window.sample), [
      "F5",
      "garage",
    ]);
    await page.check("#garage [name=execute]");
    await page.check("#garage .head input");
    await page.waitForFunction(() => garageOps.includes("poll"));
    await page.uncheck("#garage .head input");
    assert.equal(await page.evaluate(() => garageOps.at(-1)), "off");
    await page.evaluate(async () => {
      p.system.houses = true;
      p.properties = [{ name: "test", state: 0 }];
      p.samples["home:1:test"] = true;
      latest.Active = true;
      await refreshHomes();
      sessionUpdate(await sdSession());
    });
    assert.equal(await page.evaluate(() => p.properties[0].state), 1);
    await page.evaluate(async () => {
      latest.Active = false;
      await refreshHomes();
    });
    assert.equal(await page.evaluate(() => p.properties[0].state), 0);
    assert.equal(await page.evaluate(() => p.sessions.at(-1).seconds), 50);
    await click("#hubOpen");
    await click("[data-tab=season]");
    await page.check(".rewardAuto input");
    await page.evaluate(() => hot(p.reward.bind));
    await page.waitForFunction(() =>
      ops.some((x) => x[0] === "reward" && !x[2]),
    );
    assert.deepEqual(errors, []);
    console.log("Live module bridge, samples, homes, sessions and rewards OK");
    await click("#hub .x");
    await click("#route .summary");
    await page.check("#routeOn");
    assert.equal(await page.inputValue("#routeMode"), "record");
    await page.fill("#route [name=title]", "Машина — продавец");
    await click("#routeMark");
    assert.match(await page.textContent("#markHelp"), /F5/);
    await click("#routeMark");
    assert.equal(await page.evaluate(() => learning), null);
    await click("#routeMark");
    await page.evaluate(() => hot("F5"));
    assert.deepEqual(await page.evaluate(() => window.mark), [
      "F5",
      "Машина — продавец",
      "record",
    ]);
    assert.ok(await page.isChecked("#route [name=Camera]"));
    await page.keyboard.press("Tab");
    await page.evaluate(() => hot("F11"));
    await page.waitForFunction(
      () => document.querySelector("#routeSettings").disabled,
    );
    await page.evaluate(() => hot("F11"));
    await page.waitForFunction(
      () => document.querySelector("#routeMode").value === "play",
    );
    assert.equal(await page.inputValue("#routeSelect"), "Машина — продавец");
    await click("#routeMark");
    await page.evaluate(() => hot("F5"));
    assert.deepEqual(await page.evaluate(() => window.mark), [
      "F5",
      "Машина — продавец",
      "play",
    ]);
    assert.match(await page.textContent("#markHelp"), /сохранён/);
    console.log("Auto Route landmark selection, cancel and recalibration OK");
    await page.fill("#route [name=Repeat]", "3");
    await page.keyboard.press("Tab");
    await page.evaluate(() => hot("F11"));
    await page.waitForFunction(
      () => document.querySelector("#routeSettings").disabled,
    );
    await page.waitForTimeout(320);
    await page.locator("#route").screenshot({
      path: "dist/route.png",
      style: "#island,#hud{visibility:hidden}",
    });
    assert.equal(await page.evaluate(() => rc.Repeat), 3);
    assert.equal(await page.evaluate(() => rc.AutoLoad), true);
    assert.equal(
      await page.evaluate(() => rc.Delay),
      await page.evaluate(() => p.cargo.delay),
    );
    assert.match(await page.textContent("#routeMeta"), /действий 18/);
    await page.evaluate(() => hot(p.panic));
    await page.waitForFunction(
      () => !document.querySelector("#routeSettings").disabled,
    );
    await page.selectOption("#routeMode", "shuttle");
    await page.waitForSelector("#shuttleSetup");
    await click("[data-sample=boxFar]");
    await page.evaluate(() => hot("F5"));
    assert.deepEqual(await page.evaluate(() => window.sample), [
      "F5",
      "boxFar",
    ]);
    for (const goal of ["box", "car"]) {
      await page.selectOption("#inspectGoal", goal);
      await page.evaluate(() => hot("F11"));
      assert.equal(await page.evaluate(() => rc.Inspect), goal);
      await page.evaluate(() => hot("F11"));
    }
    await page.selectOption("#inspectGoal", "");
    await page.fill("[name=CarWalk]", "2150");
    await page.fill("[name=BoxWalk]", "1750");
    await page.check("[name=Confirm]");
    assert.ok(await page.isVisible("[data-sample=received]"));
    await page.locator("#route").screenshot({
      path: "dist/shuttle.png",
      style: "#island,#hud,#warning{visibility:hidden}",
    });
    await page.evaluate(() => hot("F11"));
    assert.equal(await page.evaluate(() => rc.Mode), "shuttle");
    assert.equal(await page.evaluate(() => rc.Repeat), 20);
    assert.equal(await page.evaluate(() => rc.BoxHold), 500);
    assert.equal(await page.evaluate(() => rc.Follow), true);
    assert.deepEqual(
      await page.evaluate(() => [rc.BoxWalk, rc.CarWalk, rc.TurnMS]),
      [1750, 2150, 900],
    );
    assert.equal(await page.locator("[data-sample=carPrompt]").count(), 1);
    await page.evaluate(() => hot("F11"));
    assert.equal(await page.evaluate(() => lastRoute.Running), false);
    console.log("Shuttle mode, samples, settings, start and stop OK");
    await page.uncheck("#routeOn");
    assert.deepEqual(errors, []);
    console.log(
      "Auto Route record, save, playback, settings, command and panic OK",
    );
    console.log("UI OK", file);
  } finally {
    server?.close();
    await browser.close();
  }
}
run().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
