const paths = {
  route:
    "M5 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6M19 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6M8 6h9a3 3 0 0 1 0 6H7a3 3 0 0 0 0 6h9",
  fuel: "M3 21h13M5 21V3h10v18M5 10h10M15 13h2a2 2 0 0 1 2 2v3a1.5 1.5 0 0 0 3 0V8l-4-4",
  garage: "M2 21V8l10-6 10 6v13M6 21V10h12v11M6 14h12M6 18h12",
  storage: "M2 4h20v5H2zM4 9v12h16V9M9 13h6",
  monitor: "M2 3h20v14H2zM12 17v4M8 21h8M5 10h4l2-4 3 8 2-4h3",
  reward:
    "M3 8h18v4H3zM5 12v9h14v-9M12 8v13M12 8Q1 6 7 3Q11 1 12 8Q23 6 17 3Q13 1 12 8",
  prefs:
    "M10 2h4l1 3 2 .9 3-.6 2 3.5-2 2.3v2l2 2.3-2 3.5-3-.6-2 1-1 3h-4l-1-3-2-1-3 .6-2-3.5 2-2.3v-2L2 8.8l2-3.5 3 .6L9 5Z M15.5 12a3.5 3.5 0 1 1-7 0 3.5 3.5 0 1 1 7 0",
  civil: "M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21v-2q0-4 8-4t8 4v2",
  police: "M12 2 3 6v6q1 7 9 10 8-3 9-10V6ZM8 12l3 3 5-6",
  free: "M9 15l6-6M12 6l2-2a5 5 0 0 1 7 7l-3 3M6 10l-3 3a5 5 0 0 0 7 7l2-2M4 3l2 3M18 18l2 3",
  border:
    "M2 5h20v14H2ZM14 10h5m-5 4h3M5 15q3-4 6 0M10 10a2 2 0 1 1-4 0 2 2 0 1 1 4 0",
  cargo: "M12 2 2 7v10l10 5 10-5V7ZM2 7l10 5 10-5M12 12v10M7 4.5l10 5V14",
  panic: "M8 2h8l6 6v8l-6 6H8l-6-6V8ZM9 9h6v6H9Z",
  arrow: "M4 12h16m-6-6 6 6-6 6",
  down: "M6 9l6 6 6-6",
  close: "M6 6l12 12M6 18 18 6",
  back: "M20 12H4m6-6-6 6 6 6",
  keys: "M2 5h20v14H2ZM6 9h.1M10 9h.1M14 9h.1M18 9h.1M7 14h10",
};
paths.hold = paths.police;
const svg = (id) =>
  `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="${paths[id]}"/></svg>`;
const $ = (id) => document.getElementById(id);
const host = typeof window.sdLoad === "function";
let p,
  app,
  capture = null,
  seq = 0,
  warningTimer,
  hudTimer;
const tasks = new Map();
window.tick = (id) => {
  const fn = tasks.get(id);
  tasks.delete(id);
  fn?.();
};
const clock = host
  ? {
      now: Date.now,
      set(ms, fn) {
        tasks.set(++seq, fn);
        sdTimer(seq, ms);
        return seq;
      },
      clear(id) {
        tasks.delete(id);
        sdTimer(id, 0);
      },
    }
  : {
      now: Date.now,
      set: (ms, fn) => setTimeout(fn, ms),
      clear: (id) => clearTimeout(id),
    };
