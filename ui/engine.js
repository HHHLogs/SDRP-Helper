// All actions target local simulation models. The clock is injected by the host.
const roles = { civil: "Гражданский", police: "Полицейский" };
const catalog = {
  free: {
    role: "civil",
    name: "Break Free",
    desc: "Освобождение из наручников",
    bind: "F6",
    run: keys,
    scene: "keys",
    fields: ["seconds"],
  },
  border: {
    role: "civil",
    name: "Border Helper",
    desc: "Переговоры на границе",
    bind: "F7",
    run: border,
    scene: "border",
    fields: ["budget", "target"],
  },
  cargo: {
    role: "civil",
    name: "Загрузка",
    desc: "Заполнение отсеков автомобиля",
    bind: "F8",
    run: cargo,
    scene: "cargo",
    fields: ["stock", "full"],
  },
  hold: {
    role: "police",
    name: "Удержание",
    desc: "Удержание в наручниках",
    bind: "F9",
    run: keys,
    scene: "keys",
    fields: ["seconds"],
  },
};
const labels = {
  Disabled: "Выключено",
  Standby: "Ожидание",
  Running: "Запущено",
  Waiting: "Ожидание события",
  Completed: "Завершено",
  Stopped: "Остановлено",
  Error: "Ошибка",
};
const limits = {
  delay: [50, 5000, 450],
  budget: [0, 10000, 500],
  target: [0, 10000, 300],
  stock: [0, 100, 8],
  full: [0, 6, 0],
  seconds: [1, 60, 12],
  duration: [1, 10, 3],
  size: [75, 150, 100],
  opacity: [30, 100, 92],
};
const validKey = (k) =>
  typeof k === "string" &&
  /^(Ctrl\+)?(Alt\+)?(Shift\+)?(F([1-9]|1[01])|[A-Z0-9]|Pause|Insert|Home|End)$/.test(
    k,
  );
