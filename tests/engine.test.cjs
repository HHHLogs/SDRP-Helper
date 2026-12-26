const { test } = require("node:test");
const assert = require("node:assert/strict");
const { Engine, settings, catalog, validKey } = require("../ui/engine.js");
function setup(id = "free", cfg = {}) {
  const p = settings(),
    jobs = new Map(),
    events = [];
  let t = 0,
    n = 0;
  const clock = {
    now: () => t,
    clear: (i) => jobs.delete(i),
    set: (ms, fn) => {
      jobs.set(++n, { at: t + ms, fn });
      return n;
    },
  };
  function advance(ms) {
    const end = t + ms;
    while (jobs.size) {
      const [i, next] = Array.from(jobs).sort((a, b) => a[1].at - b[1].at)[0];
      if (next.at > end) break;
      jobs.delete(i);
      t = next.at;
      next.fn();
    }
    t = end;
  }
  if (id === "cargo") p.cargo.panels = 1;
  Object.assign(p[id], { enabled: true }, cfg);
  const engine = new Engine(
    p,
    clock,
    () => {},
    (...args) => events.push(args),
  );
  engine.select(catalog[id].role);
  const m = engine.mods[id];
  return {
    engine,
    m,
    press: () => engine.hotkey(p[id].bind),
    advance,
    events,
    jobs,
  };
}
test("disabled and wrong role never start", () => {
  const { engine, m, press, jobs } = setup("free", { enabled: false });
  press();
  assert.equal(m.state, "Disabled");
  m.cfg.enabled = true;
  engine.select("police");
  press();
  assert.equal(jobs.size, 0);
});
test("standby, repeat and switching roles cancel pending actions", () => {
  const { engine, m, press, jobs, advance } = setup();
  assert.equal(m.state, "Standby");
  press();
  assert.equal(m.state, "Running");
  press();
  assert.equal(m.state, "Stopped");
  assert.equal(jobs.size, 0);
  press();
  engine.select("police");
  advance(30000);
  assert.equal(m.open, false);
  assert.equal(jobs.size, 0);
  assert.equal(engine.role, "police");
});
test("settings round trip, conflict recovery, limits", () => {
  const p = settings();
  p.free.bind = "Ctrl+Alt+Z";
  p.hud.size = 120;
  p.free.enabled = true;
  assert.deepEqual(settings(JSON.parse(JSON.stringify(p))), p);
  p.panic = p.free.bind;
  p.free.delay = -1;
  const restored = settings(p);
  assert.notEqual(restored.panic, restored.free.bind);
  assert.equal(restored.free.delay, 50);
  assert(!validKey("F12"));
});
for (const id of ["free", "hold"]) {
  test(id + " random keys, delay and completion", () => {
    const { m, press, advance, jobs } = setup(id, { delay: 310 });
    const samples = new Set();
    for (let i = 0; i < 10; i++) {
      press();
      samples.add(m.data.letters.join(""));
      advance(309);
      assert.equal(m.data.index, 0);
      advance(1);
      assert.equal(m.data.index, 1);
      advance(7 * 310);
      assert.deepEqual(m.data.processed, m.data.letters);
      assert.equal(m.state, "Completed");
      assert.equal(jobs.size, 0);
    }
    assert(samples.size > 1);
  });
  test(id + " timeout", () => {
    const { m, press, advance, jobs } = setup(id, { seconds: 1, delay: 600 });
    press();
    advance(1000);
    assert.equal(m.note, "Время вышло");
    assert.equal(jobs.size, 0);
  });
}
test("NPC request then immediate stop on Approved", () => {
  const { m, press, advance, jobs, events } = setup("border", {
    delay: 100,
    target: 200,
  });
  press();
  advance(300);
  assert.equal(m.data.reply, "Нужно больше");
  advance(300);
  assert.equal(m.note, "Approved");
  assert.equal(m.data.amount, 200);
  assert.equal(jobs.size, 0);
  assert.equal(events.at(-1)[2], "Completed");
});
test("partial increment at maximum budget", () => {
  const { m, press, advance } = setup("border", { budget: 175 });
  press();
  advance(5000);
  assert.equal(m.data.amount, 175);
  assert.equal(m.note, "Достигнут лимит");
});
test("cargo waits on progress, ignores other slots, consumes one per completion", () => {
  const { m, press, advance } = setup("cargo", { delay: 50 });
  press();
  advance(160);
  const d = m.data;
  d.pause();
  advance(60000);
  assert.equal(d.slots[0], 10);
  assert.equal(d.stock, 8);
  d.progress(1, 100);
  assert.equal(d.queue[0], 0);
  d.pause();
  advance(990);
  assert.equal(d.queue[0], 1);
  assert.equal(d.stock, 7);
  advance(15000);
  assert.equal(m.state, "Completed");
  assert.equal(d.stock, 1);
  assert(d.slots.every((x) => x === 100));
});
test("empty inventory and prefilled slots", () => {
  const { m, press, advance } = setup("cargo", { stock: 1, full: 2 });
  press();
  advance(5000);
  assert.equal(m.note, "Коробки закончились");
  assert.deepEqual(m.data.slots, [100, 100, 100, 0, 0, 0, 0]);
  m.cfg.full = 7;
  press();
  assert.equal(m.state, "Completed");
  m.cfg.full = 0;
  m.cfg.stock = 0;
  press();
  assert.equal(m.state, "Stopped");
});
test("invalid progress fails closed", () => {
  const { m, press, advance, jobs } = setup("cargo");
  press();
  advance(450);
  m.data.progress(0, NaN);
  assert.equal(m.state, "Error");
  assert.equal(jobs.size, 0);
});
test("closing any simulated window cancels all work", () => {
  for (const id in catalog) {
    const { m, press, jobs } = setup(id);
    press();
    m.close();
    assert.equal(m.state, "Stopped");
    assert.equal(jobs.size, 0);
  }
});
test("panic with three concurrent jobs and muted notifications", () => {
  const { engine, m, press, jobs, events } = setup("free", { notify: false });
  press();
  assert.equal(events.length, 0);
  for (const id of ["cargo", "border"]) {
    const s = engine.mods[id];
    s.cfg.enabled = true;
    engine.hotkey(s.cfg.bind);
  }
  engine.hotkey(engine.p.panic);
  assert.equal(jobs.size, 0);
  assert.equal(m.state, "Stopped");
  assert.equal(events.at(-1)[0], "panic");
});
test("idle load: no scheduled callbacks during 24 simulated hours", () => {
  const { jobs, advance, events } = setup();
  advance(86400000);
  assert.equal(jobs.size, 0);
  assert.equal(events.length, 0);
});
test("observation starts only on bind and stops when menu disappears", async () => {
  const { engine, m, press, advance, jobs } = setup();
  const frames = ["", "Активная клавиша", ""];
  const windows = [];
  engine.observe = async (id, h) => {
    windows.push(h);
    return { Window: 23, State: frames.shift() };
  };
  advance(5000);
  assert.equal(windows.length, 0);
  press();
  await Promise.resolve();
  assert.equal(m.state, "Waiting");
  advance(300);
  await Promise.resolve();
  assert.equal(m.state, "Running");
  advance(300);
  await Promise.resolve();
  assert.equal(m.state, "Stopped");
  assert.deepEqual(windows, [0, 23, 23]);
  assert.equal(jobs.size, 0);
});
test("observation cancels on focus loss", async () => {
  const { engine, m, press, jobs } = setup("cargo");
  engine.observe = async () => ({ Error: "Фокус Roblox потерян" });
  press();
  await Promise.resolve();
  assert.equal(m.state, "Stopped");
  assert.equal(jobs.size, 0);
});
test("late frame cannot resume stopped observation", async () => {
  for (const reason of ["bind", "role", "panic"]) {
    const { engine, m, press, jobs } = setup("border");
    let done;
    engine.observe = () => new Promise((r) => (done = r));
    press();
    if (reason === "bind") press();
    if (reason === "role") engine.select("police");
    if (reason === "panic") engine.hotkey(engine.p.panic);
    done({ Window: 11, State: "Предложение суммы" });
    await Promise.resolve();
    assert.equal(jobs.size, 0);
    assert.equal(m.state, reason === "role" ? "Standby" : "Stopped");
  }
});
test("one click per hotkey after delay; a second key cancels pending input", async () => {
  const { engine, m, press, advance, jobs } = setup("border", { delay: 400 });
  const actions = [];
  engine.observe = async () => ({ Window: 100, State: "Предложение суммы" });
  engine.act = async (...args) => {
    actions.push(args);
    return { State: "Клик отправлен" };
  };
  m.action = "plus";
  press();
  await Promise.resolve();
  advance(399);
  assert.equal(actions.length, 0);
  press();
  advance(500);
  assert.equal(actions.length, 0);
  press();
  await Promise.resolve();
  advance(400);
  await Promise.resolve();
  assert.deepEqual(actions, [["border", 100, "plus", "F7"]]);
  assert.equal(m.state, "Completed");
  assert.equal(jobs.size, 0);
  engine.select("police");
  assert.equal(m.action, "");
});
test("missing menu or focus loss does not launch a delayed action", async () => {
  for (const frame of [
    { Window: 4, State: "" },
    { Error: "Фокус Roblox потерян" },
  ]) {
    const { engine, m, press, advance } = setup("cargo");
    let calls = 0;
    engine.observe = async () => frame;
    engine.act = () => {
      calls++;
    };
    m.action = "1";
    press();
    await Promise.resolve();
    advance(5000);
    assert.equal(m.state, "Stopped");
    assert.equal(calls, 0);
  }
});
test("trunk queue stops polling on repeat and ignores late result", async () => {
  const { engine, m, press, jobs } = setup("cargo");
  let done;
  const args = [];
  engine.observe = async () => {
    throw Error("not a single click");
  };
  engine.trunk = (...a) => {
    args.push(a);
    if (a[0]) return new Promise((r) => (done = r));
  };
  m.action = "trunk";
  press();
  press();
  done({ State: "Слот заполнен" });
  await Promise.resolve();
  assert.deepEqual(args, [
    ["F8", 180, true],
    ["", 0, false],
  ]);
  assert.equal(m.state, "Stopped");
  assert.equal(jobs.size, 0);
});
test("border verifies a changed amount and never repeats an unconfirmed click", async () => {
  for (const changed of [true, false]) {
    const { engine, m, press, jobs, advance } = setup("border");
    let calls = 0;
    engine.observe = async () => ({
      Window: 42,
      State: "Меню",
      Digits: (changed ? "1" : "0").repeat(100),
    });
    engine.act = async () => {
      calls++;
      return { State: "Клик", Digits: "0".repeat(100) };
    };
    m.action = "plus";
    press();
    await Promise.resolve();
    advance(450);
    await Promise.resolve();
    for (let i = 0; i < 7; i++) {
      advance(250);
      await Promise.resolve();
    }
    assert.equal(calls, 1);
    assert.equal(m.state, changed ? "Completed" : "Stopped");
    assert.equal(jobs.size, 0);
  }
});

