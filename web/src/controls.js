export function mountDashboard(sample) {
  const $ = (id) => document.getElementById(id);
  let unit="Celsius"
  const sensor=t=>formatNum.format(unit==="Celsius"?t:t*1.8+32)+(unit==="Celsius"?" °C":" °F")
  window.addEventListener("hl-preferences",e=>{unit=e.detail.unit})
  const bb = document.getElementById("bb"),
    pop = document.getElementById("pop");
  function op(o) {
    pop.hidden = !o;
    bb.setAttribute("aria-expanded", o);
  }
  bb.addEventListener("click", (e) => {
    e.stopPropagation();
    op(pop.hidden);
  });
  document.addEventListener("click", (e) => {
    if (!pop.hidden && !pop.contains(e.target)) op(false);
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !pop.hidden) {
      op(false);
      bb.focus();
    }
  });
  document
    .querySelectorAll('a[href="#"]')
    .forEach((a) => a.addEventListener("click", (e) => e.preventDefault()));
  const tray = document.querySelector(".tray");
  function syncHeader() {
    tray.classList.toggle("glass", scrollY > 5 || !pop.hidden);
  }
  window.addEventListener("scroll", syncHeader, { passive: true });
  window.addEventListener("pageshow", syncHeader);
  new MutationObserver(syncHeader).observe(pop, {
    attributes: true,
    attributeFilter: ["hidden"],
  });
  syncHeader();

  const demo = !!sample;
  const picker = $("iface");
  const networkKey = "homeLabs.interface." + (demo ? "preview" : "server");
  let preference = "";
  try {
    preference = localStorage.getItem(networkKey) || "";
  } catch {}
  let ports = new Map();
  let selected = "";
  const rateFormat = new Intl.NumberFormat("id-ID", {
    maximumFractionDigits: 1,
  });
  function displayRate(value) {
    if (value == null) return "—";
    const units = ["B/s", "KB/s", "MB/s", "GB/s", "TB/s"];
    let idx = 0;
    while (value >= 1024 && idx < units.length - 1) {
      value /= 1024;
      idx++;
    }
    return (
      rateFormat.format(value >= 100 ? Math.round(value) : value) +
      " " +
      units[idx]
    );
  }
  function graph(history) {
    const last = history.at(-1);
    const max = Math.max(1, ...history.flatMap((p) => [p.up, p.down]));
    for (const key of ["Down", "Up"]) {
      const points = history.map((p) => ({
        x: Math.max(1, Math.min(319, 319 - ((last.time - p.time) * 318) / 60)),
        y: 55 - (50 * p[key.toLowerCase()]) / max,
      }));
      if (points.length) {
        if (points[0].x > 1) points.unshift({ x: 1, y: points[0].y });
        if (points.at(-1).x < 319) points.push({ x: 319, y: points.at(-1).y });
      }
      let line = "";
      let previous = null;
      for (const point of points) {
        if (!previous) line = "M" + point.x + "," + point.y;
        else {
          const half = (point.x + previous.x) / 2;
          line += " C" + half + "," + previous.y + " " + half + "," + point.y + " " + point.x + "," + point.y;
        }
        previous = point;
      }
      $("line" + key).setAttribute("d", line);
      $("fill" + key).setAttribute("d", line ? line + " L319,55 L1,55 Z" : "");
    }
  }
  function render(message = "") {
    const port = ports.get(selected);
    const history = port?.history || [];
    const latest = history.at(-1);
    const active = port?.state === "up";
    const down = displayRate(latest?.down);
    const up = displayRate(latest?.up);
    $("mode").textContent = demo
      ? "Demo"
      : message
        ? "Tanpa data"
        : active
          ? "Aktif"
          : "Nonaktif";
    $("mode").dataset.active = String(!demo && active);
    $("notice").textContent =
      message ||
      (!active ? "Antarmuka tidak aktif" : !latest ? "Mengukur trafik…" : "");
    $("notice").hidden = !$("notice").textContent;
    $("jump").setAttribute(
      "aria-label",
      (demo ? "Demo. " : "") +
        "Jaringan " +
        selected +
        ", unduh " +
        down +
        ", unggah " +
        up,
    );
    for (const el of document.querySelectorAll("[data-value]")) {
      const [number, unit] = (el.dataset.value === "down" ? down : up).split(
        " ",
      );
      el.textContent = number;
      if (unit) {
        const small = document.createElement("small");
        small.textContent = unit;
        el.append(" ", small);
      }
    }
    graph(history);
  }
  const list = $("portList");
  const host = picker.parentElement;
  function makePicker(picker, list) {
    const host = picker.parentElement;
    function closeList(restore = false) {
      list.hidden = true;
      picker.setAttribute("aria-expanded", "false");
      if (restore) picker.focus({ preventScroll: true });
    }
    function positionList() {
      if (list.hidden) return;
      const box = picker.getBoundingClientRect();
      const below = innerHeight - box.bottom - 8;
      const above = box.top - tray.getBoundingClientRect().bottom - 8;
      const flip =
        below < Math.min(238, list.scrollHeight + 2) && above > below;
      list.classList.toggle("above", flip);
      list.style.maxHeight =
        Math.min(238, Math.max(58, flip ? above : below)) + "px";
    }
    function highlight(item) {
      if (!item) return;
      for (const row of list.children) row.tabIndex = row === item ? 0 : -1;
      item.focus({ preventScroll: true });
      if (item.offsetTop < list.scrollTop) list.scrollTop = item.offsetTop - 5;
      if (
        item.offsetTop + item.offsetHeight >
        list.scrollTop + list.clientHeight
      )
        list.scrollTop =
          item.offsetTop + item.offsetHeight - list.clientHeight + 5;
    }
    function openList() {
      if (!list.childElementCount) return;
      list.hidden = false;
      picker.setAttribute("aria-expanded", "true");
      positionList();
      highlight(
        list.querySelector('[aria-selected="true"]') || list.firstElementChild,
      );
    }
    picker.addEventListener("click", () =>
      list.hidden ? openList() : closeList(),
    );
    host.addEventListener("keydown", (event) => {
      if (event.key === "Escape" && !list.hidden) {
        event.preventDefault();
        closeList(true);
        return;
      }
      if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
      event.preventDefault();
      const wasClosed = list.hidden;
      if (wasClosed) openList();
      if (event.key === "Home") highlight(list.firstElementChild);
      else if (event.key === "End") highlight(list.lastElementChild);
      else if (!wasClosed) {
        const row = document.activeElement;
        highlight(
          event.key === "ArrowDown"
            ? row.nextElementSibling || list.firstElementChild
            : row.previousElementSibling || list.lastElementChild,
        );
      }
    });
    function outside(event) {
      if (!list.hidden && !host.contains(event.target)) closeList();
    }
    document.addEventListener("pointerdown", outside);
    document.addEventListener("focusin", outside);
    window.addEventListener("resize", positionList);
    window.addEventListener(
      "scroll",
      () => {
        if (list.hidden) return;
        const box = picker.getBoundingClientRect();
        if (
          box.bottom < tray.getBoundingClientRect().bottom ||
          box.top > innerHeight
        )
          closeList();
        else positionList();
      },
      { passive: true },
    );
    return closeList;
  }
  const closeList = makePicker(picker, list);
  function markChoice() {
    $("chosen").textContent = selected;
    picker.setAttribute("aria-label", "Pilih jaringan, " + selected);
    picker.title = selected;
    for (const row of list.children) {
      const active = ports.get(row.value).state === "up";
      row.setAttribute("aria-selected", String(row.value === selected));
      row.setAttribute(
        "aria-label",
        row.value + (demo ? "" : active ? ", aktif" : ", nonaktif"),
      );
      row.querySelector(".portState").classList.toggle("online", active);
    }
  }
  function portItem(name) {
    const row = document.createElement("button");
    row.type = "button";
    row.tabIndex = -1;
    row.value = name;
    row.title = name;
    row.setAttribute("role", "option");
    const icon = /^(wl|wifi)/i.test(name)
      ? "M2 8a16 16 0 0 1 20 0M5 12a11 11 0 0 1 14 0m-11 4a6 6 0 0 1 8 0M12 20h.01"
      : "M5 4h14a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2ZM7 19v-5h3v-2h4v2h3v5M8 7v2m4-2v2m4-2v2";
    row.innerHTML =
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="' +
      icon +
      '"/></svg><span class="portName"></span><span class="portState" aria-hidden="true"></span>';
    row.querySelector(".portName").textContent = name;
    row.querySelector(".portState").hidden = demo;
    row.addEventListener("click", () => {
      preference = selected = name;
      try {
        localStorage.setItem(networkKey, selected);
      } catch {}
      markChoice();
      render();
      closeList(true);
    });
    return row;
  }
  function applyPorts(next, message = "") {
    ports = next;
    const names = [...ports.keys()];
    if (
      names.length !== list.childElementCount ||
      names.some((name, i) => list.children[i].value !== name)
    ) {
      closeList(!list.hidden && names.length > 0);
      list.replaceChildren(...names.map(portItem));
    }
    host.hidden = !names.length;
    selected = ports.has(preference)
      ? preference
      : names.find((name) => ports.get(name).state === "up") || names[0] || "";
    markChoice();
    render(message || (names.length ? "" : "Tidak ada antarmuka fisik"));
  }
  function receive(rows) {
    if (!Array.isArray(rows)) throw new Error("Format data tidak sesuai");
    const next = new Map();
    for (const row of rows) {
      const { name, state, bytesRecv, bytesSent, time } = row;
      if (
        !name ||
        ![bytesRecv, bytesSent, time].every((v) => Number.isFinite(v) && v >= 0)
      )
        continue;
      const prev = ports.get(name);
      const elapsed = time - prev?.time;
      let history = (prev?.history || []).filter((point) => point.time >= time - 60);
      if (state === "up" && history.at(-1)?.time !== time) {
        let down = Number.isFinite(row.rxBps) ? row.rxBps : null;
        let up = Number.isFinite(row.txBps) ? row.txBps : null;
        if (prev?.state === "up" && elapsed > 0 && bytesRecv >= prev.bytesRecv && bytesSent >= prev.bytesSent) {
          down = (bytesRecv - prev.bytesRecv) / elapsed;
          up = (bytesSent - prev.bytesSent) / elapsed;
        }
        if (down !== null && up !== null) history.push({ time, down, up });
        else if (history.length) history.push({ time, down: history.at(-1).down, up: history.at(-1).up });
      }
      next.set(name, { ...row, history });
    }
    applyPorts(next);
  }
  const volumeButton = $("volumeButton"),
    volumeList = $("volumeList");
  const closeVolumes = makePicker(volumeButton, volumeList);
  const formatNum = new Intl.NumberFormat("id-ID", {
    maximumFractionDigits: 1,
  });
  const units = ["B", "KB", "MB", "GB", "TB", "PB"];
  function unitIndex(n) {
    return Math.min(
      units.length - 1,
      Math.max(0, Math.floor(Math.log(Math.max(1, n)) / Math.log(1000))),
    );
  }
  function size(n) {
    if (!Number.isFinite(n)) return "—";
    const k = unitIndex(n);
    return formatNum.format(n / 1000 ** k) + " " + units[k];
  }
  function pair(a, b, scale = 1000) {
    if (!Number.isFinite(a) || !Number.isFinite(b)) return "—";
    const k =
      scale === 1000
        ? unitIndex(b)
        : Math.max(
            0,
            Math.min(5, Math.floor(Math.log(Math.max(1, b)) / Math.log(scale))),
          );
    return (
      formatNum.format(a / scale ** k) +
      " / " +
      formatNum.format(b / scale ** k) +
      " " +
      units[k]
    );
  }
  const storageBar = $("storageBar");
  let drives = [],
    volumes = [],
    currentVolume = "",
    diskError = "",
    signature = "";
  function setVolume(id) {
    currentVolume = id;
    closeVolumes();
    drawStorage();
    volumeButton.focus({ preventScroll: true });
  }
  function volumeOption(v) {
    const button = document.createElement("button");
    button.type = "button";
    button.tabIndex = -1;
    button.value = v.id;
    button.setAttribute("role", "option");
    button.title = v.name + (v.path ? " · " + v.path : "");
    const label = document.createElement("span");
    label.className = "volumeChoice";
    const name = document.createElement("strong"),
      desc = document.createElement("small");
    name.textContent = v.name;
    desc.textContent = v.desc;
    label.append(name, desc);
    button.append(label);
    button.addEventListener("click", () => setVolume(v.id));
    return button;
  }
  function drawStorage() {
    const active = volumes.find((v) => v.id === currentVolume) || {
      name: "HOME",
      desc: "Penyimpanan utama",
      id: "",
      total: 0,
    };
    $("openStorage").disabled = !active.total;
    $("openStorage").setAttribute(
      "aria-label",
      "Buka " + active.name + " di Files",
    );
    const choices = volumes;
    const nextSignature = JSON.stringify(
      choices.map((v) => [v.id, v.name, v.desc, v.path]),
    );
    if (nextSignature !== signature) {
      closeVolumes(!volumeList.hidden);
      volumeList.replaceChildren(...choices.map(volumeOption));
      signature = nextSignature;
    }
    for (const option of volumeList.children)
      option.setAttribute("aria-selected", String(option.value === active.id));
    volumeButton.disabled = !volumes.length;
    volumeButton.setAttribute(
      "aria-label",
      "Pilih penyimpanan, " + active.name,
    );
    $("volumeName").textContent = active.name;
    const primary = !active.id || active.path === "/";
    $("volumeDesc").textContent = diskError
      ? "Storage"
      : primary
        ? "Terpakai"
        : active.desc;
    const ok = active.total > 0;
    const usagePercent = ok
      ? Math.max(0, Math.min(100, (100 * active.used) / active.total))
      : 0;
    const pct = Math.round(usagePercent);
    $("percent").hidden = !ok;
    $("percent").textContent = pct + "%";
    const suffix = document.createElement("span");
    suffix.className = "suffix";
    suffix.textContent = " terpakai";
    if (!primary) $("percent").append(suffix);
    $("used").textContent = ok ? size(active.used) : "—";
    $("total").textContent = ok ? "/ " + size(active.total) : "";
    $("available").textContent = ok
      ? size(active.available) + " tersedia"
      : diskError || "Belum ada volume aktif";
    storageBar.hidden = false;
    storageBar.style.visibility = ok ? "visible" : "hidden";
    storageBar.setAttribute("aria-valuenow", String(pct));
    storageBar.setAttribute("aria-label", "Kapasitas terpakai, " + active.name);
    storageBar.parentElement.dataset.level =
      usagePercent >= 90
        ? "critical"
        : usagePercent >= 80
          ? "warning"
          : "normal";
    storageBar.firstElementChild.style.width = usagePercent + "%";
  }
  function showUptime(seconds) {
    const valid = Number.isFinite(seconds) && seconds >= 0;
    const days = Math.floor(seconds / 86400);
    const hours = Math.floor(seconds / 3600) % 24;
    const minutes = Math.floor(seconds / 60) % 60;
    const value = $("uptime");
    value.textContent = valid
      ? (days ? days + "d " : "") +
        (hours || days ? hours + "h " : "") +
        minutes +
        "m"
      : "—";
    const link = value.parentElement;
    link.title =
      (demo ? "Demo · " : "") +
      "Uptime " +
      (valid
        ? (days ? days + " hari " : "") + hours + " jam " + minutes + " menit"
        : "tidak tersedia");
    link.setAttribute("aria-label", link.title + ", kembali ke atas");
  }
  const deploySymbols = new Map([
    [
      "nextcloud",
      [
        "Nextcloud",
        '<g stroke="#49aeef" stroke-width="3.1" fill="none"><circle cx="16" cy="16" r="6.6"/><circle cx="4.8" cy="16" r="3.3"/><circle cx="27.2" cy="16" r="3.3"/></g>',
      ],
    ],
    [
      "cloudflare",
      [
        "Cloudflare",
        '<path fill="#81acf3" d="M7 24a6 6 0 0 1-.4-12A9 9 0 0 1 24 14a5 5 0 1 1 1 10Z"/><path stroke="#284677" stroke-width="2" d="M10 18h12m-4-4 4 4-4 4" fill="none" stroke-linejoin="round"/>',
      ],
    ],
    [
      "aria2",
      [
        "Aria2 + AriaNg",
        '<path d="M16 4v16m-7-7 7 7 7-7M5 21v5h22v-5" stroke="#ac94fa" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
      ],
    ],
  ]);
  const projectMark =
    '<path d="m16 3 12 7v13l-12 6-12-6V10Zm0 26V16L4 10m12 6 12-6M10 6.5 22 13" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linejoin="round"/>';
  const deployViews = [$("recentDeploy"), $("activeDeploy")];
  let activeOnly = false;
  let deploySnapshot;
  let activityData = {};

  let serverOffset = 0;
  const absoluteTime = new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
  const shortDate = new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
  });
  function refreshActivityTimes() {
    const now = Date.now() + serverOffset;
    for (const stamp of $("deployList").querySelectorAll("time")) {
      const at = Date.parse(stamp.dateTime);
      const minutes = Math.max(0, Math.floor((now - at) / 60000));
      stamp.textContent =
        minutes < 1
          ? "Baru saja"
          : minutes < 60
            ? minutes + " menit lalu"
            : minutes < 1440
              ? Math.floor(minutes / 60) + " jam lalu"
              : minutes < 10080
                ? Math.floor(minutes / 1440) + " hari lalu"
                : shortDate.format(at);
    }
  }
  function activityResult(ok) {
    const status = element(
      "span",
      ok ? "activityStatus" : "activityStatus failed",
    );
    const mark = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    mark.setAttribute("viewBox", "0 0 16 16");
    mark.setAttribute("aria-hidden", "true");
    mark.innerHTML =
      '<g fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="8" r="6.5"/><path d="' +
      (ok ? "m5 8 2 2 4-4" : "m6 6 4 4m0-4-4 4") +
      '"/></g>';
    status.append(mark, ok ? "Deploy berhasil" : "Deploy gagal");
    return status;
  }
  const historyView = $("deployHistory");
  const historyFilters = [...$("historyFilters").querySelectorAll("button")];
  const historyDate = new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  const historyTime = new Intl.DateTimeFormat("id-ID", {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
  const pageSize = 10;
  let historyFilter = "all";
  let pageIndex = 0;
  let pageSnapshot;
  let historyEntry = false;
  function selectDeployments(filter) {
    const running = filter === "active";
    const records = running ? activityData.deployments : activityData.activity;
    if (!Array.isArray(records)) {
      const error = running
        ? activityData.deployError || "Status Docker tidak tersedia."
        : activityData.loading
          ? "Memuat aktivitas…"
          : "Riwayat deploy tidak tersedia.";
      return { items: [], message: error };
    }
    const items =
      filter === "ok" || filter === "failed"
        ? records.filter((item) => item.ok === (filter === "ok"))
        : records;
    const empty = {
      all: "Belum ada riwayat deploy.",
      ok: "Belum ada deploy yang berhasil.",
      failed: "Tidak ada deploy yang gagal.",
      active: "Belum ada deployment yang berjalan.",
    };
    return { items, message: items.length ? "" : empty[filter] };
  }
  function renderDeployRows(list, items, running, full = false) {
    const rows = document.createDocumentFragment();
    for (const item of items) {
      const icon = deploySymbols.get(item.name);
      const row = element("li", "deployLine");
      const details = element("span", "deployDetails");
      const name = element(
        "span",
        "deployName",
        demo && icon ? icon[0] : item.name,
      );
      name.title = name.textContent;
      details.append(name);
      const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
      svg.setAttribute("viewBox", "0 0 32 32");
      svg.setAttribute("aria-hidden", "true");
      svg.setAttribute("class", "projectSymbol");
      svg.innerHTML = icon?.[1] || projectMark;
      if (typeof item.icon === "string" && item.icon.length < 8192 && /^data:image\/png;base64,[A-Za-z0-9+/]+={0,2}$/.test(item.icon)) {
        const img = document.createElement("img");
        img.className = "projectSymbol";
        img.alt = "";
        img.addEventListener("error", () => img.replaceWith(svg), { once: true });
        img.src = item.icon;
        row.append(img, details);
      } else row.append(svg, details);
      if (running) {
        details.append(
          element("span", "deployQty", item.containers + " container"),
        );
        row.append(element("span", "deployState", "Berjalan"));
      } else {
        details.append(activityResult(item.ok));
        const stamp = element("time");
        const date = new Date(item.at * 1000);
        stamp.dateTime = date.toISOString();
        stamp.title = absoluteTime.format(date);
        stamp.setAttribute("aria-label", stamp.title);
        if (full)
          stamp.append(
            historyDate.format(date),
            element("span", "", historyTime.format(date).replace(".", ":")),
          );
        row.append(stamp);
      }
      rows.append(row);
    }
    list.replaceChildren(rows);
  }
  function renderPage(resetScroll = false) {
    if (!historyView.open) return;
    const { items, message } = selectDeployments(historyFilter);
    const pages = Math.max(1, Math.ceil(items.length / pageSize));
    pageIndex = Math.max(0, Math.min(pageIndex, pages - 1));
    const start = pageIndex * pageSize;
    const end = Math.min(start + pageSize, items.length);
    const slice = items.slice(start, end);
    const snapshot = JSON.stringify([
      historyFilter,
      pageIndex,
      items.length,
      slice,
      message,
    ]);
    if (resetScroll) $("historyScroll").scrollTop = 0;
    if (snapshot === pageSnapshot) return;
    pageSnapshot = snapshot;
    for (const button of historyFilters) {
      button.setAttribute(
        "aria-pressed",
        String(button.dataset.filter === historyFilter),
      );
    }
    $("historyRows").start = start + 1;
    renderDeployRows($("historyRows"), slice, historyFilter === "active", true);
    $("historyMessage").hidden = !message;
    $("historyMessage").textContent = message;
    document.querySelector(".historyFoot").hidden = !items.length;
    $("historyRange").textContent = items.length
      ? start + 1 + "–" + end + " dari " + items.length
      : "";
    $("historyPrev").disabled = pageIndex === 0;
    $("historyNext").disabled = pageIndex >= pages - 1;
    $("historyPage").textContent = pageIndex + 1 + " / " + pages;
    document.querySelector(".historyPager").hidden = pages === 1;
  }
  function drawDeployments(data) {
    activityData = data;
    if (Number.isFinite(data.serverTime))
      serverOffset = data.serverTime * 1000 - Date.now();
    const active = Array.isArray(data.deployments) ? data.deployments : null;
    $("deployDemo").hidden = $("historyDemo").hidden = !demo;
    $("deployCount").hidden = !active;
    $("deployCount").textContent = active ? String(active.length) : "";
    renderPage();
    const { items, message } = selectDeployments(activeOnly ? "active" : "all");
    const preview = items.slice(0, 3);
    const snapshot = JSON.stringify([activeOnly, preview, message]);
    if (deploySnapshot === snapshot) return;
    deploySnapshot = snapshot;
    $("deployMessage").textContent = message;
    $("deployMessage").hidden = !message;
    const list = $("deployList");
    list.hidden = !!message;
    list.setAttribute(
      "aria-label",
      activeOnly ? "Deploy aktif" : "Aktivitas deploy terbaru",
    );
    renderDeployRows(list, preview, activeOnly);
    refreshActivityTimes();
  }
  deployViews.forEach((button) =>
    button.addEventListener("click", () => {
      activeOnly = button.id === "activeDeploy";
      for (const view of deployViews)
        view.setAttribute("aria-pressed", String(view === button));
      drawDeployments(activityData);
    }),
  );
  historyFilters.forEach((button) =>
    button.addEventListener("click", () => {
      historyFilter = button.dataset.filter;
      pageIndex = 0;
      renderPage(true);
    }),
  );
  $("historyPrev").onclick = () => {
    pageIndex--;
    renderPage(true);
  };
  $("historyNext").onclick = () => {
    pageIndex++;
    renderPage(true);
  };
  function openHistory(filter) {
    pageIndex = 0;
    historyFilter = filter;
    pageSnapshot = null;
    historyView.showModal();
    renderPage(true);
  }
  $("deployAll").onclick = () => {
    const filter = activeOnly ? "active" : "all";
    try {
      history.pushState({ deployHistory: filter }, "");
      historyEntry = true;
    } catch {
      historyEntry = false;
    }
    openHistory(filter);
  };
  function leaveHistory() {
    if (historyEntry && history.state?.deployHistory) history.back();
    else historyView.close();
  }
  $("historyBack").onclick = leaveHistory;
  historyView.addEventListener("cancel", (event) => {
    event.preventDefault();
    leaveHistory();
  });
  historyView.addEventListener("close", () => {
    $("historyRows").replaceChildren();
    $("deployAll").focus({ preventScroll: true });
  });
  window.addEventListener("popstate", (event) => {
    const filter = event.state?.deployHistory;
    if (
      filter &&
      !historyView.open &&
      historyFilters.some((button) => button.dataset.filter === filter)
    ) {
      historyEntry = true;
      openHistory(filter);
    } else if (!filter && historyView.open) {
      historyEntry = false;
      historyView.close();
    }
  });
  setInterval(refreshActivityTimes, 15000);
  document.addEventListener("visibilitychange", refreshActivityTimes);
  function applySystem(data = {}, error = "") {
    drawDeployments(data);
    $("cpuLoad").textContent = Number.isFinite(data.cpu)
      ? Math.round(data.cpu) + "%"
      : "—";
    $("ramLoad").textContent = pair(data.memory, data.ram, 1024);
    $("cpuTemp").textContent = Number.isFinite(data.temperature)
      ? sensor(data.temperature)
      : "—";
    const measured = Number.isFinite(data.power) ? data.power : null;
    const wall = Number.isFinite(data.powerWall) ? data.powerWall : null;
    const watt = wall ?? measured;
    const fmtW = (value) => value.toFixed(1).replace(".", ",") + " W";
    const powerLabels = {
      platform: "Total platform (RAPL psys)",
      "cpu+dram": "CPU + DRAM (RAPL)",
      cpu: "Paket CPU (RAPL)",
      sensor: "Sensor board",
      battery: "Baterai",
    };
    $("powerValue").textContent = watt === null ? "—" : fmtW(watt);
    $("powerCost").textContent =
      watt === null
        ? ""
        : "±Rp " +
          Math.round((watt / 1000) * 24 * 1444.7).toLocaleString("id-ID") +
          "/hari";
    $("powerSource").textContent =
      measured === null
        ? "Sensor tidak tersedia"
        : wall === null
          ? "Terukur · " + (powerLabels[data.powerSource] || "Sensor")
          : "Estimasi dinding · terukur " +
            fmtW(measured) +
            (data.powerBase ? " + base " + fmtW(data.powerBase) : "") +
            " ÷ efisiensi " +
            Math.round((data.powerEfficiency || 1) * 100) +
            "%";
    const parts = Object.entries(data.powerParts || {})
      .map(([name, value]) => name + " " + fmtW(Number(value)))
      .join(" · ");
    $("powerStrip").title =
      (wall === null ? "Daya terukur" : "Estimasi daya dinding dari sensor") +
      (parts ? " (" + parts + ")" : "") +
      ". Kalibrasi dengan watt meter untuk angka pasti. Biaya memakai tarif R-1 1300/2200 VA Rp1.444,70/kWh.";
    showUptime(data.uptime);
    diskError = error || data.diskError || "";
    drives = data.disks || [];
    volumes = drives.flatMap((d) =>
      d.volumes.map((v) =>
        v.path === "/"
          ? { ...v, name: "HOME", desc: "Penyimpanan utama" }
          : { ...v, desc: [d.type, v.fs].filter(Boolean).join(" · ") },
      ),
    );
    const names = new Set(),
      duplicates = new Set();
    for (const v of volumes) {
      if (names.has(v.name)) duplicates.add(v.name);
      names.add(v.name);
    }
    for (const v of volumes)
      if (duplicates.has(v.name) && v.path !== "/") v.desc = v.path;
    volumes.sort((a, b) => Number(b.path === "/") - Number(a.path === "/"));
    if (!diskError && !volumes.some((v) => v.id === currentVolume))
      currentVolume = volumes[0]?.id || "";
    drawStorage();
    if (
      !fm.hidden &&
      openedVolume &&
      !openedVolume.index &&
      !openedVolume.extra &&
      !volumes.some(
        (v) => v.id === openedVolume.id && v.mountId === openedVolume.mountId,
      )
    )
      unavailable();
    if (!fm.hidden && !diskError) drawPlaces();
    renderManager();
  }
  const fm = $("fm"),
    fmRows = $("fmRows"),
    fmSearch = $("fmSearch");
  const fileDate = new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  const fileOrder = new Intl.Collator("id", {
    numeric: true,
    sensitivity: "base",
  });
  let openedVolume = null,
    folderParts = [],
    entries = [],
    pageInfo = null,
    searchTimer,
    previewItem = null,
    descending = false,
    request = null,
    blobLink = "",
    fileState = "",
    visit = "",
    depth = 0;
  const rawIcons = {
    list: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 6h1m4 0h11M4 12h1m4 0h11M4 18h1m4 0h11"/></svg>',
    tiles:
      '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z"/></svg>',
    lock: '<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 10h12a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Zm1 0V7a5 5 0 0 1 10 0v3m-5 5v2"/></svg>',
    folder:
      '<svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true"><path fill="#C57B28" d="M2 7Q2 4 5 4H12L16 8H27Q30 8 30 11V24Q30 27 27 27H5Q2 27 2 24Z"/><rect x="3.5" y="9" width="25" height="11" rx="1.5" fill="#ffedba"/><rect x="2" y="11" width="28" height="16" rx="2.5" fill="#efa741"/></svg>',
    file: '<svg width="31" height="31" viewBox="0 0 24 24" fill="none" stroke="#657e9b" stroke-width="1.5" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true"><path d="M5 2h9l5 5v15H5zM14 2v6h5M8 12h8m-8 4h6"/></svg>',
    next: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true"><path d="M9 6l6 6-6 6"/></svg>',
    download:
      '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true"><path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4"/></svg>',
    sort: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true"><path d="M3 6h10M3 12h7M3 18h4M17 5v14m-4-4 4 4 4-4"/></svg>',
    reverse:
      '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true"><path d="M3 6h4M3 12h7M3 18h10M17 19V5m-4 4 4-4 4 4"/></svg>',
  };
  function element(tag, style, content) {
    const el = document.createElement(tag);
    if (style) el.className = style;
    if (content !== undefined) el.textContent = content;
    return el;
  }
  function fileIcon(key) {
    const template = document.createElement("template");
    template.innerHTML = rawIcons[key];
    return template.content;
  }
  let clip = null;
  function refreshFmActions() {
    const paste = $("fmPaste");
    if (paste)
      paste.disabled = demo || !clip || !openedVolume || openedVolume.index;
    const upload = $("fmUpload");
    if (upload)
      upload.disabled = demo || !openedVolume || openedVolume.index;
  }
  function fileUrl(kind, parts) {
    return (
      "/_core/files" +
      (kind === "files" ? "" : "/" + kind) +
      "?" +
      new URLSearchParams({
        volume: openedVolume.id,
        path: parts.join("/"),
        browse: "1",
      })
    );
  }
  function startRequest() {
    clearTimeout(searchTimer);
    if (request) request.abort();
    request = new AbortController();
    if (blobLink) {
      URL.revokeObjectURL(blobLink);
      blobLink = "";
    }
    return request;
  }
  async function getJson(url, ctrl) {
    const timer = setTimeout(() => ctrl.abort("timeout"), 12000);
    try {
      const res = await fetch(url, {
        cache: "no-store",
        mode: "same-origin",
        signal: ctrl.signal,
      });
      if (res.status === 403)
        throw new Error(
          "Folder tidak diizinkan. Periksa opsi -files di server.",
        );
      const data = await res.json();
      if (!res.ok)
        throw new Error(data.error || "Tidak dapat membuka lokasi ini.");
      return data;
    } finally {
      clearTimeout(timer);
    }
  }
  function message(text, status = "") {
    fmRows.replaceChildren(element("div", "fmMessage", text));
    $("fmCount").textContent = status;
  }
  function failure(ctrl, e) {
    if (ctrl !== request || fm.hidden) return;
    fileState = "error";
    message(
      ctrl.signal.aborted
        ? "Server belum merespons. Ketuk muat ulang."
        : e instanceof TypeError || e instanceof SyntaxError
          ? "Gagal menghubungi server."
          : e.message,
      "Gagal memuat",
    );
  }
  function displayRows() {
    if (fileState !== "ready") return;
    const term = fmSearch.value.trim().toLocaleLowerCase("id");
    const items = pageInfo ? entries : entries.filter((e) =>
      e.name.toLocaleLowerCase("id").includes(term),
    );
    if (!pageInfo) items.sort(
      (a, b) =>
        Number(!!a.locked) - Number(!!b.locked) ||
        Number(b.target === "root" || b.base === "/HOME") -
          Number(a.target === "root" || a.base === "/HOME") ||
        Number(b.folder) - Number(a.folder) ||
        (descending ? -1 : 1) * fileOrder.compare(a.name, b.name),
    );
    const total = items.length;
    if (!total) {
      message(term ? "Tidak ada yang cocok." : "Folder ini kosong.", term ? "0 hasil" : "0 item");
      return;
    }
    const frag = document.createDocumentFragment();
    const pageButton = (label, cursor) => {
      const button = element("button", "fmLine", label);
      button.type = "button";
      button.onclick = () => readFolder(folderParts, cursor || "");
      frag.append(button);
    };
    if (pageInfo?.offset) pageButton("Sebelumnya", pageInfo.previous);
    const draw = (offset = 0) => {
      const limit = Math.min(offset + 150, total);
      for (const entry of items.slice(offset, limit)) {
        const row = element("button", "fmLine");
        row.type = "button";
        row.title = entry.name;
        const label = element("span", "fmFile");
        const meta = entry.locked
          ? ["Dilindungi"]
          : entry.folder
            ? entry.date
              ? []
              : ["Folder"]
            : [size(entry.bytes)];
        if (entry.date) meta.push(fileDate.format(entry.date));
        label.append(
          element("span", "fmName", entry.name),
          element("span", "fmSub", meta.join("  ·  ")),
        );
        row.append(entryArt(entry), label);
        if (!demo && !entry.locked && !entry.target && !openedVolume?.index) {
          for (const [text, move] of [
            ["Salin", false],
            ["Pindah", true],
          ]) {
            const act = element("span", "fmAct", text);
            act.setAttribute("role", "button");
            act.tabIndex = -1;
            act.onclick = (event) => {
              event.stopPropagation();
              clip = {
                volume: openedVolume.id,
                path: [...folderParts, entry.name].join("/"),
                move,
              };
              refreshFmActions();
            };
            row.append(act);
          }
        }
        row.append(fileIcon(entry.locked ? "lock" : "next"));
        row.disabled = !!entry.locked;
        row.onclick = () => visitEntry(entry);
        frag.append(row);
      }
      if (limit < total) {
        const next = element("button", "fmLine", "Tampilkan lainnya");
        next.onclick = () => {
          next.remove();
          draw(limit);
        };
        frag.append(next);
      } else if (pageInfo?.next) pageButton("Berikutnya", pageInfo.next);
      fmRows.append(frag);
    };
    fmRows.replaceChildren();
    draw();
    fmRows.scrollTop = 0;
    $("fmCount").textContent = pageInfo?.total > 1000
      ? (pageInfo.offset + 1) + "–" + (pageInfo.offset + total) + " dari " + pageInfo.total
      : pageInfo
      ? total + (term ? " hasil" : " item")
      : term
      ? total + " dari " + entries.length + " item"
      : total + " item";
  }
  function sampleFolder() {
    return folderParts.reduce(
      (dir, key) => dir[key],
      sample.examples[openedVolume.id],
    );
  }
  async function readFolder(parts, cursor = null) {
    pageInfo = null;
    const ctrl = startRequest();
    folderParts = parts;
    selectLocation(openedVolume, parts);
    entries = [];
    previewItem = null;
    fileState = "loading";
    if (cursor === null) fmSearch.value = "";
    fmSearch.disabled = false;
    $("fmSort").disabled = false;
    breadcrumbs();
    message("Membaca folder…");
    try {
      if (demo) {
        entries = openedVolume.index
          ? sample.demoIndex(parts)
          : Object.entries(sampleFolder()).map(([name, value]) => ({
              name,
              folder: typeof value === "object",
              bytes: new Blob([value]).size,
              date: Date.UTC(2026, 11, 18),
            }));
      } else {
        const paged = !openedVolume.index && parts.length > 0;
        const params = new URLSearchParams({
          order: descending ? "desc" : "asc",
          q: fmSearch.value.trim(),
          cursor: cursor || "",
        });
        const data = await getJson(fileUrl("files", parts) + (paged ? "&" + params : ""), ctrl);
        if (ctrl !== request || fm.hidden) return;
        entries = data.entries;
        if (paged) pageInfo = data;
        $("fmLocation").textContent =
          data.base +
          (!openedVolume.index && parts.length ? "/" + parts.join("/") : "");
      }
      fileState = "ready";
      displayRows();
    } catch (e) {
      failure(ctrl, e);
    }
  }
  async function readFile(item) {
    const ctrl = startRequest();
    fileState = "preview";
    pageInfo = null;
    entries = [];
    previewItem = item;
    fmSearch.disabled = true;
    $("fmSort").disabled = true;
    breadcrumbs();
    const panel = element("article", "fmPreview");
    panel.append(
      element("h3", "", item.name),
      element("span", "t", size(item.bytes)),
    );
    const url = demo
      ? URL.createObjectURL(
          new Blob([sampleFolder()[item.name]], { type: "text/plain" }),
        )
      : fileUrl("download", [...folderParts, item.name]);
    if (demo) blobLink = url;
    const action = element("a", "download", "Unduh berkas");
    action.prepend(fileIcon("download"));
    action.href = url;
    action.download = item.name;
    panel.append(action);
    fmRows.replaceChildren(panel);
    fmRows.scrollTop = 0;
    $("fmCount").textContent = "Detail berkas";
    if (
      item.bytes <= 131072 &&
      /\.(txt|md|csv|log|json|xml|yml|yaml|ini|srt|html|css|js|py)$/i.test(
        item.name,
      )
    ) {
      const pre = element("pre", "", "Memuat pratinjau…");
      panel.append(pre);
      try {
        const value = demo
          ? sampleFolder()[item.name]
          : (
              await getJson(
                fileUrl("preview", [...folderParts, item.name]),
                ctrl,
              )
            ).text;
        if (request === ctrl) pre.textContent = value || "Berkas kosong.";
      } catch {
        pre.textContent = "Pratinjau tidak tersedia.";
      }
    }
  }
  function recordNavigation(item = null) {
    const state = {
      fm: visit,
      target: openedVolume,
      parts: folderParts,
      item,
      depth: depth + 1,
    };
    try {
      history.pushState(state, "");
      depth++;
    } catch {}
  }
  function goFolder(parts) {
    readFolder(parts);
    recordNavigation();
  }
  function goFile(item) {
    readFile(item);
    recordNavigation(item);
  }
  function stopExplorer() {
    if (request) request.abort();
    request = null;
    if (blobLink) URL.revokeObjectURL(blobLink);
    blobLink = "";
    openedVolume = null;
    pageInfo = null;
    entries = [];
    folderParts = [];
    previewItem = null;
    fmRows.replaceChildren();
    depth = 0;
    visit = "";
    fm.hidden = true;
    togglePlaces(false);
    for (const el of dashboardNodes) el.inert = false;
    filesOrigin?.focus({ preventScroll: true });
    filesOrigin = null;
    document.title = homeTitle;
  }
  function closeExplorer() {
    const steps = depth;
    stopExplorer();
    if (steps) history.go(-steps);
  }
  function jumpTo(index) {
    const steps = folderParts.length - index + Number(Boolean(previewItem));
    if (steps > 0 && depth > steps) {
      history.go(-steps);
      return;
    }
    if (steps > 0) readFolder(folderParts.slice(0, index));
  }
  function upFolder() {
    if (!openedVolume) {
      closeExplorer();
      return;
    }
    if (depth > 1) {
      history.back();
      return;
    }
    if (previewItem) {
      readFolder(folderParts);
    } else if (folderParts.length) readFolder(folderParts.slice(0, -1));
    else {
      closeExplorer();
      return;
    }
    if (depth)
      try {
        history.replaceState(
          {
            fm: visit,
            target: openedVolume,
            parts: folderParts,
            item: null,
            depth,
          },
          "",
        );
      } catch {}
  }
  window.addEventListener("popstate", (e) => {
    if (fm.hidden) return;
    if (!openedVolume || e.state?.fm !== visit) {
      stopExplorer();
      return;
    }
    depth = e.state.depth;
    const t = e.state.target;
    const dest =
      t?.index || t?.extra
        ? t
        : volumes.find((v) => v.id === t?.id && v.mountId === t?.mountId);
    if (!dest) {
      unavailable();
      return;
    }
    selectLocation(dest, e.state.parts);
    folderParts = e.state.parts;
    if (e.state.item) readFile(e.state.item);
    else readFolder(folderParts);
  });
  function unavailable() {
    startRequest();
    fileState = "missing";
    pageInfo = null;
    entries = [];
    previewItem = null;
    openedVolume = null;
    $("fmTrail").replaceChildren();
    $("fmLocation").textContent = "";
    $("fmFree").textContent = "";
    fmSearch.value = "";
    fmSearch.disabled = true;
    $("fmSort").disabled = true;
    drawPlaces();
    message("Volume tidak tersedia. Pilih lokasi lain.");
  }
  const uploadInput = document.createElement("input");
  uploadInput.type = "file";
  uploadInput.multiple = true;
  uploadInput.hidden = true;
  document.body.append(uploadInput);
  uploadInput.onchange = async () => {
    const files = [...uploadInput.files];
    uploadInput.value = "";
    for (const file of files) {
      const form = new FormData();
      form.append("volume", openedVolume.id);
      form.append("path", folderParts.join("/"));
      form.append("file", file);
      try {
        const res = await fetch("/_core/files/upload", {
          method: "POST",
          body: form,
          cache: "no-store",
        });
        if (!res.ok) {
          const data = await res.json().catch(() => ({}));
          throw new Error(data.error || "Unggahan gagal.");
        }
      } catch (e) {
        message(e.message || "Unggahan gagal.", "Gagal");
        return;
      }
    }
    if (files.length) readFolder(folderParts, "");
  };
  $("fmUpload").onclick = () => {
    if (!demo && openedVolume && !openedVolume.index) uploadInput.click();
  };
  $("fmPaste").onclick = async () => {
    if (!clip || demo || !openedVolume || openedVolume.index) return;
    try {
      const res = await fetch(
        "/_core/files/" + (clip.move ? "move" : "copy"),
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          cache: "no-store",
          body: JSON.stringify({
            volume: clip.volume,
            path: clip.path,
            destVolume: openedVolume.id,
            destPath: folderParts.join("/"),
          }),
        },
      );
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || "Operasi gagal.");
    } catch (e) {
      message(e.message || "Operasi gagal.", "Gagal");
      return;
    }
    if (clip.move) clip = null;
    refreshFmActions();
    readFolder(folderParts, "");
  };
  $("fmRefresh").onclick = () => {
    if (!openedVolume) {
      closeExplorer();
      return;
    }
    if (previewItem) readFile(previewItem);
    else readFolder(folderParts, "");
  };
  $("fmSort").onclick = () => {
    descending = !descending;
    $("fmSort").replaceChildren(fileIcon(descending ? "reverse" : "sort"));
    $("fmSort").setAttribute(
      "aria-label",
      descending ? "Urutkan nama A ke Z" : "Urutkan nama Z ke A",
    );
    if (!demo && openedVolume && !openedVolume.index && folderParts.length)
      readFolder(folderParts, "");
    else displayRows();
  };
  fmSearch.oninput = () => {
    if (demo || !openedVolume || openedVolume.index || !folderParts.length) return displayRows();
    const ctrl = startRequest();
    searchTimer = setTimeout(() => {
      if (ctrl === request && !fm.hidden && openedVolume && !previewItem)
        readFolder(folderParts, "");
    }, 250);
  };
  $("fmClose").onclick = closeExplorer;
  $("fmUp").onclick = upFolder;
  document.addEventListener("keydown", (e) => {
    if (fm.hidden || e.key !== "Escape" || e.isComposing) return;
    if (fmSearch === document.activeElement && fmSearch.value) return;
    e.preventDefault();
    if (fm.classList.contains("sideOpen")) togglePlaces(false);
    else upFolder();
  });
  const rootIndex = { id: "@root", path: "/", name: "Root", index: true };
  function volumeParts() {
    if (openedVolume.index) return [];
    return openedVolume.path === "/"
      ? ["HOME"]
      : openedVolume.path.split("/").filter(Boolean);
  }
  function breadcrumbs() {
    const trail = $("fmTrail");
    trail.replaceChildren();
    const base = volumeParts();
    const names = ["Root", ...base, ...folderParts];
    names.forEach((name, index) => {
      if (index) trail.append(fileIcon("next"));
      const button = element("button", "crumb", name);
      button.type = "button";
      if (index === names.length - 1 && !previewItem)
        button.setAttribute("aria-current", "page");
      button.onclick = () => {
        if (index === names.length - 1 && !previewItem) return;
        if (openedVolume.index && index === 0) goTo(rootIndex, []);
        else if (index < base.length) goTo(rootIndex, base.slice(0, index));
        else jumpTo(index - base.length);
      };
      trail.append(button);
    });
    trail.scrollLeft = trail.scrollWidth;
  }
  function visitEntry(entry) {
    if (entry.locked) return;
    if (entry.target) {
      const target =
        volumes.find((v) => v.id === entry.target) ||
        (entry.target.startsWith("dir:")
          ? {
              id: entry.target,
              path: entry.base,
              name: entry.name,
              extra: true,
            }
          : null);
      if (!target) {
        unavailable();
        return;
      }
      goTo(target, []);
    } else if (entry.folder) goFolder([...folderParts, entry.name]);
    else goFile(entry);
  }
  function selectLocation(target, parts) {
    openedVolume = target;
    refreshFmActions();
    drawPlaces();
    $("fmMode").textContent = demo ? "Demo" : "Server";
    $("fmLocation").textContent = !target
      ? ""
      : target.index
        ? "/" + parts.join("/")
        : target.path === "/"
          ? target.folder || "/HOME"
          : target.path;
    if (target && !target.index && parts.length)
      $("fmLocation").textContent += "/" + parts.join("/");
  }
  function goTo(target, parts) {
    selectLocation(target, parts);
    readFolder(parts);
    recordNavigation();
  }
  const dashboardNodes = document.querySelectorAll(
    "#app > .tray, #app > .scr, #app > .pop",
  );
  const homeTitle = document.title;
  let filesOrigin = null;
  function openExplorer(target) {
    closeVolumes();
    closeList();
    op(false);
    visit = String(Date.now());
    depth = 0;
    filesOrigin = document.activeElement;
    for (const el of dashboardNodes) el.inert = true;
    fm.hidden = false;
    document.title = "Files · " + homeTitle;
    fm.focus({ preventScroll: true });
    if (!target) {
      selectLocation(null, []);
      unavailable();
      return;
    }
    goTo(target, []);
  }
  $("openStorage").onclick = () =>
    openExplorer(volumes.find((v) => v.id === currentVolume));
  document
    .querySelectorAll('[data-s="file"]')
    .forEach((el) =>
      el.addEventListener("click", () =>
        openExplorer(volumes.find((v) => v.path === "/")),
      ),
    );
  function setLayout(grid) {
    fmRows.classList.toggle("tiles", grid);
    $("fmLayout").replaceChildren(fileIcon(grid ? "list" : "tiles"));
    $("fmLayout").setAttribute(
      "aria-label",
      grid ? "Tampilan daftar" : "Tampilan kisi",
    );
    $("fmLayout").title = grid ? "Tampilan daftar" : "Tampilan kisi";
  }
  $("fmLayout").onclick = () => setLayout(!fmRows.classList.contains("tiles"));
  setLayout(true);
  const fileStyles = {
    dokumen: [
      "var(--docBack, #80502e)",
      "var(--docTop, #e3a467)",
      "var(--docBase, #b06531)",
      "M-7-9H3L8-4V9H-7ZM3-9V-4H8M-3 0H4M-3 4H2",
    ],
    galeri: [
      "#305b52",
      "#6daf98",
      "#317c70",
      "M-9-6Q-9-8-7-8H7Q9-8 9-6V6Q9 8 7 8H-7Q-9 8-9 6ZM-9 5L-3-1 1 3 4 0 9 5M4-4a1 1 0 1 1-2 0 1 1 0 1 1 2 0",
    ],
    media: [
      "#3c4879",
      "#8197db",
      "#5267ac",
      "M-6-7Q-6-10-3-8L8-1Q10 0 8 1L-3 8Q-6 10-6 7Z",
    ],
    musik: [
      "#723744",
      "#df8d8b",
      "#b75c67",
      "M-4 5V-6L7-9V3M-4 5a3.5 2.7 0 1 1-7 0 3.5 2.7 0 1 1 7 0M7 3a3.5 2.7 0 1 1-7 0 3.5 2.7 0 1 1 7 0",
    ],
    unduhan: [
      "var(--downloadBack, #805417)",
      "var(--downloadTop, #ecb657)",
      "var(--downloadBase, #cd8221)",
      "M0-9V4M-5-1l5 5 5-5M-8 5V8H8V5",
    ],
    home: [
      "var(--folderBack, #863d1d)",
      "var(--folderTop, #ed9457)",
      "var(--folderBase, #c15d29)",
      "M-10 0L0-9 10 0M-7-2V8H7V-2M-2 8V2H2V8",
    ],
    mnt: [
      "#425966",
      "#90a9b0",
      "#537582",
      "M-9 2l3-9H6L9 2V7H-9ZM-9 2H9M4 4.5H6",
    ],
    folder: [
      "var(--folderBack, #946032)",
      "var(--folderTop, #e6ac63)",
      "var(--folderBase, #cb8838)",
      "",
    ],
    file: ["#475365", "#97a6ba", "#5f7088", "M-6-7H6M-6-1H6M-6 5H1"],
    pdf: [
      "#93301f",
      "#e0654a",
      "#b23a26",
      "M-6-8H2L6-4V8H-6ZM2-8v4h4M-3 1h6M-3 4h6",
    ],
    arsip: [
      "#4d4436",
      "#b49b62",
      "#8a744a",
      "M-8-4H8V6H-8ZM-8-4l3-4h5l3 4M-3 1h6",
    ],
  };
  const fileAliases = {
    foto: "galeri",
    photos: "galeri",
    gallery: "galeri",
    documents: "dokumen",
    downloads: "unduhan",
    music: "musik",
    video: "media",
    usb: "mnt",
    videos: "media",
  };
  let artSequence = 0;
  function entryArt(entry) {
    const key = entry.name.toLowerCase();
    const ext = key.includes(".") ? key.split(".").pop() : "";
    const fileStyle = [
      "pdf",
      "jpg", "jpeg", "png", "gif", "webp", "bmp", "svg", "avif", "heic",
      "mp4", "mkv", "webm", "avi", "mov", "m4v",
      "mp3", "wav", "flac", "ogg", "m4a", "aac",
      "txt", "md", "log", "json", "xml", "csv", "yml", "yaml", "ini", "srt",
      "zip", "tar", "gz", "bz2", "xz", "7z", "rar",
    ].includes(ext)
      ? {
          jpg: "galeri", jpeg: "galeri", png: "galeri", gif: "galeri",
          webp: "galeri", bmp: "galeri", svg: "galeri", avif: "galeri",
          heic: "galeri",
          mp4: "media", mkv: "media", webm: "media", avi: "media",
          mov: "media", m4v: "media",
          mp3: "musik", wav: "musik", flac: "musik", ogg: "musik",
          m4a: "musik", aac: "musik",
          txt: "dokumen", md: "dokumen", log: "dokumen", json: "dokumen",
          xml: "dokumen", csv: "dokumen", yml: "dokumen", yaml: "dokumen",
          ini: "dokumen", srt: "dokumen",
          zip: "arsip", tar: "arsip", gz: "arsip", bz2: "arsip", xz: "arsip",
          "7z": "arsip", rar: "arsip",
        }[ext] || "pdf"
      : "file";
    const style = entry.folder
      ? Object.hasOwn(fileStyles, key)
        ? key
        : Object.hasOwn(fileAliases, key)
          ? fileAliases[key]
          : "folder"
      : fileStyle;
    const [edge, light, deep, glyph] = fileStyles[style];
    const id = "art" + ++artSequence;
    const template = document.createElement("template");
    const surface = entry.folder
      ? `<path fill="${edge}" d="M5 80V13Q5 5 13 5H36C40 5 41 6 44 9L50 16Q52 18 56 18H91Q99 18 99 26V80Z"/>
  <path d="M5 23V13Q5 5 13 5H36C40 5 41 6 44 9L50 16Q52 18 56 18H91Q99 18 99 26V32H5Z" fill="${deep}" opacity=".56"/>
  <path d="M12 27Q12 22 17 22H87Q92 22 92 27V41H12Z" fill="#fff9ef"/>
  <path d="M5 33Q5 27 12 27H92Q99 27 99 34V78Q99 86 91 86H13Q5 86 5 78Z" fill="${edge}"/>
  <path d="M5 33Q5 27 12 27H92Q99 27 99 34V77Q99 85 91 85H13Q5 85 5 77Z" fill="url(#${id})"/>
  <path d="M6 33Q6 28 12 28H92Q98 28 98 34" stroke="#fff" stroke-opacity=".32" fill="none"/>`
      : `<path d="M26 7H64L84 27V78q0 6-6 6H26q-6 0-6-6V13q0-6 6-6Z" fill="url(#${id})"/><path fill="white" opacity=".6" d="M64 7v15q0 5 5 5h15Z"/>`;
    template.innerHTML = `<svg class="fmArt" width="104" height="94" viewBox="0 0 104 94" preserveAspectRatio="xMidYMid meet" aria-hidden="true">
  <defs><linearGradient id="${id}" x1="0" y1="0" x2=".12" y2="1"><stop stop-color="${light}"/><stop offset="1" stop-color="${deep}"/></linearGradient>
  <radialGradient id="${id}s"><stop stop-color="${edge}" stop-opacity=".23"/><stop offset="1" stop-color="${edge}" stop-opacity="0"/></radialGradient></defs>
  <ellipse cx="52" cy="85" rx="${entry.folder ? 51 : 37}" ry="7" fill="url(#${id}s)"/>${surface}
  <g transform="${entry.folder ? "translate(52 56) scale(1.57)" : "translate(52 48) scale(1.1)"}"><path d="${glyph}" fill="none" stroke="#fffcf7" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.85"/></g></svg>`;
    return template.content;
  }
  const smallFiles = matchMedia("(max-width:719px)");
  const locationMarks = {
    home: "M3 10 12 3l9 7v10a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1Z",
    root: "M4 4h16a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1ZM4 13h16a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-5a1 1 0 0 1 1-1ZM7 7.5h1M7 16.5h1",
    disk: "M2 14l3-9h14l3 9v5a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1ZM2 14h20M6 17h2m3 0h1",
    usb: "M8 8V3h8v5M6 8h12v10q0 3-3 3H9q-3 0-3-3ZM10 12h4",
  };
  let placesVersion = "";
  function drawPlaces() {
    const active = openedVolume;
    const list = $("fmPlaces");
    const home = volumes.find((v) => v.path === "/");
    const other = volumes.filter((v) => v.path !== "/");
    const key = JSON.stringify(
      volumes.map((v) => [v.id, v.name, v.desc, v.mountId]),
    );
    if (key !== placesVersion) {
      placesVersion = key;
      function place(target, icon) {
        const button = element("button", "place");
        button.type = "button";
        button.dataset.volume = target.id;
        button.title = "Buka " + target.name;
        const mark = document.createElementNS(
          "http://www.w3.org/2000/svg",
          "svg",
        );
        mark.setAttribute("viewBox", "0 0 24 24");
        mark.setAttribute("aria-hidden", "true");
        mark.innerHTML =
          '<path fill="none" stroke="currentColor" stroke-linejoin="round" stroke-linecap="round" stroke-width="1.8" d="' +
          locationMarks[icon] +
          '"/>';
        button.append(mark, element("span", "", target.name));
        button.onclick = () => {
          const dest = target.index
            ? rootIndex
            : volumes.find((v) => v.id === target.id);
          togglePlaces(false);
          if (!dest) return;
          if (
            dest.id === openedVolume?.id &&
            !folderParts.length &&
            !previewItem
          ) {
            readFolder([]);
            return;
          }
          goTo(dest, []);
        };
        list.append(button);
      }
      list.replaceChildren(element("h3", "fmSection", "Lokasi"));
      if (home) place(home, "home");
      place(rootIndex, "root");
      if (other.length) list.append(element("h3", "fmSection", "Volume"));
      for (const v of other) place(v, /USB/i.test(v.desc) ? "usb" : "disk");
    }
    for (const b of list.querySelectorAll("button"))
      b.setAttribute("aria-current", String(b.dataset.volume === active?.id));
    const quota = volumes.find((v) => v.id === active?.id) || home;
    $("fmQuota").hidden = !quota?.total;
    if (quota?.total) {
      const pct = Math.min(
        100,
        Math.max(0, Math.round((quota.used * 100) / quota.total)),
      );
      $("fmVolume").textContent = quota.name;
      $("fmPercent").textContent = pct + "%";
      $("fmFill").style.width = pct + "%";
      $("fmFill").style.background =
        pct >= 90
          ? "var(--danger, #b23d23)"
          : pct >= 80
            ? "var(--warning, #c6761e)"
            : "var(--bar, #188360)";
      $("fmFree").textContent = size(quota.available) + " tersedia";
    }
  }
  function togglePlaces(on) {
    const show = smallFiles.matches && on;
    fm.classList.toggle("sideOpen", show);
    $("fmMenu").setAttribute("aria-expanded", String(show));
    fm.querySelector(".fmPane").inert = show;
    if (show)
      $("fmPlaces").querySelector("button")?.focus({ preventScroll: true });
    else if (
      smallFiles.matches &&
      !fm.hidden &&
      $("fmSide").contains(document.activeElement)
    )
      $("fmMenu").focus({ preventScroll: true });
  }
  $("fmMenu").onclick = () => togglePlaces(true);
  $("fmShade").onclick = () => togglePlaces(false);
  smallFiles.addEventListener("change", () => togglePlaces(false));

  document.addEventListener("keydown", (e) => {
    if (
      e.key !== "/" ||
      e.ctrlKey ||
      e.altKey ||
      e.metaKey ||
      e.target.matches("input,textarea") ||
      sm.open
    )
      return;
    if (fm.hidden || fmSearch.disabled) return;
    e.preventDefault();
    togglePlaces(false);
    fmSearch.focus();
  });
  const sm = $("sm"),
    smRows = $("smRows");
  let showingDrives = false,
    managerState = "";
  function managerArt(type) {
    const usb = type.includes("USB");
    const ssd = type.includes("SSD");
    const art =
      '<svg class="smArt" aria-hidden="true" viewBox="0 0 64 56">' +
      (usb
        ? '<path fill="var(--hardwareSide, #c5b9a8)" d="M21 3H43V23H21z"/><path fill="var(--hardwareBase, #635b51)" d="M25 8H30V14H25ZM34 8H39V14H34Z"/><rect x="16" y="19" width="32" height="34" rx="5" fill="var(--hardwareBase, #534b44)"/><rect x="16" y="17" width="32" height="31" rx="5" fill="var(--hardwareLogo, #c96121)"/><path d="M21 20H43" stroke="var(--hardwareLed, #f7ad74)" stroke-width="2"/><rect x="27" y="38" width="10" height="4" rx="2" fill="var(--hardwareLight, #fff2d9)"/>'
        : '<path d="M9 10Q10 6 15 6H49Q54 6 55 10L62 37V46Q62 51 57 51H7Q2 51 2 46V37Z" fill="var(--hardwareEdge, #82796d)"/><path d="M10 9Q11 5 15 5H49Q53 5 54 9L62 36H2Z" fill="var(--hardwareTop, #d6cabc)"/><path d="M13 9H51L57 31H7Z" fill="var(--hardwareLight, #ede6dc)"/><rect x="2" y="33" width="60" height="16" rx="5" fill="var(--hardwareSide, #bcb09f)"/><rect x="5" y="35" width="54" height="11" rx="3" fill="var(--hardwareBase, #473f38)"/><path stroke="var(--hardwareSide, #958b7b)" stroke-width="1.5" d="M10 38v5m4-5v5m4-5v5m4-5v5m4-5v5"/><rect x="47" y="39" width="8" height="3" rx="1" fill="#6fe2b4"/><path fill="' +
          (ssd
            ? "var(--hardwareLogo, #8e674a)"
            : "var(--hardwareLogo, #ae511b)") +
          '" d="M24 14H40L42 24H22Z"/><path stroke="var(--hardwareLight, #fff6e9)" stroke-width="1.5" d="M28 17l-1 4m5-4v4m4-4 1 4"/>') +
      "</svg>";
    const template = document.createElement("template");
    template.innerHTML = art;
    return template.content;
  }
  function renderManager(force = false) {
    if (!sm.open) return;
    const key = JSON.stringify([drives, diskError, showingDrives]);
    if (!force && key === managerState) return;
    managerState = key;
    const at = smRows.scrollTop;
    const focus = document.activeElement?.dataset.partition;
    const frag = document.createDocumentFragment();
    let count = 0;
    function card(d, v) {
      const primary = v?.path === "/",
        boot = ["/boot", "/efi", "/boot/efi"].includes(v?.path);
      const volume =
        v && !boot
          ? volumes.find(
              (x) =>
                x.path === v.path ||
                (x.path === "/" && v.path === (x.folder || "/HOME")),
            )
          : null;
      const canOpen = volume && (!primary || !volume.separate);
      const driveMatch = v
        ? null
        : (d.partitions || [])
            .map((p) => {
              if (["/boot", "/efi", "/boot/efi"].includes(p?.path)) return null;
              const vol = volumes.find(
                (x) =>
                  x.path === p.path ||
                  (x.path === "/" && p.path === (x.folder || "/HOME")),
              );
              return vol ? { partition: p, volume: vol } : null;
            })
            .find(Boolean);
      const openable = canOpen ? volume : driveMatch?.volume || null;
      const openPath = canOpen ? v.path : driveMatch?.partition?.path || "";
      const node = element(openable ? "button" : "article", "smCard");
      const line = element("div", "smLine"),
        txt = element("div", "smText"),
        label = element("div", "smLabel");
      const title = v ? v.name || v.device : d.model || d.name;
      label.append(element("strong", "", title));
      const badge =
        primary || boot
          ? "OS"
          : v && v.path === "/HOME"
            ? "HOME"
            : d.type.includes("USB")
              ? "USB"
              : null;
      if (badge && title !== badge)
        label.append(element("span", "smBadge", badge));
      txt.append(label);
      if (v) {
        txt.append(
          element(
            "div",
            "smSub",
            [v.device, v.fs?.toUpperCase(), d.type].filter(Boolean).join(" · "),
          ),
          element("div", "smPath", v.path),
        );
      } else {
        txt.append(
          element(
            "div",
            "smSub",
            [
              d.model ? d.name : "",
              d.medium,
              d.serial,
              d.type !== title ? d.type : "",
              d.size ? size(d.size) : "",
            ]
              .filter(Boolean)
              .join(" · "),
          ),
        );
        const n = (d.partitions || d.volumes).length;
        txt.append(
          element("div", "smPath", n ? n + " volume aktif" : "Belum terpasang"),
        );
      }
      line.append(managerArt(d.type), txt);
      if (openable) {
        node.type = "button";
        node.dataset.partition = openPath;
        node.onclick = () => {
          sm.close();
          openExplorer(openable);
        };
        line.append(fileIcon("next"));
      }
      node.append(line);
      if (v && v.total > 0) {
        const used = Math.max(0, Math.min(100, (v.used * 100) / v.total));
        const numbers = element("div", "smUsage");
        numbers.append(
          element("strong", "", size(v.available) + " tersedia"),
          element("span", "", "Total " + size(v.total)),
        );
        const bar = element("div", "smTrack"),
          fill = element("span");
        bar.setAttribute("role", "meter");
        bar.setAttribute("aria-label", "Terpakai di " + title);
        bar.setAttribute("aria-valuenow", String(Math.round(used)));
        bar.setAttribute("aria-valuemin", "0");
        bar.setAttribute("aria-valuemax", "100");
        fill.style.width = used + "%";
        if (used >= 80)
          fill.style.background =
            used >= 90 ? "var(--danger, #b6462b)" : "var(--warning, #c8781d)";
        bar.append(fill);
        node.append(numbers, bar);
      } else if (!v) {
        const details = element("div", "smDetails");
        const state =
          d.health === true
            ? "Sehat"
            : d.health === false
              ? "Perlu diperiksa"
              : "Tidak tersedia";
        details.append(
          element("span", "", "SMART · " + state),
          element(
            "span",
            "",
            Number.isFinite(d.temperature) ? sensor(d.temperature) : "Suhu —",
          ),
        );
        node.append(details);
      }
      frag.append(node);
      count++;
    }
    drives.forEach((d) => {
      if (showingDrives) {
        if (!d.virtual) card(d, null);
      } else if (!d.hardware)
        for (const v of d.partitions || d.volumes) card(d, v);
    });
    if (!count)
      frag.append(
        element(
          "div",
          "smEmpty",
          diskError ||
            (showingDrives
              ? "Informasi drive belum tersedia."
              : "Belum ada volume aktif."),
        ),
      );
    smRows.replaceChildren(frag);
    if (focus)
      Array.from(smRows.children)
        .find((n) => n.dataset.partition === focus)
        ?.focus({ preventScroll: true });
    smRows.scrollTop = force ? 0 : at;
    $("smMeta").textContent =
      (demo ? "Demo · " : "") + count + (showingDrives ? " drive" : " volume");
  }
  function chooseTab(drive) {
    showingDrives = drive;
    for (const tab of [$("smStorage"), $("smDrive")]) {
      const selected = tab.id === (drive ? "smDrive" : "smStorage");
      tab.setAttribute("aria-selected", String(selected));
      tab.tabIndex = selected ? 0 : -1;
      if (selected) smRows.setAttribute("aria-labelledby", tab.id);
    }
    $("smNote").hidden = true;
    renderManager(true);
  }
  function showManager() {
    closeVolumes();
    closeList();
    op(false);
    sm.showModal();
    chooseTab(false);
  }
  $("settingsStorage").onclick = showManager;
  $("smStorage").onclick = () => chooseTab(false);
  $("smDrive").onclick = () => chooseTab(true);
  $("smClose").onclick = () => sm.close();
  sm.querySelector('[role="tablist"]').onkeydown = (e) => {
    if (["ArrowRight", "ArrowLeft", "Home", "End"].includes(e.key)) {
      e.preventDefault();
      chooseTab(e.key === "End" || (e.key !== "Home" && !showingDrives));
      $(showingDrives ? "smDrive" : "smStorage").focus();
    }
  };
  sm.addEventListener("click", (e) => {
    if (e.target === sm) {
      const b = sm.getBoundingClientRect();
      if (
        e.clientX < b.left ||
        e.clientX > b.right ||
        e.clientY < b.top ||
        e.clientY > b.bottom
      )
        sm.close();
    }
  });
  for (const id of ["smMerge", "smCreate"])
    $(id).onclick = () => {
      const note = $("smNote");
      note.hidden = note.dataset.action === id && !note.hidden;
      note.dataset.action = id;
      note.textContent =
        id === "smMerge"
          ? "Penggabungan storage dikunci. Semua volume tetap terpisah."
          : "Pembuatan storage dikunci. Panel ini hanya membaca informasi disk.";
    };
  document
    .querySelectorAll('[data-s="storage"]')
    .forEach((el) => el.addEventListener("click", showManager));

  for (const link of document.querySelectorAll(
    '[data-s]:not([data-s="file"]):not([data-s="storage"])',
  )) {
    link.addEventListener("click", (event) => {
      event.stopPropagation();
      op(false);
      window.dispatchEvent(
        new CustomEvent("module", { detail: link.dataset.s }),
      );
    });
  }
  function relativeTime(at) {
    const minutes = Math.max(0, Math.floor((Date.now() - at * 1000) / 60000));
    return minutes < 1
      ? "Baru saja"
      : minutes < 60
        ? minutes + " menit lalu"
        : minutes < 1440
          ? Math.floor(minutes / 60) + " jam lalu"
          : minutes < 10080
            ? Math.floor(minutes / 1440) + " hari lalu"
            : new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" }).format(at * 1000);
  }
  function drawNotifications(rows) {
    const list = $("popList");
    list.replaceChildren();
    const badge = $("bbBadge");
    badge.hidden = !rows.length;
    badge.textContent = rows.length > 9 ? "9+" : String(rows.length);
    $("popCount").textContent = rows.length ? rows.length + " terbaru" : "";
    if (!rows.length) {
      const empty = document.createElement("p");
      empty.className = "popEmpty";
      empty.textContent = "Tidak ada notifikasi.";
      list.append(empty);
      return;
    }
    for (const row of rows.slice(0, 8)) {
      const item = document.createElement("div");
      item.className = "popItem";
      const dot = document.createElement("span");
      dot.className = "popDot";
      const body = document.createElement("div");
      const action = document.createElement("strong");
      action.textContent = row.action || "Aktivitas";
      const name = document.createElement("span");
      name.textContent = row.name || "";
      body.append(action, name);
      const time = document.createElement("time");
      time.textContent = row.at ? relativeTime(row.at) : "";
      item.append(dot, body, time);
      list.append(item);
    }
  }
  async function loadNotifications() {
    if (demo) {
      const now = Math.floor(Date.now() / 1000);
      drawNotifications([
        { action: "Terpasang", name: "layarrumah", at: now - 300 },
        { action: "Backup selesai", name: "nextcloud", at: now - 3600 },
        { action: "Periksa jurnal instalasi", name: "aria2", at: now - 86400 },
      ]);
      return;
    }
    try {
      const r = await fetch("/_core/notifications");
      if (!r.ok) throw Error(r.status);
      drawNotifications(await r.json());
    } catch {
      const list = $("popList");
      list.replaceChildren();
      const empty = document.createElement("p");
      empty.className = "popEmpty";
      empty.textContent = "Notifikasi tidak dapat dimuat.";
      list.append(empty);
    }
  }
  bb.addEventListener("click", () => {
    if (!pop.hidden) loadNotifications();
  });
  loadNotifications();
  if (demo) {
    sample.preview(applyPorts);
    setInterval(() => sample.preview(applyPorts), 5000);
    applySystem(sample.sampleSystem);
  }
  return { receive, applySystem };
}
