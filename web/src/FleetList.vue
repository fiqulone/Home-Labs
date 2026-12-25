<script setup lang="ts">
import Choice from "./Choice.vue";
import { computed, ref, onMounted, onUnmounted } from "vue";
import { request } from "./service";
type Unit = {
  id: string;
  name: string;
  state?: string;
  status?: string;
  image?: string;
  managed?: boolean;
  recoverable?: boolean;
  project?: string;
  service?: string;
  ports?: number[];
  created?: number;
};
type Sample = { cpu?: number; ram?: number; used: number; system: number };
const props = defineProps<{
  items: Unit[];
  reports: Record<string, { status: string }>;
  logos: Record<string, string>;
}>();
const emit = defineEmits<{ select: [item: Unit]; refresh: [items: Unit[]] }>();
const apps = ref<Record<string, string>>({}),
  query = ref(""),
  order = ref("Urutan"),
  tab = ref("Semua"),
  samples = ref<Record<string, Sample>>({}),
  warning = ref("");
const owner = (x: Unit) =>
  apps.value[(x.project || "").replace(/^homelabs-/, "")];
function label(x: Unit) {
  if (!x.managed) return x.name;
  if (x.service === "app") return owner(x) || x.name;
  const repo = x.image?.split("@")[0].split("/").pop()?.split(":")[0];
  return (
    (
      {
        postgres: "PostgreSQL",
        redis: "Redis",
        mysql: "MySQL",
        mariadb: "MariaDB",
        mongo: "MongoDB",
      } as Record<string, string>
    )[repo || ""] ||
    x.service ||
    x.name
  );
}
function status(x: Unit) {
  if (x.state === "running" && x.status?.includes("(unhealthy)")) return "Tidak sehat";
  if (x.state === "running" && x.status?.includes("(health: starting)")) return "Memeriksa kesehatan";
  return (
    (
      {
        running: "Berjalan",
        created: "Dibuat",
        paused: "Dijeda",
        restarting: "Memulai ulang",
        exited: "Berhenti",
        dead: "Gagal",
        removing: "Dihapus",
      } as Record<string, string>
    )[x.state || ""] ||
    x.state ||
    "Tidak diketahui"
  );
}
function match(x: Unit, t: string) {
  return (
    t === "Semua" ||
    status(x) === t ||
    (t === "Update" && props.reports[x.id]?.status === "Update")
  );
}
const tabs = computed(() => [
  ...new Set([
    "Semua",
    "Update",
    "Berjalan",
    "Berhenti",
    ...props.items.map(status),
  ]),
]);
const rows = computed(() => {
  const hits = props.items.filter(
    (x) =>
      match(x, tab.value) &&
      [x.name, label(x), x.image, owner(x), x.ports?.join(" ")]
        .join(" ")
        .toLowerCase()
        .includes(query.value.trim().toLowerCase()),
  );
  return hits.sort((a, b) => {
    const av = samples.value[a.id],
      bv = samples.value[b.id];
    switch (order.value) {
      case "CPU":
        return (bv?.cpu ?? -1) - (av?.cpu ?? -1);
      case "RAM":
        return (bv?.ram ?? -1) - (av?.ram ?? -1);
      case "Terbaru":
        return (b.created || 0) - (a.created || 0);
      case "A–Z":
        return label(a).localeCompare(label(b));
      case "Z–A":
        return label(b).localeCompare(label(a));
      default:
        return (
          (a.project || a.name).localeCompare(b.project || b.name) ||
          Number(b.service === "app") - Number(a.service === "app")
        );
    }
  });
});
let ended = false,
  timer: number;