test("faster defaults migrate once and preserve custom delays", () => {
  const p = settings({ cargo: { delay: 450 }, border: { delay: 350 } });
  assert.equal(p.cargo.delay, 180);
  assert.equal(p.border.delay, 350);
  p.cargo.delay = 450;
  assert.equal(settings(p).cargo.delay, 450);
});
test("fuel respects tank capacity and cost", () => {
  const { m, press, advance } = setup("fuel", {
    spend: 20,
    price: 4,
    liters: 30,
  });
  press();
  advance(4000);
  assert.equal(m.state, "Completed");
  assert.equal(m.data.value, 5);
  m.cfg.level = 150;
  press();
  assert.equal(m.state, "Stopped");
});
test("garage selection and favourite persist", () => {
  const { m, press, advance, engine } = setup("garage", {
    cars: [{ name: "A", star: true }],
    car: "A",
  });
  press();
  advance(1000);
  assert.equal(m.state, "Completed");
  assert.deepEqual(settings(engine.p).garage.cars, m.cfg.cars);
});
test("storage checks capacity and inventory before transfer", () => {
  const { m, press, advance } = setup("storage", { capacity: 6, used: 6 });
  press();
  assert.equal(m.state, "Stopped");
  m.cfg.used = 1;
  m.cfg.supply = 0;
  press();
  assert.equal(m.state, "Stopped");
  m.cfg.used = 6;
  m.cfg.supply = 12;
  m.cfg.out = true;
  press();
  assert.equal(m.state, "Stopped");
  m.cfg.supply = 0;
  press();
  advance(4000);
  assert.equal(m.data.value, 5);
});
test("six panel simulation fills fourteen cells", () => {
  const { m, press, advance } = setup("cargo", { panels: 6, stock: 14 });
  press();
  advance(60000);
  assert.equal(m.state, "Completed");
  assert.equal(m.data.slots.length, 14);
});
test("property records stay separate from panel shortcuts", () => {
  const p = settings({
    properties: [{ name: "house", state: 1 }],
    homes: { enabled: true, bind: "Ctrl+Alt+U" },
  });
  assert.equal(p.properties[0].name, "house");
  assert.equal(p.homes.bind, "Ctrl+Alt+U");
  assert.deepEqual(settings(p), p);
});
test("hold, release and resume at fractional tank level", () => {
  const { m, press, advance } = setup("fuel", {
    level: 147.231,
    manual: true,
    delay: 100,
  });
  press();
  advance(1000);
  assert.equal(m.data.value, 0);
  m.data.hold();
  advance(100);
  m.data.release();
  advance(900);
  assert.equal(m.data.value, 1);
  m.data.hold();
  advance(500);
  assert.equal(m.data.value, 2.769);
  assert.equal(m.state, "Completed");
  assert.equal(settings({ fuel: m.cfg }).fuel.level, 147.231);
});
test("vehicle menu observation never sends input", async () => {
  for (const id of ["fuel", "garage", "storage"]) {
    const { m, engine, press, advance } = setup(id);
    let clicks = 0,
      state = "Меню";
    engine.observe = async () => ({ Window: 123, State: state });
    engine.act = () => clicks++;
    m.action = "plus";
    press();
    await Promise.resolve();
    assert.equal(m.note, state);
    state = "";
    advance(500);
    await Promise.resolve();
    assert.equal(m.state, "Stopped");
    assert.equal(clicks, 0);
  }
});
test("penthouse 22/24 fits two items and rejects three", () => {
  const { m, press, advance } = setup("storage", {
    used: 22,
    capacity: 24,
    supply: 3,
    quantity: 3,
  });
  press();
  assert.equal(m.state, "Stopped");
  assert.equal(m.data.value, undefined);
  m.cfg.quantity = 2;
  press();
  advance(5000);
  assert.equal(m.state, "Completed");
  assert.equal(m.data.value, 2);
  assert.equal(settings({ storage: m.cfg }).storage.capacity, 24);
});
test("native service waits for confirmation, cancels and ignores stale responses", async () => {
  for (const id of ["storage", "fuel", "garage"]) {
    const { engine, m, press, advance } = setup(id, {
      execute: true,
      delay: 150,
    });
    engine.observe = () => assert.fail("must run");
    const calls = [];
    engine.live = async (...args) => {
      calls.push(args);
      return args[2] ? { State: "Жду" } : { Done: true, State: "Готово" };
    };
    press();
    await Promise.resolve();
    assert.equal(m.state, "Waiting");
    advance(149);
    assert.equal(calls.length, 1);
    advance(1);
    await Promise.resolve();
    assert.equal(m.state, "Completed");
    let resolve;
    engine.live = (...args) =>
      args[1] ? new Promise((r) => (resolve = r)) : calls.push(args);
    press();
    press();
    resolve({ Done: true });
    await Promise.resolve();
    assert.equal(m.state, "Stopped");
    assert.equal(calls.at(-1)[1], "");
    press();
    engine.select("police");
    resolve({ Done: true });
    await Promise.resolve();
    assert.equal(m.state, "Standby");
  }
});
