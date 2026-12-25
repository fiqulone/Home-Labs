<script setup lang="ts">
import { ref, onUnmounted } from "vue";
import { request, remove } from "./service";
const props = defineProps<{ id: string; project: string; service: string }>();
const emit = defineEmits(["removed", "shell"]);
const info = ref(""),
  cpu = ref(1),
  ram = ref(256),
  capacity = ref<{
    allocatableCpu: number;
    allocatableRamMiB: number;
    revision: string;
  }>(),
  password = ref(""),
  code = ref("");
const install = "installations/" + props.project.replace(/^homelabs-/, "");
const base = "containers/" + props.id;
let stream: EventSource | undefined;
onUnmounted(() => stream?.close());
async function action(name: string) {
  stream?.close();
  info.value = "";
  try {
    if (name === "logs") {
      stream = new EventSource("/_core/" + base + "/logs/stream");
      stream.addEventListener("logs", (e) => {
        const x = JSON.parse(e.data);
        info.value = x.text || x.error || "Log kosong.";
      });
      stream.onerror = () => {
        stream?.close();
        info.value = "Aliran log terputus. Periksa Docker Engine lalu coba lagi.";
      };
    }
    if (name === "stats") {
      const data = await request(base + "/stats");
      info.value =
        "RAM " +
        (data.memoryAvailable ? Math.round(data.memory.usage / 1048576) + " MiB" : "—") +
        (Number.isFinite(data.cpuPercent) ? " · CPU " + data.cpuPercent.toFixed(1) + "%" : "") +
        " · CPU kumulatif " +
        (data.cpu.cpu_usage.total_usage / 1e9).toFixed(2) +
        " detik · PID " +
        (data.pidsAvailable ? data.pids.current : "—");
      const format=(v:number[])=>v.length && v.every(Number.isFinite)?(v.reduce((a,b)=>a+b,0)/1048576).toFixed(2)+" MiB":"—";
      const net=Object.values(data.networks||{}) as Record<string,number>[];
      const disk=(op:string)=>format((data.blockIO?.io_service_bytes_recursive||[]).filter((v:any)=>v.op?.toLowerCase()===op).map((v:any)=>v.value));
      info.value+="\nJaringan masuk "+format(net.map(v=>v.rx_bytes))+" · keluar "+format(net.map(v=>v.tx_bytes))+"\nDisk baca "+disk("read")+" · tulis "+disk("write");
    }
    if (name === "limits") {
      capacity.value=undefined;
      if(!props.service)throw Error("Identitas layanan belum tersedia.");
      const [cap,saved]=await Promise.all([request("resources"),request(install)]);
      const current=props.service===(saved.primaryService||"app")?saved.limits:saved.serviceLimits?.[props.service];
      cpu.value=current?.cpuMax??Math.min(1,cap.allocatableCpu);
      ram.value=current?.ramMaxMiB??Math.min(256,cap.allocatableRamMiB);
      info.value=current?"Batas tersimpan · "+props.service:"Belum ada batas tersimpan. Pilih nilai lalu terapkan.";
      capacity.value=cap;
    }
    if (name === "apply") {
      await request(
        install + "/resources",
        {
          containerId: props.id,
          cpuMax: cpu.value,
          ramMaxMiB: ram.value,
          revision: capacity.value?.revision,
        },
        "PATCH",
      );
      info.value = "Batas diterapkan pada container aktif.";
    }
    if (name === "delete" && (await remove(install, "permanent"))) emit("removed");
    if (name === "keep" && (await remove(install, "keep-data"))) emit("removed");
    if (name === "shell") {
      await request("security/reauthenticate", {
        currentPassword: password.value,
        code: code.value,
      });
      await request(base);
      emit("shell", base + "/terminal/ws");
    }
  } catch (e) {
    info.value = (e as Error).message;
  }
}
</script>
<template>
  <div class="categories">
    <button @click="action('logs')">Log langsung</button
    ><button @click="action('stats')">Statistik</button
    ><button @click="action('limits')">Batas</button>
  </div>
  <pre v-if="info">{{ info }}</pre>
  <div v-if="capacity">
    <label
      >CPU · {{ cpu }} vCPU<input
        type="range"
        min="0.25"
        step="0.25"
        :max="capacity.allocatableCpu"
        v-model.number="cpu"
        class="field" /></label
    ><label
      >RAM · {{ ram }} MiB<input
        type="range"
        min="128"
        step="128"
        :max="capacity.allocatableRamMiB"
        v-model.number="ram"
        class="field" /></label
    ><button @click="action('apply')">Terapkan</button>
  </div>
  <details>
    <summary>Terminal container</summary>
    <input
      class="field"
      type="password"
      v-model="password"
      placeholder="Kata sandi panel"
    /><input
      class="field"
      v-model="code"
      placeholder="Kode 2FA jika aktif"
    /><button @click="action('shell')">Buka terminal</button>
  </details>
  <button @click="action('keep')">Lepas instalasi (data tetap)</button>
  <button @click="action('delete')">Hapus permanen (data terhapus)</button>
</template>
