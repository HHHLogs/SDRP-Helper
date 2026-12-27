// Manual actions require a physical hotkey. Calibration uses a
// temporary hotkey and never sends mouse input.
let learning = null,
  rewardJob = null;
function sampleButton(id, title) {
  return `<button type="button" data-sample="${esc(id)}">${esc(title)}${p.samples[id] ? " ✓" : ""}</button>`;
}
function startLearn(id) {
  if (!window.sdLearn) return;
  const used = [
    p.panic,
    ...allKeys.map((i) => p[i].bind),
    p.reward.bind,
    p.route.bind,
  ];
  const key = ["F5", "F11", "Ctrl+F5", "Alt+F5"].find((x) => !used.includes(x));
  if (!key) return warn("Освободите F5");
  learning = { id, key };
  sync();
  const text = "В игре наведите на образец и нажмите " + key;
  warn(text);
  hud("monitor", "Образец · " + key, "Waiting");
}
document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-sample]");
  if (b) startLearn(b.dataset.sample);
});
async function learnNow() {
  const { id, key } = learning;
  learning = null;
  try {
    const err = await sdLearn(key, id);
    if (!err) {
      p.samples[id] = true;
      if (id === "garage") watchGarage(true);
      save();
      for (const b of document.querySelectorAll("[data-sample]"))
        if (b.dataset.sample === id && !b.textContent.endsWith("✓"))
          b.textContent += " ✓";
    }
    hud("monitor", err || "Образец сохранён", err ? "Error" : "Completed");
  } catch {
    hud("monitor", "Ошибка сохранения", "Error");
  } finally {
    sync();
  }
}
function liveOptions(id) {
  if (!window.sdLive) return "Только наблюдение";
  const opt = (name, text, min, max) =>
    `<label>${text}<input type="number" data-option="${id}" name="${name}" min="${min}" max="${max}" value="${p[id][name]}"></label>`;
  return (
    `<label>Выполнять в игре<input data-option="${id}" name="execute" type="checkbox" class="switch" ${p[id].execute ? "checked" : ""}></label>${opt("delay", "Пауза, мс", 50, 5000)}` +
    (id === "fuel"
      ? opt("goal", "Заправить до, %", 1, 100) +
        "<small>По полосе бака. Расходуется игровая валюта, цена неизвестна.</small>"
      : id === "garage"
        ? sampleButton(id, "Запомнить машину") +
          "<small>Выберите машину со Spawn и наведите на её карточку в первых трёх рядах. Закройте гараж. При следующем открытии Helper сам выберет видимую карточку и нажмёт Spawn без бинда.</small>"
        : opt("quantity", "Количество", 1, 12) +
          `<label>Направление<select id="direction"><option>В шкаф</option><option ${p.storage.out ? "selected" : ""}>В рюкзак</option></select></label>` +
          sampleButton(id, "Запомнить предмет") +
          "<small>Выберите предмет в ARMORY и наведите на его ячейку.</small>")
  );
}
function stopReward(note) {
  if (!rewardJob) return;
  clock.clear(rewardJob.timer);
  rewardJob = null;
  sdLive("reward", "", false, 0, false, false);
  if (note) hud("reward", note, "Stopped");
}
function rewardHot(key) {
  if (rewardJob) return stopReward("Остановлено");
  const job = (rewardJob = {});
  async function tick(start) {
    let r;
    try {
      r = await sdLive("reward", key, start, 0, false, !!p.event?.premium);
    } catch {
      r = { Error: "Ошибка связи с приложением" };
    }
    if (job !== rewardJob) return;
    if (r.Error || r.Done) {
      rewardJob = null;
      hud("reward", r.Error || r.State, r.Error ? "Stopped" : "Completed");
      return;
    }
    if (job.note !== r.State) {
      job.note = r.State;
      hud("reward", r.State, "Waiting");
    }
    job.timer = clock.set(300, () => tick(false));
  }
  tick(true);
}
function rewardSettings(c) {
  if (!window.sdLive) return;
  const group = document.createElement("div");
  group.className = "rewardAuto";
  group.innerHTML = `<div class="record">Получать в игре ${bindButton("reward")}<input aria-label="Получать в игре" type="checkbox" class="switch" ${p.reward.enabled ? "checked" : ""}></div>
 <p>Запомните середину кнопки доступной награды. Откройте Christmas Event и нажмите бинд. Повторный бинд остановит получение.</p>
 ${sampleButton("standard", "Standard")}${p.event?.premium ? sampleButton("premium", "Premium") : ""}`;
  $("passState").after(group);
  group.querySelector("input").onchange = (e) => {
    p.reward.enabled = e.target.checked;
    stopReward();
    sync();
    save();
  };
}
function sessionUpdate(snapshot) {
  if (!snapshot.Started && sessionUpdate.start) {
    save();
    sessionUpdate.start = null;
  }
  if (!snapshot.Started || !p.player || !Number.isFinite(snapshot.Seconds))
    return;
  let s = p.sessions.at(-1);
  if (s?.start !== snapshot.Started) {
    s = { start: snapshot.Started, seconds: 0 };
    p.sessions.push(s);
    p.sessions = p.sessions.slice(-60);
  }
  s.seconds = Math.max(s.seconds, snapshot.Seconds);
  if (
    !sessionUpdate.saved ||
    Date.now() - sessionUpdate.saved > 15000 ||
    sessionUpdate.start !== s.start
  ) {
    sessionUpdate.start = s.start;
    sessionUpdate.saved = Date.now();
    save();
  }
}
async function refreshHomes() {
  if (!window.sdHomes || !p.system.houses || !p.properties.length) return;
  const names = p.properties.map((x) => x.name);
  const states = latest.Active ? await sdHomes(names) : [];
  if (!p.system.houses) return;
  p.properties.forEach((x, i) => {
    if (
      x.name !== names[i] ||
      (!p.samples["home:1:" + x.name] && !p.samples["home:2:" + x.name])
    )
      return;
    x.state = states[i] || 0;
    const select = document.querySelector('[data-house="' + i + '"]');
    if (select) select.selectedIndex = x.state;
  });
  drawHomes();
}

let garageTimer,
  garageWatching = false,
  garageGeneration = 0;
function watchGarage(skip = false) {
  if (!window.sdGarage) return;
  const enabled = !!(
    app.observe &&
    app.role === "civil" &&
    p.player &&
    p.garage.enabled &&
    p.garage.execute &&
    p.samples.garage
  );
  if (!skip && enabled === garageWatching) return;
  garageWatching = enabled;
  const gen = ++garageGeneration;
  if (garageTimer) clock.clear(garageTimer);
  if (skip || !enabled) sdGarage(skip ? "skip" : "off");
  if (!enabled) return;
  const m = app.mods.garage;
  async function poll() {
    if (gen !== garageGeneration) return;
    try {
      if (
        !learning &&
        !capture &&
        !rewardJob &&
        !lastRoute?.Running &&
        !Object.values(app.mods).some(active)
      ) {
        const r = await sdGarage("poll");
        if (gen !== garageGeneration || active(m)) return;
        const note = r.Error || r.State;
        if (note && note !== m.note)
          m.update(
            r.Error ? "Stopped" : r.Done ? "Completed" : "Standby",
            note,
            true,
          );
      }
    } catch {
      if (gen === garageGeneration && m.state !== "Error")
        m.update("Error", "Гараж недоступен", true);
    } finally {
      if (gen === garageGeneration) garageTimer = clock.set(420, poll);
    }
  }
  garageTimer = clock.set(420, poll);
}
