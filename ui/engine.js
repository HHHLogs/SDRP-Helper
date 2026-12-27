// Simulation and opt-in Windows sessions share an injected clock.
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
    fields: ["stock", "full", "panels"],
  },
  fuel: {
    role: "civil",
    name: "Заправка",
    desc: "Объём и лимит расходов · стенд",
    bind: "F2",
    run: refuel,
    scene: "service",
    fields: ["level", "liters", "price", "spend"],
  },
  garage: {
    role: "civil",
    name: "Гараж",
    desc: "Выбор автомобиля · стенд",
    bind: "F3",
    run: garage,
    scene: "service",
    fields: [],
  },
  storage: {
    role: "civil",
    name: "Хранилище",
    desc: "Перенос предметов · стенд",
    bind: "F4",
    run: storage,
    scene: "service",
    fields: ["quantity", "capacity", "used", "supply"],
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
  delay: [50, 5000, 180],
  budget: [0, 10000, 500],
  target: [0, 10000, 300],
  stock: [0, 100, 8],
  full: [0, 14, 0],
  panels: [1, 6, 6],
  level: [0, 150, 37.231],
  liters: [1, 150, 40],
  price: [1, 1000, 4],
  spend: [0, 100000, 200],
  quantity: [1, 12, 5],
  capacity: [6, 24, 6],
  used: [0, 24, 0],
  supply: [0, 12, 5],
  position: [5, 95, 50],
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
const utilities = {
  profile: "Ctrl+Alt+P",
  homes: "Ctrl+Alt+H",
  season: "Ctrl+Alt+R",
  monitor: "Ctrl+Alt+M",
  bot: "Ctrl+Alt+T",
};
const allKeys = [...ids, ...Object.keys(utilities)];
function settings(raw = {}) {
  const p = { timingVersion: 2, panic: "Ctrl+Shift+X", hud: {} };
  function read(obj, names) {
    return Object.fromEntries(
      names.map((n) => {
        const [min, max, def] = limits[n],
          v = obj?.[n];
        return [
          n,
          (n === "level" ? Number.isFinite(v) : Number.isInteger(v))
            ? Math.max(min, Math.min(max, v))
            : def,
        ];
      }),
    );
  }
  p.hud = read(raw?.hud, ["duration", "size", "opacity", "position"]);
  for (const id of ids) {
    const r = raw?.[id];
    p[id] = {
      bind: catalog[id].bind,
      enabled: r?.enabled === true,
      notify: r?.notify !== false,
      ...read(r, ["delay", ...catalog[id].fields]),
      ...(raw?.timingVersion == null && r?.delay === 450 ? { delay: 180 } : {}),
    };
  }
  p.player = raw?.player || null;
  p.history = Array.isArray(raw?.history) ? raw.history.slice(-60) : [];
  p.widgets = {
    fps: false,
    ping: false,
    session: false,
    owned: false,
    ...raw?.widgets,
    mask: (raw?.widgets?.mask || 0) & 7,
  };
  p.properties = Array.isArray(raw?.properties)
    ? raw.properties.slice(0, 30)
    : [];
  p.event = raw?.event || null;
  p.sessions = Array.isArray(raw?.sessions) ? raw.sessions.slice(-60) : [];
  p.samples = { ...raw?.samples };
  for (const id of ["fuel", "garage", "storage"])
    p[id].execute = raw?.[id]?.execute === true;
  p.fuel.singleHold = true;
  p.fuel.goal =
    !raw?.fuel?.singleHold && raw?.fuel?.goal === 90
      ? 100
      : Math.max(1, Math.min(100, Math.round(Number(raw?.fuel?.goal) || 100)));
  p.system = { record: true, ...raw?.system };
  p.fuel.manual = raw?.fuel?.manual === true;
  p.garage.cars = Array.isArray(raw?.garage?.cars)
    ? raw.garage.cars.slice(0, 24)
    : [];
  p.garage.car = raw?.garage?.car || "";
  p.storage.capacity = raw?.storage?.capacity === 24 ? 24 : 6;
  p.storage.item = raw?.storage?.item || "Инструменты";
  p.storage.out = !!raw?.storage?.out;
  for (const [id, bind] of Object.entries(utilities))
    p[id] = { enabled: raw?.[id]?.enabled === true, bind };
  const binds = [
    raw?.panic || p.panic,
    ...allKeys.map((id) => raw?.[id]?.bind || p[id].bind),
  ];
  if (binds.every(validKey) && new Set(binds).size === binds.length) {
    p.panic = binds[0];
    allKeys.forEach((id, i) => (p[id].bind = binds[i + 1]));
  }
  const key = [
    raw?.reward?.bind,
    "F10",
    "Ctrl+F10",
    "Shift+F10",
    "Alt+F10",
    "Ctrl+Alt+R",
    "Ctrl+Shift+R",
    "Ctrl+Shift+F10",
    "Home",
    "End",
    "Pause",
    "Ctrl+Home",
    "Ctrl+End",
    "Shift+Home",
    "Shift+End",
    "Ctrl+Insert",
  ].find((x) => validKey(x) && !binds.includes(x));
  p.reward = { enabled: raw?.reward?.enabled === true, bind: key };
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
    if (this.executing) {
      this.executing = false;
      this.app.live(this.id, "", false, 0, false, false);
    }
    if (this.bargaining) {
      this.bargaining = false;
      this.app.border("", 0, 0, false);
    }
    if (this.loading) {
      this.loading = false;
      this.app.trunk("", 0, false);
    }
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
  async negotiate(start = true) {
    if (start) {
      this.bargaining = true;
      this.update("Waiting", "Проверяю лимит", true);
    }
    const token = this.token;
    let r;
    try {
      r = await this.app.border(
        this.cfg.bind,
        this.cfg.delay,
        this.cfg.budget,
        start,
      );
    } catch {
      r = { Error: "Ошибка переговоров" };
    }
    if (token !== this.token || !active(this)) return;
    if (r.Error || r.Done)
      return this.finish(r.Error ? "Stopped" : "Completed", r.Error || r.State);
    if (r.State !== this.note && r.State !== "Ожидание")
      this.update("Waiting", r.State, true);
    this.later(125, () => this.negotiate(false));
  }
  async loadTrunk(start = true) {
    if (start) {
      this.loading = true;
      this.update("Waiting", "Поиск багажника", true);
    }
    const token = this.token;
    let r;
    try {
      r = await this.app.trunk(this.cfg.bind, this.cfg.delay, start);
    } catch {
      r = { Error: "Ошибка загрузки" };
    }
    if (token !== this.token || !active(this)) return;
    if (r.Error || r.Done)
      return this.finish(r.Done ? "Completed" : "Stopped", r.Error || r.State);
    if (r.State !== this.note) this.update("Waiting", r.State, true);
    this.later(140, () => this.loadTrunk(false));
  }
  async checkBorder(token, windowID, action, before, tries = 0) {
    let r;
    try {
      r = await this.app.observe("border", windowID);
    } catch {
      r = { Error: "Ошибка проверки" };
    }
    if (token !== this.token || !active(this)) return;
    if (r.Error) return this.finish("Stopped", r.Error);

    if (!r.State) return this.finish("Stopped", "Меню закрылось");
    if (action !== "offer" && r.Digits) {
      let diff = 0;
      for (let i = 0; i < before.length; i++)
        if (before[i] !== r.Digits[i]) diff++;
      if (diff > 40) return this.finish("Completed", "Сумма изменилась");
    }
    if (tries >= (action === "offer" ? 31 : 5))
      return this.finish(
        "Stopped",
        action === "offer" ? "Нет подтверждения ответа" : "Сумма не изменилась",
      );
    this.later(250, () =>
      this.checkBorder(token, windowID, action, before, tries + 1),
    );
  }
  async execute(start = true) {
    const token = this.token;
    this.executing = true;
    if (start) {
      this.options = { ...this.cfg };
      this.update("Running", "Проверяю меню", true);
    }
    const o = this.options;
    let r;
    try {
      r = await this.app.live(
        this.id,
        o.bind,
        start,
        o.goal || o.quantity || 0,
        !!o.out,
        false,
      );
    } catch {
      r = { Error: "Ошибка связи с приложением" };
    }
    if (token !== this.token || !active(this)) return;
    if (r.Error || r.Done)
      return this.finish(r.Error ? "Stopped" : "Completed", r.Error || r.State);
    this.update("Waiting", r.State, r.State !== this.note);
    this.later(o.delay, () => this.execute(false));
  }
  watch() {
    this.cancel();
    this.open = false;
    this.data = null;

    if (
      catalog[this.id].scene === "service" &&
      this.cfg.execute &&
      this.app.live
    )
      return this.execute();
    if (this.id === "hold")
      return this.finish("Error", "Нет образца удержания");
    if (this.id === "border" && this.action === "auto") return this.negotiate();
    if (this.id === "cargo" && this.action === "trunk") return this.loadTrunk();
    let windowID = 0,
      seen = "";
    const token = this.token;
    const vehicle = catalog[this.id].scene === "service";
    const action = vehicle ? "" : this.action,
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
        const first = !seen;
        seen = result.State;
        this.update(
          "Running",
          action || vehicle ? seen : "Просмотр · без ввода",
          !vehicle || first,
        );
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
          if (!response.Error && this.id === "border" && response.Digits) {
            this.update("Waiting", "Проверяю результат");
            this.later(250, () =>
              this.checkBorder(token, windowID, action, response.Digits),
            );
            return;
          }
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
  d.sizes = [7, 1, 1, 3, 1, 1].slice(0, o.panels);
  d.slots = Array.from({ length: d.sizes.reduce((a, b) => a + b) }, (_, i) =>
    i < o.full ? 100 : 0,
  );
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
    if (m.state === "Waiting" && !d.paused)
      m.later([110, 170, 80, 135, 95, 190, 120][d.queue[0] % 7], pulse);
  }
  d.pause = () => {
    if (m.state !== "Waiting") return;
    d.paused = !d.paused;
    m.cancel();
    if (!d.paused)
      m.later([110, 170, 80, 135, 95, 190, 120][d.queue[0] % 7], pulse);
    m.update("Waiting");
  };
  function next() {
    if (!d.queue.length) return m.finish("Completed", "Все слоты заполнены");
    if (!d.stock) return m.finish("Stopped", "Коробки закончились");
    m.update("Running");
    m.later(o.delay, () => {
      m.update("Waiting");
      m.later([110, 170, 80, 135, 95, 190, 120][d.queue[0] % 7], pulse);
    });
  }
  next();
}
function service(m, label, total, complete) {
  const d = m.data;
  d.label = label;
  d.value = 0;
  d.total = total;
  function pulse() {
    d.value = Math.min(total, d.value + Math.ceil(total / 12));
    if (d.value === total) return m.finish("Completed", complete);
    m.update("Running");
    m.later(m.options.delay, pulse);
  }
  m.update("Running");
  m.later(m.options.delay, pulse);
}
function refuel(m) {
  const o = m.options,
    d = m.data;
  d.total = Math.min(
    o.liters,
    +(150 - o.level).toFixed(3),
    Math.floor(o.spend / o.price),
  );
  d.value = 0;
  if (!d.total)
    return m.finish(
      "Stopped",
      o.level === 150 ? "Бак полон" : "Недостаточный лимит",
    );
  let held = false;
  function pulse() {
    d.value = Math.min(d.total, d.value + Math.ceil(d.total / 16));
    if (d.value === d.total)
      return m.finish(
        "Completed",
        "Заправлено " + d.value + " · $" + (d.value * o.price).toFixed(2),
      );
    m.update("Running");
    m.later(o.delay, pulse);
  }
  d.hold = () => {
    if (held || !active(m) || m.data !== d) return;
    held = true;
    m.update("Running");
    m.later(o.delay, pulse);
  };
  d.release = () => {
    if (!held || !active(m) || m.data !== d) return;
    held = false;
    m.cancel();
    m.update("Waiting", "Удерживайте кнопку");
  };
  if (o.manual) m.update("Waiting", "Удерживайте кнопку");
  else d.hold();
}
function garage(m) {
  const o = m.options;
  m.data.label = "Гараж";
  m.later(o.delay, () => {
    if (!o.car || !o.cars.some((c) => c.name === o.car))
      return m.finish("Stopped", "Выберите автомобиль");
    service(m, "Выезд · " + o.car, 1, "Автомобиль выдан");
  });
}
function storage(m) {
  const o = m.options;
  m.data.label = o.item + " · " + (o.out ? "из хранилища" : "в хранилище");
  if (
    o.used > o.capacity ||
    o.quantity > (o.out ? 12 - o.supply : o.capacity - o.used)
  )
    return m.finish("Stopped", "Недостаточно места");
  if (o.quantity > (o.out ? o.used : o.supply))
    return m.finish("Stopped", "Недостаточно предметов");
  service(m, m.data.label, o.quantity, "Перенесено · " + o.quantity);
}
if (typeof module !== "undefined")
  module.exports = { Engine, settings, catalog, active, validKey };
