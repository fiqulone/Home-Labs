<script setup lang="ts">
import { showLogin } from "./session";
import { onMounted, onUnmounted, ref, computed } from "vue";
import "./dashboard.css";
import { mountDashboard } from "./controls";
import Modules from "./Modules.vue";
import TopBar from "./components/TopBar.vue";
import Resources from "./components/Resources.vue";
import Management from "./components/Management.vue";
import Activity from "./components/Activity.vue";
import HistoryPanel from "./components/HistoryPanel.vue";
import StoragePanel from "./components/StoragePanel.vue";
import FilesPanel from "./components/FilesPanel.vue";

const now = ref(new Date());
const prefs = ref({ zone: "Asia/Jakarta", clock: "24 jam" });
const fmt = computed(
  () =>
    new Intl.DateTimeFormat("en-GB", {
      timeZone: prefs.value.zone,
      hour: "2-digit",
      minute: "2-digit",
      hour12: prefs.value.clock === "12 jam",
    }),
);
const apply = (e: Event) => {
  prefs.value = (e as CustomEvent).detail;
};
let last = 0;
function touch(e: Event) {
  if (!e.isTrusted || Date.now() - last < 30000) return;
  last = Date.now();
  fetch("/_core/session", { headers: { "X-Home-Labs-Activity": "1" } })
    .then((r) => {
      if (r.status === 401) showLogin();
    })
    .catch(() => {});
}
const interactions = ["pointerdown", "keydown", "wheel", "touchstart"];
onUnmounted(() => {
  window.removeEventListener("hl-preferences", apply);
  interactions.forEach((k) => window.removeEventListener(k, touch));
});

const greeting = computed(() => {
  const h = Number(
    now.value.toLocaleString("en-GB", {
      timeZone: prefs.value.zone,
      hour: "2-digit",
      hourCycle: "h23",
    }),
  );
  return h < 11 ? "pagi" : h < 15 ? "siang" : h < 18 ? "sore" : "malam";
});
let clock: ReturnType<typeof setTimeout>;
function tick() {
  clearTimeout(clock);
  now.value = new Date();
  clock = setTimeout(tick, 60000 - (Date.now() % 60000) + 50);
}
function shown() {
  if (!document.hidden) tick();
}
clock = setTimeout(tick, 60000 - (Date.now() % 60000) + 50);
document.addEventListener("visibilitychange", shown);
onUnmounted(() => {
  clearTimeout(clock);
  document.removeEventListener("visibilitychange", shown);
});
onMounted(async () => {
  const sample =
    import.meta.env.MODE === "demo" ? await import("./demo") : null;
  const panel = mountDashboard(sample);
  if (!sample) {
    window.addEventListener("hl-preferences", apply);
    interactions.forEach((k) =>
      window.addEventListener(k, touch, { passive: true }),
    );
    (await import("./events")).connect(panel);
    fetch("/_core/settings")
      .then((r) => r.json())
      .then((r) => {
        if (r.preferences)
          window.dispatchEvent(
            new CustomEvent("hl-preferences", { detail: r.preferences }),
          );
      })
      .catch(() => {});
  }
});
</script>
<template>
  <Modules /><TopBar />
  <main class="scr">
    <div class="hero">
      <div id="hi" class="hello">Selamat {{ greeting }}</div>
      <div id="clock" class="clock">{{ fmt.format(now) }}</div>
      <div id="date" class="date">
        {{
          now.toLocaleDateString("id-ID", {
            timeZone: prefs.zone,
            weekday: "long",
            day: "numeric",
            month: "long",
            year: "numeric",
          })
        }}
      </div>
    </div>
    <div class="dashboardBody">
      <Resources />
      <div class="launch"><Management /><Activity /></div>
    </div>
  </main>
  <HistoryPanel /><StoragePanel /><FilesPanel />
</template>
