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
  const cmd = {
    ...r,
    Delay: p.cargo.delay,
    Name: r.Mode === "record" ? r.title : r.Name,
  };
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
            (path.Clicks ? " · ЛКМ" : ""),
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
    (lastRoute?.Running &&
      (!s.Running ||
        (s.Stage !== lastRoute.Stage && (s.Loading || s.Count === 0)))) ||
    (s.Error && s.Error !== lastRoute?.Error)
  )
    hud("route", s.Error || s.Stage, color);
  lastRoute = s;
  if (r.enabled)
    routeTimer = clock.set(s.Loading ? 150 : s.Running ? 300 : 1000, () =>
      routeAction("status"),
    );
}
function routeFields() {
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
  $("routeSettings").onchange = (e) => {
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
    r.enabled = e.target.checked;
    save();
    sync();
    routeAction(r.enabled ? "enable" : "disable");
  };
  routeFields();
  if (r.enabled) routeAction("enable");
}