const colors = {
  Running: "#41e199",
  Completed: "#41e199",
  Waiting: "#ffca52",
  Standby: "#ffca52",
  Error: "#ff4557",
  Stopped: "#ff4557",
  Disabled: "#878996",
};
function warn(msg) {
  clearTimeout(warningTimer);
  $("warning").textContent = msg;
  $("warning").hidden = false;
  warningTimer = setTimeout(() => ($("warning").hidden = true), 4200);
}
function hud(id, note, state) {
  const c = document.createElement("canvas"),
    ctx = c.getContext("2d"),
    s = p.hud.size / 100,
    color = colors[state];
  c.width = Math.round(284 * s);
  c.height = Math.round(76 * s);
  ctx.scale(s, s);
  ctx.fillStyle = "#141419";
  ctx.beginPath();
  ctx.roundRect(0, 0, 284, 76, 16);
  ctx.fill();
  ctx.save();
  ctx.translate(16, 26);
  ctx.strokeStyle = color;
  ctx.lineWidth = 1.8;
  ctx.lineJoin = "round";
  ctx.stroke(new Path2D(paths[id]));
  ctx.restore();
  ctx.fillStyle = "white";
  ctx.font = 'bold 16px "Segoe UI", sans-serif';
  ctx.fillText(
    catalog[id]?.name ||
      { monitor: "Roblox Monitor", reward: "Награды", route: "Auto Route" }[
        id
      ] ||
      "San Diego Helper",
    54,
    33,
  );
  ctx.fillStyle = color;
  ctx.font = '14px "Segoe UI", sans-serif';
  ctx.fillText(note, 54, 54, 212);
  ctx.beginPath();
  ctx.arc(263, 26, 4, 0, 7);
  ctx.fill();
  const progress = app?.mods[id]?.data;
  if (progress?.total > 0) {
    ctx.fillRect(54, 63, (202 * progress.value) / progress.total, 3);
  }
  if (host) return enqueueHud(id, c);
  $("hud").style.top = p.hud.position + "%";
  $("hud")
    .querySelector("[data-kind=" + id + "]")
    ?.remove();
  c.dataset.kind = id;
  $("hud").prepend(c);
  while ($("hud").children.length > 3) $("hud").lastChild.remove();
  c.style.opacity = p.hud.opacity / 100;

  hudTimer = setTimeout(() => {
    c.style.opacity = 0;
    c.style.translate = "-100%";
    setTimeout(() => c.remove(), 240);
  }, p.hud.duration * 1000);
}
let stack = [];
function enqueueHud(id, canvas) {
  stack = [
    { id, canvas, until: Date.now() + p.hud.duration * 1000 },
    ...stack.filter((x) => x.id !== id),
  ].slice(0, 3);
  const sheet = document.createElement("canvas");
  sheet.width = canvas.width;
  sheet.height = (canvas.height + 6) * stack.length;
  const ctx = sheet.getContext("2d");
  stack = stack.filter((x) => x.until > Date.now());
  stack.forEach((v, i) =>
    ctx.drawImage(
      v.canvas,
      0,
      (canvas.height + 6) * i,
      canvas.width,
      canvas.height,
    ),
  );
  return sdHud(
    sheet.toDataURL().split(",")[1],
    p.hud.duration * 1000,
    p.hud.opacity,
    p.hud.position,
  );
}
function save() {
  const data = JSON.stringify(p);
  if (host) sdSave(data).catch(() => warn("Не удалось записать настройки"));
  else
    try {
      localStorage.setItem("sd", data);
    } catch {
      warn("Хранилище недоступно");
    }
}
function bindings() {
  return [
    p.panic,
    ...(window.sdRoute && p.route.enabled && app.role === "civil"
      ? [p.route.bind]
      : []),
    ...(learning ? [learning.key] : []),
    ...(window.sdLive && p.player && p.reward.enabled ? [p.reward.bind] : []),
    ...Object.keys(utilities)
      .filter((id) => p.player && p[id].enabled)
      .map((id) => p[id].bind),
    ...ids
      .filter((id) => catalog[id].role === app.role && p[id].enabled)
      .map((id) => p[id].bind),
  ];
}
function register() {
  if (host) return sdKeys(bindings());
  return Promise.resolve("");
}
function sync() {
  register().then((bad) => {
    if (bad) warn("Сочетание занято в Windows: " + bad + " · Назначьте другое");
  });
}
const bindButton = (id) =>
  `<button class="bind" data-bind="${id}">${id === "panic" ? p.panic : p[id].bind}</button>`;
