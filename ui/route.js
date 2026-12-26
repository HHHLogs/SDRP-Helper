let routeTimer,
  routeEpoch = 0,
  lastRoute = null,
  routeList = "";
function routeOptions(raw = {}) {
  const reserved = [p.panic, p.reward.bind, ...allKeys.map((id) => p[id].bind)];
  const bind = [
    raw.bind,
    "F11",
    "Ctrl+F11",
    "Alt+F11",
    ...Array.from("ABCDEFGHIJKLMNOPQRSTUVWXYZ", (v) => "Ctrl+Shift+" + v),
  ].find((k) => validKey(k) && !reserved.includes(k));
  return {
    bind,
    enabled: !!raw.enabled,
    Mode: raw.Mode === "record" ? "record" : "play",
    Name: raw.Name || "",
    title: raw.title || "",
    Car: raw.Car === 2 ? 2 : 1,
    NPC: raw.NPC === 2 ? 2 : 1,
    Batch: raw.Batch || 3,
    Delay: raw.Delay ?? 500,
    Limit: raw.Limit || 300,
  };
}
function unmountRoute() {
  if (routeTimer) clock.clear(routeTimer);
  routeEpoch++;
  routeList = "";
  lastRoute = null;
  if ($("route") && window.sdRoute) sdRoute("disable", "", "");
}
async function routeAction(action) {
  if (!window.sdRoute || !$("route")) return;
  const r = p.route,
    epoch = ++routeEpoch;
  if (routeTimer) clock.clear(routeTimer);
  const cmd = { ...r, Name: r.Mode === "record" ? r.title : r.Name };
  let s;
  try {
    s = await sdRoute(action, r.bind, JSON.stringify(cmd));
  } catch {
    s = { Error: "Нет связи с модулем", Stage: "Ошибка" };
  }
  if (routeEpoch !== epoch || !$("route")) return;
  if (action === "enable" && s.Error) {
    r.enabled = false;
    $("routeOn").checked = false;
    save();
    sync();
  }
  const color = s.Error
    ? "Error"
    : s.Running
      ? "Running"
      : s.Success
        ? "Completed"
        : r.enabled
          ? "Waiting"
          : "Stopped";
  const status = $("route").querySelector(".status");
  status.style.color = colors[color];
  status.textContent = s.Error
    ? "Ошибка"
    : s.Running
      ? s.Percent + "%"
      : !r.enabled
        ? "Выключено"
        : s.Connected
          ? "На связи"
          : "Жду Studio";
  $("routeStage").textContent =
    s.Error ||
    (!s.Connected && r.enabled && !s.Success
      ? "Запустите карту в Studio"
      : s.Stage === "Жду карту Studio"
        ? "Готово к запуску"
        : s.Stage) ||
    "Ожидание";
  $("routeMeta").textContent =
    elapsed((s.Seconds || 0) * 1000) +
    " · " +
    (s.Filled || 0) +
    " / 14 мест · циклов " +
    (s.Cycles || 0);
  $("routeBalance").textContent = s.Capacity
    ? "Лампы в рюкзаке · " + s.Bag + "   /   Тестовые монеты · " + s.Coins
    : "";
  $("routeBar").style.width = (s.Percent || 0) + "%";
  $("routeFile").textContent = s.File || "";
  $("routeMap").disabled = !r.enabled || s.Running;
  $("routeSettings").disabled = !!s.Running;
  const routes = JSON.stringify(s.Routes || []);
  if (routes !== routeList) {
    routeList = routes;
    const list = $("routeSelect");
    list.replaceChildren(new Option("Без записи", ""));
    for (const path of s.Routes || [])
      list.add(
        new Option(path.Name + " · " + path.Car + " → " + path.NPC, path.Name),
      );
    list.value = r.Name;
    if (list.selectedIndex === -1) {
      list.selectedIndex = 0;
      r.Name = "";
    }
    if (lastRoute?.Running && s.Success && r.Mode === "record") {
      r.Name = r.title.trim();
      r.Mode = "play";
      list.value = r.Name;
      $("routeMode").value = r.Mode;
      save();
    }
    routeFields();
  }
  if (
    action === "toggle" ||
    (lastRoute?.Running &&
      (!s.Running || (s.Stage !== lastRoute.Stage && s.Count === 0))) ||
    (s.Error && s.Error !== lastRoute?.Error)
  )
    hud("route", s.Error || s.Stage, color);
  lastRoute = s;
  if (r.enabled)
    routeTimer = clock.set(s.Running ? 300 : 1000, () => routeAction("status"));
}
function routeFields() {
  const recording = p.route.Mode === "record";
  $("routeRecord").hidden = !recording;
  $("routePlay").hidden = recording;
  for (const k of ["Car", "NPC"]) {
    const box = $("routeSettings").querySelector("[name=" + k + "]");
    const path = JSON.parse(routeList || "[]").find(
      (path) => path.Name === p.route.Name,
    );
    box.disabled = !recording && !!path;
    box.value = box.disabled ? path[k] : p.route[k];
  }
  $("routeHint").textContent = recording
    ? "У автомобиля нажмите бинд, пройдите к продавцу и повторите бинд для сохранения."
    : "Пешком к продавцу и обратно до заполнения 14 мест. Бинд в Studio запускает и останавливает цикл.";
}
function mountRoute() {
  const r = p.route;
  const num = (name, label, min, max) =>
    `<label>${label}<input type="number" name="${name}" min="${min}" max="${max}" value="${Number(r[name])}"></label>`;
  $("desk").insertAdjacentHTML(
    "beforeend",
    `<article id="route"><div class="head">
 <button class="summary" aria-expanded="false"><span class="tile">${svg("route")}</span><span><b>Auto Route</b><small>Эксперимент · карта Roblox Studio</small></span></button>
 <span class="status">Выключено</span>${bindButton("route")}<input aria-label="Включить Auto Route" id="routeOn" type="checkbox" class="switch" ${r.enabled ? "checked" : ""}>
 <button class="expand" aria-label="Параметры">${svg("down")}</button></div>
 <div class="drawer"><div><div class="routeBody"><div class="line"><b id="routeStage">Ожидание</b><span id="routeMeta"></span></div>
 <div class="bar"><div id="routeBar" style="width:0%"></div></div>
 <small id="routeBalance"></small><fieldset id="routeSettings">
 <label>Режим<select name="Mode" id="routeMode"><option value="play">Воспроизведение</option><option value="record">Запись</option></select></label>
 <label id="routePlay">Маршрут<select name="Name" id="routeSelect"><option value="">Без записи</option></select></label>
 <label id="routeRecord">Название<input name="title" maxlength="32" placeholder="Мой маршрут" value="${esc(r.title)}"></label>
 <label>Припаркованное авто<select name="Car"><option value="1">Авто 1</option><option value="2">Авто 2</option></select></label>
 <label>Магазин<select name="NPC"><option value="1">Продавец 1</option><option value="2">Продавец 2</option></select></label>
 ${num("Batch", "Ламп за покупку", 1, 14)}${num("Delay", "Пауза, мс", 0, 10000)}${num("Limit", "Лимит, с", 10, 3600)}
 </fieldset><p id="routeHint"></p>
 <button id="routeMap" disabled>Создать карту и открыть папку</button><p id="routeFile"></p>
 <small>Включите модуль и создайте карту. Откройте AutoRoute.rbxlx в Studio, разрешите HTTP Requests и нажмите Play. Карта содержит локальный ключ. Не публикуйте её.</small>
 </div></div></div></article>`,
  );
  const el = $("route");
  el.querySelector(".head").onclick = (e) => {
    if (!e.target.closest(".bind,input"))
      el.querySelector(".summary").setAttribute(
        "aria-expanded",
        el.classList.toggle("open"),
      );
  };
  $("routeMode").value = r.Mode;
  $("routeMeta").textContent = "00:00:00 · 0 / 14 мест";
  $("routeSettings").onchange = (e) => {
    const t = e.target;
    if (t.type === "number")
      t.value = r[t.name] = Math.min(
        +t.max,
        Math.max(+t.min, Math.floor(+t.value)),
      );
    else r[t.name] = ["Car", "NPC"].includes(t.name) ? +t.value : t.value;
    routeFields();
    save();
  };
  $("routeMap").onclick = () => routeAction("map");
  $("routeOn").onchange = (e) => {
    r.enabled = e.target.checked;
    save();
    sync();
    routeAction(r.enabled ? "enable" : "disable");
  };
  routeFields();
  if (r.enabled) routeAction("enable");
}