const ids = Object.keys(catalog);
function settings(raw = {}) {
  const p = { panic: "Ctrl+Shift+X", hud: {} };
  function read(obj, names) {
    return Object.fromEntries(
      names.map((n) => {
        const [min, max, def] = limits[n],
          v = obj?.[n];
        return [n, Number.isInteger(v) ? Math.max(min, Math.min(max, v)) : def];
      }),
    );
  }
  p.hud = read(raw?.hud, ["duration", "size", "opacity"]);
  for (const id of ids) {
    const r = raw?.[id];
    p[id] = {
      bind: catalog[id].bind,
      enabled: r?.enabled === true,
      notify: r?.notify !== false,
      ...read(r, ["delay", ...catalog[id].fields]),
    };
  }
  const binds = [raw?.panic, ...ids.map((id) => raw?.[id]?.bind)];
  if (binds.every(validKey) && new Set(binds).size === binds.length) {
    p.panic = binds[0];
    ids.forEach((id, i) => (p[id].bind = binds[i + 1]));
  }
  return p;
}
const active = (m) => ["Running", "Waiting"].includes(m.state);
class Engine {
  constructor(p, clock, render = () => {}, notify = () => {}) {
    this.p = p;
    this.clock = clock;
    this.render = render;
    this.notify = notify;
    this.role = null;
    this.mods = Object.fromEntries(
      ids.map((id) => [id, new Session(this, id)]),
    );
  }
  select(role) {
    for (const m of Object.values(this.mods)) {
      m.reset();
      m.action = "";
      m.open = false;
    }
    this.role = role;
    this.render();
  }
  hotkey(key) {
    if (key === this.p.panic) {
      for (const m of Object.values(this.mods))
        if (active(m)) m.finish("Stopped", "", false);
      this.notify("panic", "Все функции остановлены", "Stopped");
      return;
    }
    const m = Object.values(this.mods).find((m) => m.cfg.bind === key);
    if (!m || !m.cfg.enabled || this.role !== catalog[m.id].role) return;
    if (active(m)) m.finish("Stopped");
    else if (this.observe) m.watch();
    else m.start();
  }
}
class Session {
  constructor(app, id) {
    this.app = app;
    this.id = id;
    this.cfg = app.p[id];
    this.jobs = new Set();
    this.reset();
  }
  reset() {
    this.cancel();
    this.state = this.cfg.enabled ? "Standby" : "Disabled";
    this.note = "";
    this.data = null;
    this.open = false;
  }
  cancel() {
    this.token = Symbol();
    for (const job of this.jobs) this.app.clock.clear(job);
    this.jobs.clear();
  }
  later(ms, action) {
    const job = this.app.clock.set(ms, () => {
      if (!this.jobs.delete(job) || !active(this)) return;
      try {
        action();
      } catch {
        this.finish("Error", "Ошибка сценария");
      }
    });
    this.jobs.add(job);
  }
  update(state, note = "", toast = false) {
    this.state = state;
    this.note = note;
    this.app.render(this);
    if (toast && this.cfg.notify)
      this.app.notify(this.id, note || labels[state], state);
  }
  finish(state, note = "", toast = true) {
    this.cancel();
    this.update(state, note, toast);
  }
  close() {
    this.open = false;
    if (active(this)) this.finish("Stopped", "Окно закрыто");
    else this.app.render(this);
  }
  watch() {
    this.cancel();
    this.open = false;
    this.data = null;
    if (this.id === "hold")
      return this.finish("Error", "Нет образца удержания");
    let windowID = 0,
      seen = "";
    const token = this.token;
    const action = this.action,
      bind = this.cfg.bind;
    const start = this.app.clock.now();
    this.update("Waiting", "Поиск меню", true);
    const scan = async () => {
      let result;
      try {
        result = await this.app.observe(this.id, windowID);
      } catch {
        result = { Error: "Ошибка распознавания" };
      }
      if (token !== this.token || !active(this)) return;
      if (result.Error)
        return this.finish(
          result.Error.includes("фокус") || result.Error.includes("Фокус")
            ? "Stopped"
            : "Error",
          result.Error,
        );
      windowID = result.Window;
      if (seen && !result.State) return this.finish("Stopped", "Меню исчезло");
      if (result.State !== seen) {
        seen = result.State;
        this.update("Running", seen, true);
      }
      if (action) {
        if (!seen) return this.finish("Stopped", "Меню не открыто");
        this.later(this.cfg.delay, async () => {
          if (this.cfg.bind !== bind || this.app.clock.now() - start > 7000)
            return this.finish("Stopped", "Повторите бинд");
          let response;
          try {
            response = await this.app.act(this.id, windowID, action, bind);
          } catch {
            response = { Error: "Ошибка ввода" };
          }
          if (token !== this.token || !active(this)) return;
          this.finish(
            response.Error ? "Stopped" : "Completed",
            response.Error || response.State,
          );
        });
        return;
      }
      this.later(300, scan);
    };
    scan();
  }
  start() {
    this.cancel();
    this.open = true;
    this.data = {};
    this.options = { ...this.cfg };
    this.update("Running", "", true);
    try {
      catalog[this.id].run(this);
    } catch {
      this.finish("Error", "Ошибка запуска");
    }
  }
}
function keys(m) {
  const d = m.data,
    o = m.options,
    now = () => m.app.clock.now();
  d.end = now() + o.seconds * 1000;
  d.letters = Array.from({ length: 8 }, () =>
    String.fromCharCode(65 + Math.floor(Math.random() * 26)),
  );
  d.index = 0;
  d.processed = [];
  const timeout = () => m.finish("Stopped", "Время вышло");
  m.later(o.seconds * 1000, timeout);
  function step() {
    if (now() >= d.end) return timeout();
    const highlighted = d.letters[d.index];
    d.processed.push(highlighted);
    d.index = d.processed.length;
    if (d.index === d.letters.length) return m.finish("Completed");
    m.update("Running");
    m.later(o.delay, step);
  }
  m.update("Running");
  m.later(o.delay, step);
}
function border(m) {
  const d = m.data,
    o = m.options;
  d.amount = 0;
  d.reply = "Предложите сумму";
  d.adjust = (delta) => {
    if (m.state !== "Running") return;
    d.amount = Math.max(0, Math.min(o.budget, d.amount + delta));
    m.update("Running");
  };
  d.offer = () => {
    if (m.state !== "Running") return;
    m.cancel();
    d.reply = "Проверяю предложение…";
    m.update("Waiting");
    m.later(o.delay, () => {
      if (d.amount >= o.target) {
        d.reply = "Approved";
        return m.finish("Completed", "Approved");
      }
      d.reply = "Нужно больше";
      if (d.amount >= o.budget) return m.finish("Stopped", "Достигнут лимит");
      m.update("Running");
      m.later(o.delay, raise);
    });
  };
  function raise() {
    d.adjust(100);
    m.later(o.delay, d.offer);
  }
  m.update("Running");
  m.later(o.delay, raise);
}
// The vehicle emits progress independently of the queue. No elapsed-time success fallback.
function cargo(m) {
  const d = m.data,
    o = m.options;
  d.stock = o.stock;
  d.slots = Array.from({ length: 6 }, (_, i) => (i < o.full ? 100 : 0));
  d.queue = d.slots.flatMap((p, i) => (p < 100 ? [i] : []));
  d.paused = false;
  d.progress = (slot, value) => {
    if (m.state !== "Waiting" || slot !== d.queue[0]) return;
    if (!Number.isFinite(value) || value < 0 || value > 100)
      return m.finish("Error", "Ошибка загрузки");
    d.slots[slot] = value;
    if (value !== 100) return m.update("Waiting");
    m.cancel();
    d.stock--;
    d.queue.shift();
    next();
  };
  function pulse() {
    const i = d.queue[0];
    d.progress(i, d.slots[i] + 10);
    if (m.state === "Waiting" && !d.paused) m.later(110, pulse);
  }
  d.pause = () => {
    if (m.state !== "Waiting") return;
    d.paused = !d.paused;
    m.cancel();
    if (!d.paused) m.later(110, pulse);
    m.update("Waiting");
  };
  function next() {
    if (!d.queue.length) return m.finish("Completed", "Все отсеки заполнены");
    if (!d.stock) return m.finish("Stopped", "Инвентарь пуст");
    m.update("Running");
    m.later(o.delay, () => {
      m.update("Waiting");
      m.later(110, pulse);
    });
  }
  next();
}
if (typeof module !== "undefined")
  module.exports = { Engine, settings, catalog, active, validKey };