function startCapture(btn) {
  if (capture) {
    capture.btn.textContent = capture.old;
  }
  capture = { btn, old: btn.textContent, id: btn.dataset.bind };
  btn.textContent = "Нажмите клавиши…";
  btn.focus();
}
function cancelCapture() {
  if (capture) capture.btn.textContent = capture.old;
  capture = null;
}
window.hot = (key) => {
  if (key === p.panic && garageWatching) {
    p.garage.enabled = false;
    $("garage").querySelector(".head input").checked = false;
    watchGarage();
    save();
    sync();
  }
  if (learning?.id === "routeView") {
    if (key === learning.key && !capture) {
      const target = learning;
      cancelLandmark();
      if (target.name !== landmarkName() || target.mode !== p.route.Mode)
        return warn("Маршрут изменился");
      return routeAction("landmark", key);
    }
    if (key === p.panic || key === p.route.bind) cancelLandmark();
  }
  if (!capture && app.role === "civil" && window.sdRoute && p.route.enabled) {
    if (key === p.cargo.bind && lastRoute?.Running)
      return routeAction("cancel");
    if (key === p.route.bind && active(app.mods.cargo))
      return warn("Сначала остановите загрузку");
  }
  if (key === p.panic && window.sdRoute && p.route.enabled) {
    cancelCapture();
    routeAction("cancel");
  }
  if (
    !capture &&
    window.sdRoute &&
    app.role === "civil" &&
    p.route.enabled &&
    key === p.route.bind
  )
    return routeAction("toggle");
  if (capture) {
    if (key === p.panic && Object.values(app.mods).some(active)) {
      cancelCapture();
      app.hotkey(key);
    } else assign(key);
    return;
  }
  if (learning && key === learning.key) return learnNow();
  if (key === p.panic) {
    learning = null;
    stopReward();
    sync();
  }
  if (window.sdLive && p.reward.enabled && key === p.reward.bind)
    return rewardHot(key);
  const page = Object.keys(utilities).find(
    (id) => p[id].enabled && p[id].bind === key,
  );
  if (page && p.player) {
    if ($("modal").open) $("modal").close();
    if ($("hub").open && currentTab === page) $("hub").close();
    else {
      window.sdShow?.();
      panel(page);
    }
    return;
  }
  if (key === p.panic) {
    pinned = false;
    drawHomes();
  }
  if (p.player || key === p.panic) app.hotkey(key);
};
async function assign(k) {
  const { id, btn, old } = capture;
  cancelCapture();
  if (k === "Escape" || old === k) return;
  if (!validKey(k))
    return warn(
      "Доступны A–Z, 0–9, F1–F11, Home, End, Insert и Pause с Ctrl, Alt, Shift",
    );
  if (
    [
      p.panic,
      p.reward.bind,
      p.route.bind,
      ...allKeys.map((i) => p[i].bind),
    ].includes(k)
  )
    return warn("Сочетание уже назначено");
  const o = id === "panic" ? p : p[id],
    field = id === "panic" ? "panic" : "bind";
  o[field] = k;
  if (host && (await sdKeys([k, ...bindings().filter((b) => b !== k)])) === k) {
    o[field] = old;
    sync();
    return warn("Не удалось зарегистрировать сочетание");
  }
  btn.textContent = k;
  sync();
  save();
  footer();
}
window.addEventListener("keydown", (e) => {
  const k =
    (e.ctrlKey ? "Ctrl+" : "") +
    (e.altKey ? "Alt+" : "") +
    (e.shiftKey ? "Shift+" : "") +
    e.code.replace(/^(Key|Digit)/, "");
  if (e.code === "F5" || (e.ctrlKey && e.code === "KeyR")) e.preventDefault();
  if (capture) {
    if (!host && k === p.panic && Object.values(app.mods).some(active)) {
      e.preventDefault();
      return window.hot(k);
    }
    e.preventDefault();
    if (!e.repeat && !/^(Shift|Alt|Control|Meta)/.test(e.code)) assign(k);
  } else if (!host && bindings().includes(k)) {
    e.preventDefault();
    if (!e.repeat) window.hot(k);
  }
});
document.addEventListener("pointerdown", (e) => {
  if (capture && !capture.btn.contains(e.target)) cancelCapture();
});
window.addEventListener("blur", cancelCapture);
document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-bind]");
  if (b) startCapture(b);
});
for (const ev of ["dragover", "drop"])
  document.addEventListener(ev, (e) => e.preventDefault());
