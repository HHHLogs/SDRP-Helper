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
    playerVersion: 1,
    Mode: raw.playerVersion && raw.Mode === "play" ? "play" : "record",
    Name: raw.playerVersion ? raw.Name || "" : "",
    title: raw.playerVersion ? raw.title || "" : "Маршрут 1",
    Repeat: raw.Repeat || 5,
    AutoLoad: raw.AutoLoad ?? true,
    Clicks: !!raw.Clicks,
    Camera: !!raw.Camera,
    Limit: raw.Limit || 300,
  };
}
function landmarkName() {
  return (p.route.Mode === "record" ? p.route.title : p.route.Name).trim();
}
function cancelLandmark() {
  if (learning?.id !== "routeView") return;
  learning = null;
  sync();
  if ($("routeMark")) markLabel();
}
function markLabel() {
  const pending = learning?.id === "routeView";
  const name = landmarkName();
  const saved =
    name &&
    (p.route.Mode === "record"
      ? lastRoute?.Draft === name
      : lastRoute?.Routes?.some((t) => t.Name === name && t.Camera));
  $("routeMark").textContent = pending
    ? "Отменить · " + learning.key
    : saved
      ? "Изменить ориентир"
      : "Задать ориентир";
  $("markHelp").textContent = pending
    ? "Перейдите в Roblox, выставьте камеру и нажмите " + learning.key + "."
    : saved
      ? p.route.Mode === "record"
        ? "Ориентир готов. Запишите путь с этим названием."
        : "Ориентир сохранён для выбранного маршрута."
      : "Ориентир можно задать до записи или изменить у готового маршрута.";
}
async function armLandmark() {
  if (learning?.id === "routeView") return cancelLandmark();
  if (!p.route.enabled) return warn("Включите Auto Route");
  const name = landmarkName();
  if (!name) return warn("Укажите название или выберите маршрут");
  if (learning) return warn("Сначала завершите выбор образца");
  const used = [...bindings(), ...allKeys.map((i) => p[i].bind), p.reward.bind];
  const key = ["F5", "Ctrl+F5", "Alt+F5"].find((k) => !used.includes(k));
  if (!key) return warn("Освободите F5 или Ctrl+F5");
  const target = (learning = {
    id: "routeView",
    mode: p.route.Mode,
    name,
    key,
  });
  markLabel();
  const bad = await register();
  if (learning !== target) return;
  if (bad) {
    cancelLandmark();
    return warn("Сочетание занято в Windows · " + bad);
  }
  hud("route", "Выставьте ракурс · " + key, "Waiting");
}
function unmountRoute() {
  cancelLandmark();
  if (routeTimer) clock.clear(routeTimer);
  routeEpoch++;
  routeList = "";
  lastRoute = null;
  if ($("route") && window.sdRoute) sdRoute("disable", "", "");
}
async function routeAction(action, key) {
  if (!window.sdRoute || !$("route")) return;
  const r = p.route,
    epoch = ++routeEpoch;
  if (routeTimer) clock.clear(routeTimer);
  const cmd = {
    ...r,
    Delay: p.cargo.delay,
    Name: r.Mode === "record" ? r.title : r.Name,
  };
  let s;
  try {
    s = await sdRoute(action, key || r.bind, JSON.stringify(cmd));
  } catch {
    s = { Error: "Нет связи с модулем", Stage: "Ошибка" };
  }
  if (routeEpoch !== epoch || !$("route")) return;
  if (action === "landmark" && !s.Error && s.Success) {
    r.Camera = true;
    $("routeSettings").querySelector("[name=Camera]").checked = true;
    save();
  }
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
        : s.Success
          ? "Готово"
          : "Жду бинд";
  $("routeStage").textContent = s.Error || s.Stage || "Ожидание";
  $("routeMeta").textContent =
    elapsed((s.Seconds || 0) * 1000) +
    " · действий " +
    (s.Count || 0) +
    " · повторов " +
    (s.Cycles || 0);
  $("routeInput").textContent = s.Presses
    ? "Нажатий отправлено через Windows · " + s.Presses
    : "";
  $("routeBar").style.width = (s.Percent || 0) + "%";
  $("routeSettings").disabled = !!s.Running;
  const routes = JSON.stringify(s.Routes || []);
  if (routes !== routeList) {
    routeList = routes;
    const list = $("routeSelect");
    list.replaceChildren(new Option("Выберите запись", ""));
    for (const path of s.Routes || [])
      list.add(
        new Option(
          path.Name +
            " · " +
            (path.Duration / 1000).toFixed(1) +
            " с" +
            (path.Clicks ? " · ЛКМ" : "") +
            (path.Camera ? " · ракурс" : ""),
          path.Name,
        ),
      );
    list.value = r.Name;
    if (list.selectedIndex === -1) {
      list.selectedIndex = 0;
      r.Name = "";
    }
    if (
      (s.Success || s.Saved) &&
      r.Mode === "record" &&
      s.Routes?.some((t) => t.Name === r.title.trim())
    ) {
      r.Name = r.title.trim();
      r.Mode = "play";
      list.value = r.Name;
      $("routeMode").value = r.Mode;
      save();
    }
    if (!s.Routes?.length && r.enabled && !s.Error) {
      r.Mode = "record";
      $("routeMode").value = r.Mode;
    }
    routeFields();
  }
  if (
    action === "toggle" ||
    action === "landmark" ||
    (lastRoute?.Running &&
      (!s.Running ||
        (s.Stage !== lastRoute.Stage && (s.Loading || s.Count === 0)))) ||
    (s.Error && s.Error !== lastRoute?.Error)
  )
    hud("route", s.Error || s.Stage, color);
  lastRoute = s;
  markLabel();
  if (r.enabled)
    routeTimer = clock.set(s.Loading ? 150 : s.Running ? 300 : 1000, () =>
      routeAction("status"),
    );
}
function routeFields() {
  markLabel();
  const recording = p.route.Mode === "record";
  $("routeRecord").hidden = !recording;
  $("routePlay").hidden = recording;
  $("routeLoops").hidden = recording && !p.route.AutoLoad;
  $("routeDelete").hidden = recording || !p.route.Name;
  $("routeHint").textContent = p.route.AutoLoad
    ? "Закончите путь у машины с открытым отсеком. После сохранения и каждого прохода Helper запустит загрузку. При нехватке коробок повторит путь до лимита."
    : recording
      ? "Встаньте у машины в San Diego. Нажмите бинд, пройдите маршрут и нажмите ещё раз для сохранения."
      : "Вернитесь в исходную точку с тем же направлением камеры. Бинд запускает и останавливает повтор.";
}
function mountRoute() {
  const r = p.route;
  const num = (name, label, min, max) =>
    `<label>${label}<input type="number" name="${name}" min="${min}" max="${max}" value="${Number(r[name])}"></label>`;
  $("desk").insertAdjacentHTML(
    "beforeend",
    `<article id="route"><div class="head">
 <button class="summary" aria-expanded="false"><span class="tile">${svg("route")}</span><span><b>Auto Route</b><small>San Diego · запись и повтор</small></span></button>
 <span class="status">Выключено</span>${bindButton("route")}<input aria-label="Включить Auto Route" id="routeOn" type="checkbox" class="switch" ${r.enabled ? "checked" : ""}>
 <button class="expand" aria-label="Параметры">${svg("down")}</button></div>
 <div class="drawer"><div><div class="routeBody"><div class="line"><b id="routeStage">Ожидание</b><span id="routeMeta"></span></div>
 <div class="bar"><div id="routeBar" style="width:0%"></div></div>
 <small id="routeInput"></small><fieldset id="routeSettings">
 <label>Режим<select name="Mode" id="routeMode"><option value="play">Воспроизведение</option><option value="record">Запись</option></select></label>
 <label id="routePlay">Маршрут<select name="Name" id="routeSelect"><option value="">Выберите запись</option></select></label>
 <label id="routeRecord">Название<input name="title" maxlength="32" placeholder="Мой маршрут" value="${esc(r.title)}"></label>
 <div id="routeLoops">${num("Repeat", "Повторений", 1, 50)}</div>${num("Limit", "Лимит, с", 10, 3600)}
 <label>Запись и повтор ЛКМ <input type="checkbox" class="switch" name="Clicks" ${r.Clicks ? "checked" : ""} style="width:43px"></label>
 <label>Загрузка после пути · ${esc(p.cargo.bind)} <input type="checkbox" class="switch" name="AutoLoad" ${r.AutoLoad ? "checked" : ""} style="width:43px"></label>
 <label>Фиксация ракурса <input type="checkbox" class="switch" name="Camera" ${r.Camera ? "checked" : ""} style="width:43px"></label>
 <button type="button" id="routeMark">Задать ориентир</button>
 <small id="markHelp"></small>
 <button id="routeDelete">Удалить запись</button>
 </fieldset><p id="routeHint"></p>
 <small>WASD · Shift · пробел · E/F · ←/→. С фиксацией не поворачивайте камеру. Перед повтором встаньте там же и направьте камеру примерно как при записи. ПКМ, Esc и потеря фокуса отменяют маршрут. Включайте только с разрешения игры.</small>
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
  $("routeMeta").textContent = "00:00:00 · действий 0";
  $("routeMark").onclick = armLandmark;
  $("routeSettings").onchange = (e) => {
    cancelLandmark();
    const t = e.target;
    if (t.type === "number")
      t.value = r[t.name] = Math.min(
        +t.max,
        Math.max(+t.min, Math.floor(+t.value)),
      );
    else r[t.name] = t.type === "checkbox" ? t.checked : t.value;
    if (t.name === "Mode" && r.Mode === "record" && r.title === r.Name) {
      const routes = JSON.parse(routeList || "[]");
      let n = 1;
      while (routes.some((t) => t.Name === "Маршрут " + n)) n++;
      el.querySelector("[name=title]").value = r.title = "Маршрут " + n;
    }
    $("routeDelete").textContent = "Удалить запись";
    routeFields();
    save();
  };
  $("routeDelete").onclick = (e) => {
    if (e.target.textContent === "Удалить запись") {
      e.target.textContent = "Подтвердить удаление";
      return;
    }
    e.target.textContent = "Удалить запись";
    routeAction("delete");
  };
  $("routeOn").onchange = (e) => {
    cancelLandmark();
    r.enabled = e.target.checked;
    save();
    sync();
    routeAction(r.enabled ? "enable" : "disable");
  };
  routeFields();
  if (r.enabled) routeAction("enable");
}
