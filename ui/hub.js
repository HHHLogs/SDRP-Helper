// Local player notebook. Empty values are unknown, including undefined ratios.
const esc = (v) =>
  String(v ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const stats = {
  hours: "Часы в игре",
  kills: "Убийства",
  deaths: "Смерти",
  arrests: "Аресты",
  balance: "Баланс, $",
};
const kd = (v) =>
  v.kills != null && v.deaths > 0 ? (v.kills / v.deaths).toFixed(2) : "—";
const started = Date.now();
const elapsed = (ms) =>
  [
    Math.floor(ms / 3600000),
    Math.floor(ms / 60000) % 60,
    Math.floor(ms / 1000) % 60,
  ]
    .map((x) => String(x).padStart(2, "0"))
    .join(":");
const tabs = {
  profile: "Профиль",
  homes: "Недвижимость",
  widgets: "Виджеты",
  season: "Награды",
  monitor: "Монитор",
  bot: "Telegram",
  dev: "Стенд",
};
let currentTab = "",
  latest = {},
  isOpen = false,
  monitorJob,
  seasonJob,
  devStatus = "",
  pinned = false;
function profileForm(el) {
  const v = p.player || {};
  el.innerHTML = `<form id="profileForm"><div class="eyebrow">SAN DIEGO　 /　 ПРОФИЛЬ</div><h2>${p.player ? "Изменить данные" : "Профиль игрока"}</h2><p>Укажите никнейм. Остальные поля можно оставить пустыми.</p>
 <div class="formgrid"><label>Никнейм Roblox<input name="nick" maxlength="32" required pattern=".*\\S.*" value="${esc(v.nick)}" placeholder="Ваш никнейм"></label>
 ${Object.entries(stats)
   .map(
     ([k, title]) =>
       `<label>${title}<input type="number" name="${k}" min="0" max="999999999999" step="${k === "hours" ? 0.1 : 1}" value="${esc(v[k])}" placeholder="Нет данных"></label>`,
   )
   .join("")}
 <label>Дополнительная статистика<input name="extra" maxlength="140" value="${esc(v.extra)}" placeholder="Например, количество побед"></label><label>Убийства / смерти<output id="ratio">${kd(v)}</output></label></div>
 <div class="line"><small>Хранится на этом устройстве</small><button class="accent">${p.player ? "Сохранить" : "Создать профиль"} ${svg("arrow")}</button></div></form>`;
  const form = $("profileForm");
  const read = () => {
    const data = Object.fromEntries(new FormData(form));
    for (const k in stats) data[k] = data[k] === "" ? null : Number(data[k]);
    return data;
  };
  form.oninput = () => ($("ratio").textContent = kd(read()));
  form.onsubmit = (e) => {
    e.preventDefault();
    const first = !p.player;
    p.player = read();
    p.player.nick = p.player.nick.trim();
    if (!p.player.nick) return;
    p.history = [...p.history, { ...p.player, date: Date.now() }].slice(-60);
    save();
    launchHub();
    if (first) startServices();
    sync();
    if (!first) panel("profile");
  };
}
function launchHub() {
  $("onboard").hidden = !!p.player;
  $("choose").hidden = !p.player || !!app.role;
  $("island").hidden = $("hubOpen").hidden = !p.player;
  if (!p.player) return profileForm($("onboard"));
  $("onboard").replaceChildren();
  $("hubOpen").textContent = p.player.nick;
  $("hubOpen").onclick = () => panel("profile");
  island();
}
function island() {
  if (!p?.player || !app) return;
  const running = Object.values(app.mods).filter(active);
  $("island").innerHTML =
    `<button id="pull" aria-expanded="${isOpen}"><i class="${latest.Active ? "online" : ""}"></i>Roblox · ${esc(latest.State || "Нет данных")}<span>${running.length} активно</span>${svg("down")}</button><div><section><button id="connect">Telegram · ${esc(latest.Telegram || "Выключен")}</button>${running.map((m) => `<button data-end="${m.id}">${catalog[m.id].name} ${svg("close")}</button>`).join("")}</section></div>`;
  $("island").classList.toggle("expanded", isOpen);
  $("pull").onclick = () => {
    isOpen = !isOpen;
    $("pull").setAttribute("aria-expanded", String(isOpen));
    $("island").classList.toggle("expanded", isOpen);
  };
  $("connect").onclick = () => panel("bot");
  for (const btn of $("island").querySelectorAll("[data-end]"))
    btn.onclick = () => app.mods[btn.dataset.end].finish("Stopped");
}
function panel(tab) {
  currentTab = tab;
  const h = $("hub");
  document.body.append($("warning"), $("hud"));
  h.innerHTML = `<button class="x" aria-label="Закрыть">${svg("close")}</button><nav>${Object.entries(
    tabs,
  )
    .map(
      ([id, name]) =>
        `<button data-tab="${id}" class="${id === tab ? "chosen" : ""}">${name}</button>`,
    )
    .join("")}</nav><section id="content"></section>`;
  h.querySelector(".x").onclick = () => h.close();
  h.onclose = () => {
    currentTab = "";
    cancelCapture();
    document.body.append($("warning"), $("hud"));
  };
  h.append($("warning"), $("hud"));
  for (const b of h.querySelectorAll("[data-tab]"))
    b.onclick = () => panel(b.dataset.tab);
  if (!h.open) h.showModal();
  const c = $("content");
  ({ profile, homes, widgets, season, monitor, bot, dev })[tab](c);
}
function profile(c) {
  const v = p.player;
  c.innerHTML = `<div class="line"><h2>${esc(v.nick)}</h2><button id="edit">Изменить</button></div><div class="metrics">${Object.entries(
    { ...stats, kd: "K/D" },
  )
    .map(
      ([k, name]) =>
        `<div><small>${name}</small><b>${k === "kd" ? kd(v) : (v[k]?.toLocaleString("ru") ?? "Нет данных")}</b></div>`,
    )
    .join(
      "",
    )}</div><p>${esc(v.extra)}</p><p>Сессия Helper · <time id="session"></time></p>
 ${
   window.sdSession
     ? `<p>Сессия Roblox · <b id="gameTime">${esc(latest.Duration || "—")}</b></p>${check("record", "Сохранять игровые сессии")}<details><summary>Сессии Roblox · ${p.sessions.length}</summary>${p.sessions
         .slice()
         .reverse()
         .map(
           (s) =>
             `<p>${new Date(s.start).toLocaleString("ru")} · ${elapsed(s.seconds * 1000)}</p>`,
         )
         .join("")}</details>`
     : ""
 }
 <h3>История изменений</h3><select id="metric">${Object.entries(stats)
   .map(([k, name]) => `<option value="${k}">${name}</option>`)
   .join("")}</select><div id="plot"></div>`;
  bindSystem(c);
  $("edit").onclick = () => profileForm(c);
  const draw = () => {
    const k = $("metric").value;
    const vals = p.history.filter((x) => x[k] != null);
    const max = Math.max(...vals.map((x) => x[k]), 1);
    $("plot").innerHTML = vals.length
      ? `<div class="plot">${vals.map((x) => `<i style="height:${Math.max(2, (100 * x[k]) / max)}%" title="${esc(x[k])}"></i>`).join("")}</div>${[
          ...vals,
        ]
          .reverse()
          .map(
            (x) =>
              `<div class="record">${new Date(x.date).toLocaleString("ru")}<b>${esc(x[k])}</b></div>`,
          )
          .join("")}`
      : "Нет данных";
  };
  $("metric").onchange = draw;
  draw();
  clearTimeout(profile.timer);
  const tick = () => {
    if (!$("session")) return;
    $("session").textContent = elapsed(Date.now() - started);
    profile.timer = setTimeout(tick, 1000);
  };
  tick();
}
const states = ["Неизвестно", "Заспавнен", "Не заспавнен"];
function homes(c) {
  c.innerHTML = `<h2>Недвижимость</h2><p>${window.sdHomes ? "Запомните оба статуса в одном месте игрового меню. Наведите на подпись с названием объекта и состоянием. Если совпадения нет, статус неизвестен." : "Состояние отмечается вручную."}</p>${window.sdHomes ? check("houses", "Распознавать состояние в Roblox") : ""}<p></p>
 <form id="newHome"><input required maxlength="42" placeholder="Название объекта"><button>Добавить</button></form>
 ${p.properties.map((x, i) => `<div class="record">${esc(x.name)}<select data-house="${i}">${states.map((s, k) => `<option ${x.state === k ? "selected" : ""}>${s}</option>`).join("")}</select>${window.sdHomes ? sampleButton("home:1:" + x.name, "Запомнить «Есть»") + sampleButton("home:2:" + x.name, "Запомнить «Нет»") : ""}<button data-remove="${i}" aria-label="Удалить">${svg("close")}</button></div>`).join("")}
 ${window.sdProperty ? `<button id="pin">${pinned ? "Скрыть оверлей" : "Показать поверх игры"}</button>` : ""}`;
  bindSystem(c);
  const change = () => {
    save();
    homes(c);
    drawHomes();
  };
  $("newHome").onsubmit = (e) => {
    e.preventDefault();
    const name = e.target.querySelector("input").value.trim();
    if (name && p.properties.length < 30) {
      p.properties.push({ name, state: 0 });
      change();
    }
  };
  for (const b of c.querySelectorAll("[data-house]"))
    b.onchange = () => {
      p.properties[b.dataset.house].state = b.selectedIndex;
      change();
    };
  for (const b of c.querySelectorAll("[data-remove]"))
    b.onclick = () => {
      p.properties.splice(+b.dataset.remove, 1);
      change();
    };
  if ($("pin"))
    $("pin").onclick = () => {
      pinned = !pinned;
      homes(c);
      drawHomes();
    };
}
function drawHomes() {
  if (!window.sdProperty) return;
  if (!pinned || !p.properties.length) {
    pinned = false;
    return sdProperty("");
  }
  const c = document.createElement("canvas"),
    ctx = c.getContext("2d");
  c.width = 320;
  c.height = 44 + Math.min(12, p.properties.length) * 27;
  ctx.fillStyle = "#111116";
  ctx.beginPath();
  ctx.roundRect(0, 0, c.width, c.height, 14);
  ctx.fill();
  ctx.fillStyle = "white";
  ctx.font = "bold 15px Segoe UI";
  ctx.fillText("Недвижимость · " + p.properties.length, 14, 25);
  ctx.font = "14px Segoe UI";
  p.properties.slice(0, 12).forEach((h, i) => {
    ctx.fillStyle = "#eee";
    ctx.fillText(h.name, 14, 51 + i * 27, 155);
    ctx.fillStyle = ["#ffc755", "#42df98", "#ff5163"][h.state];
    ctx.fillText(states[h.state], 178, 51 + i * 27, 130);
  });
  sdProperty(c.toDataURL().split(",")[1]);
}
function rewardTime(i) {
  const start = new Date(p.event.start);
  start.setHours(3, 0, 0, 0);
  start.setDate(start.getDate() + i);
  return start.getTime();
}
function season(c) {
  clearTimeout(season.timer);
  const ev = p.event;
  const tracks = ev
    ? [["Standard", ev.days], ...(ev.premium ? [["Premium", ev.premium]] : [])]
    : [];
  c.innerHTML = `<h2>${esc(ev?.name || "Зимние награды")}</h2>
 <p>Новый день в 03:00 по времени Windows. После получения в игре отметьте награду в нужном ряду. Метка у ёлки служит подсказкой.</p>
 <p id="passState"></p>
 ${
   ev
     ? `<div id="calendar"></div><label class="option"><input type="checkbox" id="remind" ${ev.notify ? "checked" : ""}>Каждый час до получения · сброс в 03:00</label>
 ${ev.premium ? "" : '<button id="premium">Добавить Premium Pass</button>'}
 <details><summary>Получено</summary>${tracks.flatMap(([name, days]) => days.map((x, i) => (x ? `<p>${name} · День ${i + 1} · ${new Date(x).toLocaleString("ru")}</p>` : ""))).join("") || "Пока нет отметок"}</details>`
     : ""
 }
 <details ${ev ? "" : "open"}><summary>Настроить событие</summary><form id="newSeason" class="formgrid"><label>Название<input name="name" value="Зимние награды" maxlength="45" required></label><label>Первый день · сброс в 03:00<input type="datetime-local" name="start" required></label><label>Дней<input type="number" name="count" min="1" max="90" value="45" required></label><label class="option"><input type="checkbox" name="premium">Есть Premium Pass</label><button>${ev ? "Заменить календарь и историю" : "Создать календарь"}</button></form></details>`;
  showPass();
  rewardSettings(c);
  $("newSeason").onsubmit = (e) => {
    e.preventDefault();
    const o = Object.fromEntries(new FormData(e.target));
    p.event = {
      name: o.name,
      start: o.start.slice(0, 10) + "T03:00",
      days: Array(+o.count).fill(null),
      premium: o.premium ? Array(+o.count).fill(null) : null,
      notify: true,
    };
    save();
    season(c);
    scheduleRewards();
  };
  if (!ev) return;
  if ($("premium"))
    $("premium").onclick = () => {
      ev.premium = ev.days.map(() => null);
      save();
      season(c);
    };
  $("remind").onchange = (e) => {
    ev.notify = e.target.checked;
    save();
    scheduleRewards();
  };
  const cal = $("calendar");
  cal.innerHTML = `<p id="remaining"></p><div class="passes">${tracks.map(([name, days], row) => `<div class="passRow" style="grid-template-columns:110px repeat(${days.length},95px)"><b>${name}<br>Pass</b>${days.map((stamp, i) => `<button data-day="${i}" data-row="${row}">День ${i + 1}<small></small></button>`).join("")}</div>`).join("")}</div>`;
  const strip = cal.querySelector(".passes");
  strip.scrollLeft =
    ev.scroll ??
    Math.max(0, ev.days.findIndex((_, i) => rewardTime(i) > Date.now()) - 2) *
      103;
  cal.onclick = (e) => {
    const b = e.target.closest("[data-day]");
    if (!b || b.disabled) return;
    const { day, row } = b.dataset;
    if (rewardTime(+day) > Date.now()) return;
    tracks[row][1][day] = Date.now();
    save();
    const x = strip.scrollLeft;
    season(c);
    c.querySelector(".passes").scrollLeft = x;
    scheduleRewards();
  };
  function refresh() {
    if (!cal.isConnected) return;
    const now = Date.now(),
      next = ev.days.findIndex((_, i) => rewardTime(i) > now);
    $("remaining").textContent =
      next < 0
        ? "Все дни открыты"
        : "До следующей награды · " + elapsed(rewardTime(next) - now);
    for (const b of cal.querySelectorAll("button")) {
      const { day, row } = b.dataset,
        got = tracks[row][1][day],
        locked = rewardTime(+day) > now;
      const text = got ? "Получено" : locked ? "Закрыто" : "Отметить";
      if (b.lastChild.textContent !== text) {
        b.disabled = !!got || locked;
        b.lastChild.textContent = text;
        b.classList.toggle("claimed", !!got);
      }
    }
    if (next >= 0) season.timer = setTimeout(refresh, 1000);
  }
  refresh();
}
function showPass() {
  if ($("passState"))
    $("passState").textContent =
      latest.Menu === "Метка у ёлки"
        ? "Видна красная метка · проверьте пропуск"
        : latest.Menu === "Зимний пропуск открыт"
          ? latest.Menu
          : "";
}
function scheduleRewards() {
  if (seasonJob) clock.clear(seasonJob);
  const ev = p.event;
  if (!ev?.notify) return;
  const now = Date.now();
  if (now >= rewardTime(ev.days.length)) return;
  const day = ev.days.findIndex(
    (_, i) => rewardTime(i) <= now && now < rewardTime(i + 1),
  );
  let next = rewardTime(day + 1);
  if (day >= 0 && (!ev.days[day] || (ev.premium && !ev.premium[day]))) {
    if (
      ev.last !== day ||
      !ev.alertAt ||
      now - ev.alertAt >= 3600000 ||
      ev.alertAt > now
    ) {
      ev.last = day;
      ev.alertAt = now;
      save();
      hud("reward", "Заберите награду · день " + (day + 1), "Waiting");
    }
    next = Math.min(next, ev.alertAt + 3600000);
  }
  seasonJob = clock.set(
    Math.max(1, Math.min(60000, next - now)),
    scheduleRewards,
  );
}
function check(k, text) {
  return `<label class="option"><input type="checkbox" data-pref="${k}" class="switch" ${p.system[k] ? "checked" : ""}>${text}</label>`;
}
function bindSystem(c) {
  for (const input of c.querySelectorAll("[data-pref]"))
    input.onchange = async () => {
      const k = input.dataset.pref;
      p.system[k] = input.checked;
      if (k === "auto" || k === "tray") {
        try {
          await sdStartup(!!p.system.auto, !!p.system.tray);
        } catch {
          input.checked = p.system[k] = !input.checked;
          warn("Автозапуск не изменён");
        }
      } else await startServices();
      save();
    };
}
async function startServices() {
  if (!window.sdServices) return;
  const generation = (startServices.generation =
    (startServices.generation || 0) + 1);
  const s = p.system;
  if (monitorJob) clock.clear(monitorJob);
  const error = await sdServices(
    !!(s.monitor || s.houses),
    !!s.eco,
    !!s.telegram,
    s.chat || "",
  );
  if (generation !== startServices.generation) return;
  if (error) {
    warn(error);
    s.telegram = false;
    save();
    if (currentTab === "bot") panel("bot");
    return startServices();
  }
  async function poll() {
    const prev = latest.State;
    const result =
      !s.monitor &&
      !s.houses &&
      !s.telegram &&
      s.record &&
      p.player &&
      window.sdSession
        ? await sdSession()
        : await sdSnapshot();
    if (generation !== startServices.generation) return;
    latest = result;
    if (s.record) sessionUpdate(result);
    if ($("gameTime")) $("gameTime").textContent = result.Duration || "—";
    if (s.houses) await refreshHomes();
    if (generation !== startServices.generation) return;
    showPass();
    if (
      (s.monitor || s.telegram) &&
      prev &&
      prev !== latest.State &&
      latest.State !== "Выключен"
    )
      hud(
        "monitor",
        latest.State,
        latest.State === "Запущен" ? "Running" : "Stopped",
      );
    island();
    showSnapshot();
    if (
      s.monitor ||
      s.telegram ||
      s.houses ||
      (s.record && p.player && window.sdSession)
    )
      monitorJob = clock.set(
        s.eco || !(s.monitor || s.telegram || s.houses) ? 6000 : 2000,
        poll,
      );
  }
  poll();
}
function showSnapshot() {
  if ($("teleState"))
    $("teleState").textContent = latest.Telegram || "Выключен";
  if (!$("snapshot")) return;
  $("snapshot").innerHTML = Object.entries({
    Roblox: latest.State,
    "Окно в фокусе": latest.Active == null ? "—" : latest.Active ? "Да" : "Нет",
    Экран: latest.Screen,
    Окно: latest.Window,
    Меню: latest.Menu,
    Сессия: latest.Duration,
  })
    .map(
      ([name, value]) =>
        `<div><small>${name}</small><b>${esc(value || "—")}</b></div>`,
    )
    .join("");
}
function monitor(c) {
  c.innerHTML = `<h2>Roblox Monitor</h2><div id="snapshot" class="metrics"></div>${window.sdServices ? check("monitor", "Отслеживать Roblox") + check("eco", "Экономичный режим") + check("auto", "Запускать вместе с Windows") + check("tray", "При автозапуске сворачивать в трей") : "<p>Мониторинг процесса доступен в приложении Windows.</p>"}<p>При включённом Telegram мониторинг также работает. Сетевые ошибки видны только по заголовкам окон Roblox.</p><h3>Журнал событий</h3><pre id="logs"></pre>`;
  bindSystem(c);
  showSnapshot();
  if (window.sdLogRead)
    sdLogRead().then((s) => {
      if ($("logs")) $("logs").textContent = s.slice(-3500) || "Нет событий";
    });
}
window.botAnswer = (msg) => {
  if ($("answer")) $("answer").textContent = msg;
  $("tg")
    ?.querySelectorAll("button")
    .forEach((b) => (b.disabled = false));
};
function bot(c) {
  c.innerHTML = `<h2>Telegram Monitor</h2><p id="teleState"></p><p>Используйте отдельного бота. Откройте личный чат с ним и отправьте /start. Команды доступны только в указанном чате.</p>`;
  showSnapshot();
  if (!window.sdTelegram) {
    c.append("Настройка доступна в Windows. В браузере токены не принимаются.");
    return;
  }
  c.insertAdjacentHTML(
    "beforeend",
    `<form id="tg" autocomplete="off"><label>Токен бота<input type="password" autocomplete="new-password" placeholder="Пусто — использовать сохранённый"></label><label>Chat ID<input value="${esc(p.system.chat)}" inputmode="numeric" required></label>
 <div class="buttons"><button data-api="save" class="accent">Сохранить</button><button data-api="verify">Проверить</button><button data-api="test">Отправить тест</button><button data-api="delete" formnovalidate>Удалить токен</button></div><output id="answer"></output></form>
 ${check("telegram", "Уведомления и команды бота")}<p>Токен зашифрован Windows. Для отправки нужен работающий ПК с интернетом. При выключенном ПК необходим внешний сервис.</p>`,
  );
  bindSystem(c);
  $("tg").onsubmit = async (e) => {
    e.preventDefault();
    const [token, chat] = e.target.querySelectorAll("input");
    const action = e.submitter.dataset.api;
    const out = $("answer");
    out.textContent = "Проверка…";
    e.target.querySelectorAll("button").forEach((b) => (b.disabled = true));
    try {
      const result = await sdTelegram(
        action,
        token.value.trim(),
        chat.value.trim(),
      );
      if (!result) return;
      window.botAnswer(result);
      if (result === "Токен защищён Windows" || result === "Токен удалён") {
        token.value = "";
        p.system.chat = chat.value.trim();
        if (action === "delete") {
          p.system.telegram = false;
          c.querySelector("[data-pref]").checked = false;
        }
        save();
        await startServices();
      }
    } catch {
      window.botAnswer("Ошибка подключения");
    }
  };
}
function dev(c) {
  c.innerHTML = `<h2>Режим разработчика</h2><p>События стенда не отправляются в Telegram. Для проверки игровых функций выберите роль и запустите модуль по бинду в тестовом режиме.</p><div class="buttons">${["Запуск Roblox", "Вылет Roblox", "Потеря соединения", "Зависание", "Окно ошибки", "Награда доступна", "Закрытие окна"].map((x) => `<button>${x}</button>`).join("")}</div><pre id="devLog"></pre>`;
  $("devLog").textContent = devStatus;
  for (const b of c.querySelectorAll("button"))
    b.onclick = () => {
      const text = b.textContent;
      if (
        text === "Закрытие окна" ||
        text === "Вылет Roblox" ||
        text === "Потеря соединения"
      )
        for (const m of Object.values(app.mods))
          if (active(m) && !app.observe) m.close();
      devStatus = (
        new Date().toLocaleTimeString() +
        " · " +
        text +
        "\n" +
        devStatus
      ).slice(0, 2000);
      $("devLog").textContent = devStatus;
      hud(
        text === "Награда доступна" ? "reward" : "monitor",
        "Стенд · " + text,
        text === "Запуск Roblox" || text === "Награда доступна"
          ? "Completed"
          : "Error",
      );
    };
}
function serviceFields(id) {
  if (app.observe) return "";
  if (id === "fuel")
    return `<label>Удерживать вручную<input data-option="fuel" class="switch" type="checkbox" name="manual" ${p.fuel.manual ? "checked" : ""}></label>`;
  if (id === "storage")
    return `<label>Жильё<select id="homeType"><option value="6">Квартира или дом · 6</option><option value="24" ${p.storage.capacity === 24 ? "selected" : ""}>Пентхаус · 24</option></select></label><label>Предмет<input id="item" maxlength="40" value="${esc(p.storage.item)}"></label><label>Направление<select id="direction"><option>В хранилище</option><option ${p.storage.out ? "selected" : ""}>Из хранилища</option></select></label>`;
  if (id === "garage") return '<div id="fleet"></div>';
  return "";
}
const showroom = [
  ["Kawasako Shinobi H2", "#485760", "MOTORBIKE"],
  ["Pulse X1", "#efffff", "MOTORBIKE"],
  ["Astor Valkyra", "#8ce4ba", "SPORTS"],
  ["Koenix Jeska", "#ff397f", "SPORTS"],
  ["Biscione Tazzio", "#ff292f", "SPORTS"],
  ["Velarri GP-01", "#ffffff", "SPORTS"],
  ["Ladov Klassik", "#ce733b", "SEDAN"],
  ["Luxen LFX", "#ffaa29", "SPORTS"],
  ["Veylan V1", "#faa330", "SPORTS"],
];
function modelArt(v, i) {
  const [, paint, type] = showroom.find((row) => row[0] === v.name) || [
    "",
    "#c5d9f6",
    "CUSTOM",
  ];
  const bike = type === "MOTORBIKE",
    sedan = type === "SEDAN";
  const wheels = (bike ? [48, 149] : [42, 156])
    .map(
      (x) =>
        `<circle cx="${x}" cy="65" r="${bike ? 21 : 16}" fill="#0a0c14" stroke="#373242"/><circle cx="${x}" cy="65" r="10" fill="#242937" stroke="#858a97" stroke-width="2"/><path d="M${x - 7} 59l14 12m0-12l-14 12" stroke="#788190" stroke-width="3"/>`,
    )
    .join("");
  return `<sup>${i === 5 ? "LEGEND" : type === "CUSTOM" ? "CUSTOM" : "LIMITED"}<span>${type}</span></sup><svg viewBox="0 0 200 92" aria-hidden="true"><ellipse cx="100" cy="78" rx="90" ry="7" fill="#0006"/><g fill="${paint}">${bike ? `<path d="M48 65L72 20L97 61L150 65L112 36" fill="none" stroke="#758091" stroke-width="7"/><path d="M40 34L74 7L69 25L92 20L117 34L166 24L135 43L106 72H82L67 38Z"/><path d="M51 31L74 7L69 25Z M95 37L133 39L109 57Z" fill="#172132"/>` : `<path d="M9 68L14 47L56 39L88 19H131L158 36L185 42L191 63L172 69Z"/><path d="${sedan ? "M62 39L89 22H130L149 39Z" : "M56 42L93 22H127L146 35Z"}" fill="#162030"/><path d="M96 21L89 43" stroke="${paint}" stroke-width="4"/><path d="M60 56L141 44L107 64H62Z" fill="#0005"/><path d="M15 51L39 47L21 57Z" fill="white"/><path d="M182 45L189 50L177 52Z" fill="#fa363f"/>`}</g>${wheels}</svg>`;
}
function fleet() {
  const el = $("fleet"),
    g = p.garage;
  if (!el) return;
  el.innerHTML = `<form><input placeholder="Название автомобиля" maxlength="40" required><button>Добавить</button><button type="button" id="examples">Примеры со снимка</button></form><div class="showroom"><div class="line"><b>VEHICLE SPAWNER</b><input type="search" placeholder="Поиск машин…"><select aria-label="Сортировка"><option>Все</option><option>Избранное</option><option>А–Я</option></select></div><div class="models"></div></div>`;
  const grid = el.querySelector(".models"),
    q = el.querySelector("input[type=search]"),
    sort = el.querySelector("select");
  function draw() {
    const rows = g.cars
      .map((v, i) => ({ v, i }))
      .filter(
        ({ v }) =>
          v.name.toLowerCase().includes(q.value.trim().toLowerCase()) &&
          (sort.selectedIndex !== 1 || v.star),
      );
    if (sort.selectedIndex === 2)
      rows.sort((a, b) => a.v.name.localeCompare(b.v.name));
    grid.innerHTML =
      rows
        .map(({ v, i }) => {
          const n = showroom.findIndex((row) => row[0] === v.name);
          return `<div class="model ${n === 5 ? "gold" : ""}"><button data-index="${i}" aria-pressed="${v.name === g.car}">${modelArt(v, n)}<b>${esc(v.name)}</b></button><button data-star="${i}" aria-label="Избранное" aria-pressed="${!!v.star}">★</button><button data-del="${i}" aria-label="Удалить">×</button></div>`;
        })
        .join("") || "<p>Нет машин</p>";
  }
  function add(name, star = false) {
    if (name && g.cars.length < 24 && !g.cars.some((v) => v.name === name)) {
      g.cars.push({ name, star });
      if (!g.car) g.car = name;
    }
  }
  q.oninput = sort.onchange = draw;
  el.querySelector("form").onsubmit = (e) => {
    e.preventDefault();
    add(e.target.querySelector("input").value.trim());
    e.target.reset();
    q.value = "";
    sort.selectedIndex = 0;
    save();
    draw();
  };
  $("examples").onclick = () => {
    showroom.forEach(([name], i) => add(name, i > 0 && i < 6));
    save();
    draw();
  };
  grid.onclick = (e) => {
    const a = e.target.closest("button")?.dataset;
    if (!a) return;
    if (a.index != null) g.car = g.cars[a.index].name;
    if (a.star != null) g.cars[a.star].star = !g.cars[a.star].star;
    if (a.del != null) {
      const [v] = g.cars.splice(+a.del, 1);
      if (v.name === g.car) g.car = g.cars[0]?.name || "";
    }
    save();
    draw();
  };
  draw();
}

const ownedTypes = ["Пентхаус", "Дом", "Квартира"];
const widgetLabels = {
  fps: "FPS",
  ping: "Пинг",
  session: "Время сессии",
  owned: "Имущество",
};
function ownedNames() {
  return (
    ownedTypes.filter((_, i) => p.widgets.mask & (1 << i)).join(" · ") ||
    "Нет отметок"
  );
}
window.toggleOwned = (i) => {
  if (!Number.isInteger(i) || i < 0 || i > 2) return;
  p.widgets.mask ^= 1 << i;
  p.widgets.owned = true;
  save();
  runWidgets();
  if (currentTab === "widgets") widgets($("content"));
};
let editWidgets = false;
window.saveWidgetPosition = (index, x, y) => {
  const a = p.widgets.positions || [-1, -1, -1, -1];
  a.splice(2 * index, 2, x, y);
  p.widgets.positions = a;
  save();
  runWidgets();
};
function widgets(c) {
  c.innerHTML = `<h2>Виджеты в игре</h2><p>Две панели над активным окном Roblox. Включите нужные показатели отдельно.</p>
 <div class="widget-options">${Object.entries(widgetLabels)
   .map(
     ([k, v]) =>
       `<label class="option"><input class="switch" data-widget="${k}" type="checkbox" ${p.widgets[k] ? "checked" : ""}>${v}</label>`,
   )
   .join("")}</div>
 <div class="line"><strong>${ownedNames()}</strong><button id="addOwned" class="accent" aria-label="Изменить имущество">+</button></div>
 <div id="ownedList" hidden><div class="buttons">${ownedTypes.map((v, i) => `<button data-owned="${i}" aria-pressed="${!!(p.widgets.mask & (1 << i))}">${p.widgets.mask & (1 << i) ? "✓ " : "+ "}${v}</button>`).join("")}</div></div>
 <p>Отметьте купленное жильё здесь или кнопкой + в игре. Повторный выбор снимает отметку.</p>
 <div class="line"><label class="option"><input class="switch" type="checkbox" id="moveWidgets" ${editWidgets ? "checked" : ""}>Перетаскивать в игре</label><button id="resetWidgets">Вернуть наверх</button></div>
 <small>После перемещения выключите перетаскивание для пропуска кликов. Откройте статистику Roblox слева. Helper читает Render и Ping через распознавание текста Windows. Если виден только RTT, он подписан отдельно. Прочерк означает, что данных нет.</small>`;
  $("moveWidgets").onchange = (e) => {
    editWidgets = e.target.checked;
    runWidgets();
  };
  $("resetWidgets").onclick = () => {
    delete p.widgets.positions;
    save();
    runWidgets();
  };
  $("addOwned").onclick = () => {
    $("ownedList").hidden = !$("ownedList").hidden;
  };
  for (const b of c.querySelectorAll("[data-owned]"))
    b.onclick = () => {
      window.toggleOwned(+b.dataset.owned);
      $("ownedList").hidden = false;
    };
  for (const b of c.querySelectorAll("[data-widget]"))
    b.onchange = () => {
      p.widgets[b.dataset.widget] = b.checked;
      save();
      runWidgets();
    };
}
function widgetImage(text, width = 312) {
  if (!text) return "";
  const c = document.createElement("canvas");
  const plus = width === 32;
  c.width = width;
  c.height = plus ? 32 : 44;
  const ctx = c.getContext("2d");
  ctx.fillStyle = plus ? "#e52a40" : "#121217";
  ctx.beginPath();
  ctx.roundRect(0, 0, c.width, c.height, 10);
  ctx.fill();
  ctx.fillStyle = "white";
  if (plus) {
    ctx.font = "22px Segoe UI";
    ctx.textAlign = "center";
    ctx.fillText("+", 16, 23);
  } else {
    if (editWidgets) {
      ctx.lineWidth = 2;
      ctx.strokeStyle = "#ff4056";
      ctx.stroke();
    }
    const items = text.split("    ·    ");
    const step = (width - (width === 312 ? 42 : 4)) / items.length;
    items.forEach((label, i) => {
      const path =
        width === 312
          ? "M2 10L11 2L20 10M5 8V19H17V8M9 19V13H13V19"
          : label.startsWith("FPS")
            ? "M2 4H20V16H2ZM11 16V20M7 20H15M5 12L9 8L12 11L16 7"
            : label.startsWith("Сессия")
              ? "M20 11A9 9 0 1 1 2 11A9 9 0 1 1 20 11M11 6V11L15 13"
              : "M3 18V16M8 18V12M13 18V8M18 18V4";
      ctx.save();
      ctx.translate(10 + step * i, 11);
      ctx.strokeStyle = "#ff455d";
      ctx.lineJoin = ctx.lineCap = "round";
      ctx.lineWidth = 2;
      ctx.stroke(new Path2D(path));
      ctx.font = "600 14px Segoe UI";
      ctx.fillText(label, 28, 16, step - 41);
      ctx.restore();
    });
  }
  return c.toDataURL().split(",")[1];
}
function widgetText(w, m, s) {
  return [
    w.fps && "FPS  " + (m.FPS || "—"),
    w.ping &&
      (m.Ping
        ? "Пинг  " + m.Ping + " мс"
        : m.RTT
          ? "RTT  " + m.RTT + " мс"
          : "Пинг  —"),
    w.session && "Сессия  " + elapsed(s.Seconds * 1000),
  ]
    .filter(Boolean)
    .join("    ·    ");
}
let widgetJob,
  widgetGeneration = 0;
function runWidgets() {
  if (!window.sdWidgets) return;
  const gen = ++widgetGeneration;
  if (widgetJob) clock.clear(widgetJob);
  const w = p.widgets;
  const hide = () => sdWidgets("", "", "", 0, false, []);
  if (!Object.keys(widgetLabels).some((k) => w[k])) return hide();
  let last = "";
  async function poll() {
    try {
      const s = await sdSession();
      if (gen !== widgetGeneration) return;
      const m = s.Active && (w.fps || w.ping) ? await sdMeter() : {};
      if (gen !== widgetGeneration) return;
      const line = widgetText(w, m, s);
      const key = JSON.stringify([s.Active, s.Window, line, w.mask]);
      if (last !== key) {
        if (s.Active)
          await sdWidgets(
            widgetImage(line, 388),
            w.owned ? widgetImage(ownedNames()) : "",
            w.owned ? widgetImage("+", 32) : "",
            w.mask,
            editWidgets,
            w.positions || [],
          );
        else await hide();
        last = key;
      }
    } catch {
      if (gen === widgetGeneration) {
        last = "";
        await hide();
      }
    } finally {
      if (gen === widgetGeneration) widgetJob = clock.set(1000, poll);
    }
  }
  poll();
}