const titles = {
  position: "Высота от верха, %",
  panels: "Отсеки",
  level: "В баке из 150",
  liters: "Долить, ед.",
  price: "Цена за литр, $",
  spend: "Лимит, $",
  quantity: "Количество",
  capacity: "Вместимость",
  used: "В шкафу",
  supply: "В рюкзаке из 12",
  delay: "Задержка, мс",
  budget: "Лимит, $",
  target: "Порог NPC, $",
  stock: "Предметы",
  full: "Уже заполнено",
  seconds: "Таймер, с",
  duration: "Время, с",
  size: "Размер, %",
  opacity: "Непрозрачность, %",
};
function fields(id) {
  if (app.observe && catalog[id]?.scene === "service") return liveOptions(id);
  return Object.keys(p[id])
    .filter(
      (key) =>
        limits[key] &&
        key !== "capacity" &&
        (!app.observe ||
          !["target", "stock", "full", "seconds", "panels"].includes(key)),
    )
    .map(
      (key) =>
        `<label>${titles[key]}<input type="number" step="${key === "level" ? 0.001 : 1}" min="${limits[key][0]}" max="${limits[key][1]}" data-option="${id}" name="${key}" value="${p[id][key]}"></label>`,
    )
    .join("");
}
document.addEventListener("change", (e) => {
  const t = e.target,
    id = t.dataset.option;
  if (!id) return;
  if (t.name === "execute" && active(app.mods[id]))
    app.mods[id].finish("Stopped");
  if (t.type === "checkbox") p[id][t.name] = t.checked;
  else {
    const n = t.valueAsNumber;
    t.value = p[id][t.name] = (
      t.name === "level" ? Number.isFinite(n) : Number.isInteger(n)
    )
      ? Math.max(+t.min, Math.min(+t.max, n))
      : p[id][t.name];
  }
  if (t.name === "execute") updateMode();
  save();
});
function preferences() {
  const modal = $("modal");
  modal.innerHTML = `<button class="x" aria-label="Закрыть">${svg("close")}</button><h2>Настройки</h2>
 <div class="line">Экстренная остановка ${bindButton("panic")}</div>
 <details><summary>Быстрый доступ к разделам</summary>${Object.keys(utilities)
   .map(
     (id) =>
       `<div class="record">${tabs[id]} ${bindButton(id)}<input class="switch" type="checkbox" data-short="${id}" ${p[id].enabled ? "checked" : ""}></div>`,
   )
   .join(
     "",
   )}</details><h3>Уведомления HUD</h3><div class="inputs">${fields("hud")}</div>
 <button class="accent" id="preview">Проверить HUD</button>
 ${typeof window.sdProbe === "function" ? '<button id="probe">Проверить клик</button><p id="probeResult" role="status">Откроется тестовая кнопка. Не двигайте мышь во время проверки.</p>' : ""}<p>Настройки сохраняются автоматически. Для назначения клавиш используйте латинские буквы, цифры или F1–F11.</p>`;
  for (const b of modal.querySelectorAll("[data-short]"))
    b.onchange = () => {
      p[b.dataset.short].enabled = b.checked;
      sync();
      save();
    };
  modal.querySelector(".x").onclick = () => modal.close();
  modal.append($("warning"), $("hud"));
  modal.onclose = () => {
    cancelCapture();
    document.body.append($("warning"), $("hud"));
  };
  $("preview").onclick = () => hud("free", "Запущено", "Running");
  if ($("probe"))
    $("probe").onclick = async () => {
      const btn = $("probe"),
        result = $("probeResult");
      if (Object.values(app.mods).some(active)) {
        result.textContent = "Сначала остановите активные функции.";
        return;
      }
      btn.disabled = true;
      result.textContent = "Проверяю нажатие и отпускание…";
      try {
        result.textContent = await window.sdProbe();
      } catch {
        result.textContent = "Ошибка проверки Windows";
      } finally {
        btn.disabled = false;
      }
    };
  modal.showModal();
}
function footer() {
  $("info").innerHTML =
    svg("keys") + (host ? "Сворачивание в трей" : "Браузерный стенд");
  $("stop").innerHTML = svg("panic") + "Стоп всем <kbd>" + p.panic + "</kbd>";
}
function actionPicker(id) {
  if (
    catalog[id].scene === "service" ||
    !app.observe ||
    !window.sdAct ||
    id === "hold"
  )
    return "";
  const choices =
    id === "free"
      ? [["letter", "Нажать букву"]]
      : id === "border"
        ? [
            ["plus", "Плюс"],
            ["minus", "Минус"],
            ["offer", "Разово · сумма на экране без лимита"],
          ]
        : Array.from({ length: 6 }, (_, i) => [
            String(i + 1),
            "Отсек " + (i + 1),
          ]);
  if (id === "border" && window.sdBorder)
    choices.unshift(["auto", "Автоподбор до лимита"]);
  if (id === "cargo" && window.sdTrunk)
    choices.unshift(["trunk", "Все отсеки · El Diablo Box"]);
  return `<label class="picker">Действие по бинду<select><option value="">Только наблюдать</option>${choices.map(([k, v]) => `<option value="${k}">${v}</option>`).join("")}</select></label>`;
}
function card(id) {
  const c = catalog[id];
  return `<article id="${id}"><div class="head">
 <button class="summary" aria-expanded="false"><span class="tile">${svg(id)}</span><span><b>${c.name}</b><small>${app.observe && id === "fuel" ? "Заправить до заданного уровня" : app.observe && id === "garage" ? "Вызов выбранной машины" : app.observe && id === "storage" ? "Перенос выбранного предмета" : c.desc}</small></span></button>
 <span class="status"></span>${bindButton(id)}
 <input aria-label="Включить ${c.name}" class="switch" type="checkbox" ${p[id].enabled ? "checked" : ""}>
 <button class="expand" aria-label="Параметры">${svg("down")}</button></div>
 <div class="drawer"><div><div class="inputs">${fields(id)}${serviceFields(id)}<label>Уведомления<input data-option="${id}" class="switch" type="checkbox" name="notify" ${p[id].notify ? "checked" : ""}></label></div></div></div>
 ${actionPicker(id)}<div class="scene" hidden></div></article>`;
}
function updateMode() {
  watchGarage();
  if (!app.observe) return;
  const enabled = Object.values(app.mods).some(
    (m) => m.action || (m.cfg.enabled && m.cfg.execute),
  );
  document.querySelector(".test").innerHTML =
    "<i></i>" + (enabled ? "Ввод Roblox" : "Наблюдение");
}
function select(role, live = false) {
  unmountRoute();
  if (!role) {
    app.observe = null;
    document.querySelector(".test").innerHTML = "<i></i>Тестовый режим";
  }
  stopReward();
  learning = null;
  app.select(role);
  sync();
  $("choose").hidden = !!role;
  $("desk").hidden = !role;
  if (!role) {
    watchGarage();
    $("desk").replaceChildren();
    return;
  }
  const list = ids.filter((id) => catalog[id].role === role);
  $("desk").innerHTML =
    `<div class="line"><h2>${roles[role]}</h2><button id="back">${svg("back")}Сменить роль</button></div>
 <p>Включите функцию и нажмите её горячую клавишу. Повторное нажатие остановит сценарий.</p>` +
    list.map(card).join("");
  if (role === "civil" && window.sdRoute) mountRoute();
  if (typeof window.sdObserve === "function") {
    const btn = document.createElement("button");
    btn.id = "mode";
    const refresh = () => {
      btn.textContent = app.observe ? "Перейти к симулятору" : "Наблюдение";
      document.querySelector(".test").innerHTML =
        "<i></i>" + (app.observe ? "Наблюдение" : "Тестовый режим");
      if (app.observe)
        $("desk").querySelector("p").textContent =
          "Гараж с сохранённой машиной работает без бинда. Для F2–F4 раскройте карточку и включите «Выполнять в игре». Для автоподбора раскройте Border Helper и задайте лимит. Для El Diablo Box откройте любой отсек. После смены машины или разгрузки нажмите «Сбросить отсеки». Включите функцию и нажмите бинд в игре. Повторный бинд остановит работу.";
    };
    btn.onclick = () => {
      app.observe = app.observe ? null : window.sdObserve;
      select(role);
    };
    refresh();
    updateMode();
    $("back").before(btn);
    if (!app.observe && role === "civil" && window.sdTrunk) {
      const enter = document.createElement("button");
      enter.id = "live";
      enter.className = "accent";
      enter.textContent = "Ввод Roblox";
      enter.onclick = () => {
        app.observe = window.sdObserve;
        select(role, true);
      };
      btn.before(enter);
    }
  }
  fleet();
  if ($("homeType"))
    $("homeType").onchange = (e) => {
      p.storage.capacity = +e.target.value;
      save();
    };
  if ($("item"))
    $("item").onchange = (e) => {
      p.storage.item = e.target.value.trim() || "Инструменты";
      save();
    };
  if ($("direction"))
    $("direction").onchange = (e) => {
      p.storage.out = !!e.target.selectedIndex;
      save();
    };
  $("back").onclick = () => select(null);
  for (const id of list) {
    const el = $(id),
      m = app.mods[id];
    if (id === "cargo" && app.observe && window.sdCompartments) {
      const row = document.createElement("div");
      row.className = "picker";
      row.innerHTML =
        '<span aria-live="polite"></span><button type="button">Сбросить отсеки</button>';
      const reset = row.querySelector("button");
      const label = row.querySelector("span");
      let request = 0;
      el.refreshProgress = async (clear = false) => {
        const seq = ++request;
        reset.disabled = active(m) || clear;
        try {
          const full = await window.sdCompartments(clear);
          if (seq !== request) return;
          const list = full.flatMap((done, i) => (done ? [i + 1] : []));
          label.textContent = list.length
            ? "Заполнены · " + list.join(", ")
            : "Нет заполненных отсеков";
        } catch {
          warn("Не удалось обновить список отсеков");
        } finally {
          if (seq === request) reset.disabled = active(m);
        }
      };
      reset.onclick = () => {
        if (!active(m)) el.refreshProgress(true);
      };
      reset.title = "После смены машины или разгрузки";
      el.querySelector(".picker").after(row);
      el.refreshProgress();
    }
    const picker = el.querySelector(".picker select");
    if (picker)
      picker.onchange = () => {
        if (active(m)) m.finish("Stopped");
        m.action = picker.value;
        updateMode();
      };
    if (live && picker) {
      picker.value = { cargo: "trunk", free: "letter", border: "auto" }[id];
      picker.onchange();
    }
    el.querySelector(".head").onclick = (e) => {
      if (e.target.closest(".bind,input")) return;
      el.querySelector(".summary").setAttribute(
        "aria-expanded",
        el.classList.toggle("open"),
      );
    };
    el.querySelector(".switch").onchange = (e) => {
      if (active(m)) m.finish("Stopped");
      m.cfg.enabled = e.target.checked;
      updateMode();
      m.reset();
      render(m);
      sync();
      save();
      if (m.cfg.enabled && m.cfg.notify)
        hud(
          id,
          id === "garage" && garageWatching
            ? "Жду открытия гаража"
            : "Ожидание · " + m.cfg.bind,
          "Standby",
        );
    };
    render(m);
  }
}
async function choose(button) {
  const role = button.id,
    r = button.getBoundingClientRect(),
    dx = innerWidth / 2 - r.left - r.width / 2;
  $("roles").inert = true;
  for (const other of $("roles").children)
    if (other !== button)
      other.animate([{ opacity: 1 }, { opacity: 0 }], {
        duration: 175,
        fill: "forwards",
      });
  const a = button.animate(
    [
      { transform: "none" },
      { transform: `translateX(${dx}px)`, offset: 0.6 },
      { transform: `translateX(${dx}px) scaleX(1.9)`, opacity: 0 },
    ],
    { duration: 470, easing: "ease-in-out" },
  );
  await a.finished;
  select(role);
  $("roles").inert = false;
  for (const el of $("roles").children)
    el.getAnimations().forEach((x) => x.cancel());
}
const scenes = {
  service({ data: d, id, options: o }) {
    const v = d.value || 0;
    if (id === "storage") {
      const amount = o.out ? -v : v;
      const cells = (title, n, max) =>
        `<section><b>${title}<span>${n} / ${max}</span></b><div>${Array.from({ length: max }, (_, i) => `<i>${i < n ? svg("storage") : ""}</i>`).join("")}</div></section>`;
      return `<div class="armory"><b>ARMORY</b><div class="bins">${cells("Locker", o.used + amount, o.capacity)}${cells("Backpack", o.supply - amount, 12)}</div><aside><b>${esc(o.item)}</b><p>Ammo　—</p><p>Type　—</p>${o.out ? "В рюкзак" : "В шкаф"} · ${v} / ${o.quantity}<progress max="${o.quantity}" value="${v}"></progress></aside></div>`;
    }
    const label = "Гараж";
    return `<div class="game"><b>${esc(d.label || label)}</b><p>${label}</p><div class="bar"><div style="width:${d.total ? (100 * v) / d.total : 0}%"></div></div></div>`;
  },
  keys({ data: d, id, state }) {
    const run = active({ state });
    return `<div class="game"><strong>${id === "free" ? "Break free" : "Удержание"}</strong><time>${(Math.max(0, Math.ceil((d.end - Date.now()) / 100)) / 10).toFixed(1)} с</time><div class="letters">${
      d.letters
        .slice(d.index, d.index + 4)
        .map((k, i) => `<kbd class="${!i && run ? "current" : ""}">${k}</kbd>`)
        .join("") || "Готово"
    }</div>
 <div class="line"><em>Вы · ${d.index}</em> <span>${id === "free" ? "Офицер" : "Гражданский"} · ${d.letters.length - d.index}</span></div><div class="bar"><div style="width:${(d.index / d.letters.length) * 100}%"></div></div></div>`;
  },
  border({ data: d }) {
    return `<div class="npc"><div class="license"><i>California</i> DRIVER LICENSE<hr>CLASS C　 /　 SAN DIEGO<br>ROLEPLAY　•　TEST</div><b>${d.reply}</b><div class="offer"><button data-do="minus">−</button><strong>$${d.amount}</strong><button data-do="plus">+</button><button class="accent" data-do="offer">Предложить</button></div></div>`;
  },
  cargo({ data: d }) {
    return `<div class="inventory"><b>El Diablo Box · ${d.stock}</b><p>${d.queue.length ? "Слот " + (d.queue[0] + 1) + " из " + d.slots.length : "Очередь пуста"}</p>
 <button data-do="pause">${d.paused ? "Продолжить" : "Пауза"}</button> <button data-do="fail">Сбой</button></div>
 <div class="game vehicle"><b>Скрытые отсеки</b><div class="vehiclePlan">${d.sizes
   .map((size, i) => {
     const a = d.sizes.slice(0, i).reduce((sum, n) => sum + n, 0);
     return `<span class="dot ${d.slots.slice(a, a + size).every((x) => x === 100) ? "done" : d.queue[0] >= a && d.queue[0] < a + size ? "next" : ""}">${i + 1}</span>`;
   })
   .join(
     "",
   )}</div><div class="map">${d.slots.map((v, i) => `<span class="dot ${v === 100 ? "done" : i === d.queue[0] ? "next" : ""}">${v === 100 ? "✓" : i + 1}</span>`).join("")}</div><div class="bar"><div style="width:${d.slots[d.queue[0]] ?? 100}%"></div></div></div>`;
  },
};
function render(m) {
  island();
  if (m && (m.state === "Error" || (m.state === "Stopped" && m.note)))
    window.sdLog?.(catalog[m.id].name + " · " + m.note);
  if (!m || !$(m.id)) return;
  const el = $(m.id),
    status = el.querySelector(".status"),
    box = el.querySelector(".scene");
  el.refreshProgress?.();
  status.style.color = colors[m.state];
  status.textContent = app.observe && m.note ? m.note : labels[m.state];
  box.hidden = !m.open;
  if (!m.open || !m.data) {
    box.replaceChildren();
    return;
  }
  const d = m.data,
    id = m.id;
  if (!Object.keys(d).length) return;
  if (
    id === "cargo" &&
    m.state === "Waiting" &&
    box.dataset.slot === String(d.queue[0]) &&
    box.querySelector(".bar>div")
  ) {
    box.querySelector(".bar>div").style.width = d.slots[d.queue[0]] + "%";
    box.querySelector("[data-do=pause]").textContent = d.paused
      ? "Продолжить"
      : "Пауза";
    return;
  }
  box.dataset.slot = id === "cargo" && m.state === "Waiting" ? d.queue[0] : "";
  if (id === "fuel") {
    if (box.session !== d) {
      box.session = d;
      box.innerHTML = `<button class="x" aria-label="Закрыть окно">${svg("close")}</button><div class="pump">${svg("fuel")}<div><output></output></div><button>Hold to Refill</button></div><small></small>`;
      box.querySelector(".x").onclick = () => m.close();
      const btn = box.querySelector(".pump button");
      if (m.options.manual) {
        btn.onpointerdown = (e) => {
          if (e.button === 0 && e.isPrimary) {
            btn.setPointerCapture(e.pointerId);
            d.hold?.();
          }
        };
        btn.onpointerup =
          btn.onlostpointercapture =
          btn.onpointercancel =
          btn.onblur =
            () => d.release?.();
        btn.onkeydown = (e) => {
          if (e.key === " " || e.key === "Enter") {
            e.preventDefault();
            d.hold?.();
          }
        };
        btn.onkeyup = () => d.release?.();
      }
    }
    const level = m.options.level + d.value;
    const bar = box.querySelector("output");
    bar.textContent = level.toFixed(3) + " / 150 Fuel";
    bar.parentNode.style.setProperty("--pct", level / 1.5 + "%");
    box.querySelector(".pump button").disabled =
      !active(m) || !m.options.manual;
    box.querySelector("small").textContent =
      m.note || "Стенд · $" + (d.value * m.options.price).toFixed(2);
    return;
  }
  const body = scenes[catalog[id].scene](m);
  box.innerHTML = `<button class="x" aria-label="Закрыть окно">${svg("close")}</button>${body}<small>${esc(m.note || labels[m.state])}</small>`;
  for (const b of box.querySelectorAll("[data-do]"))
    b.disabled =
      id === "border" ? m.state !== "Running" : m.state !== "Waiting";
  box.onclick = (e) => {
    if (e.target.closest(".x")) return m.close();
    const op = e.target.dataset.do;
    if (!op || !active(m)) return;
    if (op === "fail") d.progress(d.queue[0], NaN);
    else if (op === "minus" || op === "plus")
      d.adjust(op === "plus" ? 100 : -100);
    else d[op]();
  };
}
async function init() {
  let raw;
  try {
    raw = JSON.parse(host ? await sdLoad() : localStorage.getItem("sd"));
  } catch {
    warn("Не удалось прочитать настройки");
  }
  p = settings(raw);
  p.route = routeOptions(raw?.route);
  app = new Engine(p, clock, render, hud);
  app.live = window.sdLive;
  app.act = window.sdAct;
  app.trunk = window.sdTrunk;
  app.border = window.sdBorder;
  $("roles").innerHTML = Object.entries(roles)
    .map(
      ([id, title]) =>
        `<button id="${id}" class="role"><div><span class="roleicon">${svg(id)}</span><b>${title}</b>${svg("arrow")}</div></button>`,
    )
    .join("");
  for (const btn of $("roles").children) btn.onclick = () => choose(btn);
  $("prefs").innerHTML = svg("prefs");
  $("prefs").onclick = preferences;
  $("stop").onclick = () => window.hot(p.panic);
  footer();
  p.properties.forEach((x) => (x.state = 0));
  launchHub();
  scheduleRewards();
  runWidgets();
  startServices();
  sync();
  window.dispatchEvent(new Event("sd-ready"));
}
init();