async function sample() {
  if (ended) return;
  if (!document.hidden) {
    try {
      const units: Unit[] = await request("containers");
      if (ended) return;
      emit("refresh", units);
      warning.value = "";
      const next: Record<string, Sample> = {};
      const queue = units.filter((x) => x.managed && x.state === "running");
      async function worker() {
        while (!ended && queue.length) {
          const x = queue.shift()!;
          try {
            const s = await request("containers/" + x.id + "/stats");
            const last = samples.value[x.id],
              used = s.cpu?.cpu_usage?.total_usage,
              system = s.cpu?.system_cpu_usage;
            const cores =
              s.cpu?.online_cpus || s.cpu?.cpu_usage?.percpu_usage?.length || 1;
            const cpu =
              Number.isFinite(s.cpuPercent) ? s.cpuPercent : last && system > last.system && used >= last.used
                ? (100 * cores * (used - last.used)) / (system - last.system)
                : undefined;
            next[x.id] = { used, system, cpu, ram: s.memory?.usage };
          } catch {}
        }
      }
      await Promise.all([worker(), worker(), worker()]);
      if (!ended) samples.value = next;
    } catch {
      warning.value = props.items.length
        ? "Koneksi Docker terputus. Data terakhir ditampilkan."
        : "Docker Engine tidak tersedia. Daftar container belum dapat dimuat; panel mencoba lagi otomatis.";
    }
  }
  if (!ended) timer = window.setTimeout(sample, 5000);
}
onMounted(() => {
  request("apps")
    .then(
      (data: { id: string; name: string }[]) =>
        (apps.value = Object.fromEntries(data.map((x) => [x.id, x.name]))),
    )
    .catch(() => {});
  sample();
});
onUnmounted(() => {
  ended = true;
  clearTimeout(timer);
});
</script>
<template>
  <section class="fleet39">
    <div class="lookup38">
      <label
        ><svg viewBox="0 0 24 24">
          <circle cx="10" cy="10" r="7" />
          <path d="m15 15 6 6" /></svg
        ><input
          type="search"
          placeholder="Cari container"
          aria-label="Cari container"
          v-model="query"
      /></label>
      <Choice compact label="Urutan container" v-model="order" :options="['Urutan','A–Z','Z–A','CPU','RAM','Terbaru']" />
    </div>
    <div class="categories">
      <button
        v-for="t in tabs"
        :key="t"
        :aria-pressed="t === tab"
        @click="tab = t"
      >
        {{ t }} ‌ {{ items.filter((x) => match(x, t)).length }}
      </button>
    </div>
    <p role="status" v-if="warning">{{ warning }}</p>
    <button
      class="entry"
      v-for="x in rows"
      :key="x.id"
      @click="emit('select', x)"
    >
      <img v-if="logos[label(x)]" :src="logos[label(x)]" alt="" /><span
        v-else
        class="symbol"
        >⬡</span
      >
      <span class="label"
        >{{ label(x) }}
        <small>{{
          [
            x.service !== "app" ? owner(x) : "",
            x.ports?.length ? "Port " + [...new Set(x.ports)].join(", ") : "",
            x.image?.split("@")[0],
          ]
            .filter(Boolean)
            .join(" · ")
        }}</small>
        <small v-if="samples[x.id]" class="meters"
          ><span>CPU {{ samples[x.id].cpu == null ? "Mengukur…" : samples[x.id].cpu?.toFixed(1) + "%" }}</span
          ><span
            >RAM
            {{
              samples[x.id].ram == null
                ? "—"
                : Math.round(samples[x.id].ram! / 1048576) + " MiB"
            }}</span
          ></small
        >
        <small v-if="reports[x.id]?.status === 'Update'" class="change38"
          >↑ Update</small
        >
        <small v-if="x.recoverable && !x.managed">Perlu dibuat ulang</small>
        <small v-else-if="!x.managed">Hanya baca</small>
      </span>
      <span :class="['run39', { online: x.state === 'running' }]"
        >● ‌ {{ status(x) }}</span
      ><span class="more39">⋮</span>
    </button>
    <p v-if="!rows.length && !warning">Tidak ada container yang sesuai.</p>
  </section>
</template>
