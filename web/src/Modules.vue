<script setup lang="ts">
import VisitProject from "./VisitProject.vue";
import { showLogin } from "./session";
import InstallProgress from "./InstallProgress.vue";
import PortFields from "./PortFields.vue";
import InstallLimits from "./InstallLimits.vue";
import Choice from "./Choice.vue";
import { askText, approve } from "./decision";
import {
  ref, watch,
  computed,
  defineAsyncComponent,
  onMounted,
  onUnmounted,
} from "vue";

import "./modules.css";
import Decision from "./Decision.vue";
import BindFields from "./BindFields.vue";
import { request, remove, passkey } from "./service";
const DatabaseList = defineAsyncComponent(() => import("./DatabaseList.vue"));
import headerIcons from "./headers.json";
const headers:Record<string,string>=headerIcons;
const dbProfile=ref("");
function openDatabase(id:string){
 reset();
 query.value="";
 reverse.value=false;
 dbProfile.value=id;
 if(id==="sqlite"){
  section.value="SQLite";
  run(load);
 }else section.value="Sumber";
}
import Sources from "./Sources.vue";
import BackupOptions from "./BackupOptions.vue";
import { nextTick } from "vue";
import glyphs from "./settingsIcons.json";
import PreferencePicker from "./PreferencePicker.vue";
import FleetList from "./FleetList.vue";
import FleetDetail from "./FleetDetail.vue";
const picker = ref<HTMLInputElement>();
const keyList = ref<{ id: string; name: string }[]>([]),
  endpoint = ref("terminal/ws");
async function verify() {
  await request("security/reauthenticate", {
    currentPassword: password.value,
    code: code.value,
  });
}
async function keyAction(id = "") {
  await verify();
  if (id) {
    if (!await approve("Hapus passkey ini?")) return;
    await request("security/passkeys/" + id, undefined, "DELETE");
  } else await passkey(true);
  await security();
  message.value = "Passkey diperbarui.";
}
async function protect() {
  await request(
    "backups/" + selected.value!.id,
    { protected: !selected.value!.protected },
    "PATCH",
  );
  reset();
  await load();
}
async function permanent() {
  const path =
    (page.value === "backup" ? "backups" : files) + "/" + selected.value!.id;
  if (await remove(path)) {
    reset();
    if(page.value==="database")section.value="SQLite";
    await load();
  }
}
async function exportFile() {
  const result = await request("databases/sqlite/exports", {
    targetId: selected.value!.id,
    format: "sqlite",
  });
  const link = document.createElement("a");
  link.href = "/_core/databases/sqlite/exports/" + result.jobId + "/download";
  link.download = "export.db";
  link.click();
}
async function importFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (!file) return;
  (e.target as HTMLInputElement).value="";
  const name = await askText("Nama database baru");
  if (!name) return;
  const form = new FormData();
  form.append("newName", name);
  form.append("file", file);
  await request("databases/sqlite/imports", form);
  await load();
  message.value = "Database diimpor.";
}
async function power(action: string) {
  await verify();
  if (
    await askText(
      "Ketik hostname " + profile.value.hostname + " untuk mengonfirmasi.", profile.value.hostname,
    ) !== profile.value.hostname
  )
    return;
  await request("system/" + action, { hostname: profile.value.hostname });
  message.value = "Permintaan diterima host.";
}
function shell(path: string) {
  if (terminal.value) {
    message.value = "Akhiri sesi aktif terlebih dahulu.";
    return;
  }
  endpoint.value = path;
  open("terminal");
}

const Console = defineAsyncComponent(() => import("./Console.vue"));
type Row = {
  bundle?: boolean;
  appRestore?:boolean;
  kind?: string;
  images?: string[];
  note?: string;
  port?: number;
  locked?: boolean;
  method?: string;
  replica?: boolean;
  protected?: boolean;
  project?: string;
  service?: string;
  clock?: string;
  frequency?: string;
  day?: string;
  enabled?: boolean;
  result?: string;
  id: string;
  name: string;
  category?: string;
  state?: string;
  managed?: boolean;
  recoverable?: boolean;
  ready?: boolean;
  installed?: boolean;
  native?: boolean;
  nativeBinary?: boolean;
  bytes?: number;
  at?: number;
  image?: string;
  status?: string;
};
const logos = ref<Record<string, string>>({});
const factor = ref(false),
  code = ref(""),
  enrollment = ref({ secret: "", id: "" }),
  sessions = ref<{ id: string; current: boolean; until: number }[]>([]);
async function security() {
  keyList.value = await request("security/passkeys");
  factor.value = (await api("security/2fa")).enabled;
  sessions.value = await api("security/sessions");
}
async function configure() {
  const data = { currentPassword: password.value, code: code.value };
  if (factor.value) await api("security/2fa", data, "DELETE");
  else if (!enrollment.value.id) {
    enrollment.value = await api("security/2fa/enrollments", data);
    return;
  } else
    await api(
      "security/2fa/enrollments/" + enrollment.value.id + "/verify",
      data,
    );
  reset();
  message.value = "Pengaturan autentikator disimpan.";
}
async function revoke(id: string) {
  await api("security/sessions/" + id, {}, "DELETE");
  await security();
}

const titles: Record<string, string> = {
  aplikasi: "Aplikasi",
  container: "Container",
  database: "Database",
  backup: "Backup",
  pengaturan: "Pengaturan",
  terminal: "Terminal",
};
const files = "databases/sqlite/files";
const paths: Record<string, string> = {
  aplikasi: "apps",
  container: "containers",
  database: files,
  backup: "backups",
  pengaturan: "settings",
};
const page = ref(""),
  query = ref(""),
  category = ref("Semua"),
  grid = ref(false),
  backupFilter = ref("Semua"),
  reverse = ref(false),
  message = ref(""),
  busy = ref(false),
  terminal = ref(false);
const items = ref<Row[]>([]),
  selected = ref<Row>(),
  sources = ref<Row[]>([]),
  profile = ref({
    username: "",
    sessions: 0,
    hostname: "",
    home: false,
    storageState: "",
  }),
  section = ref(""),
  input = ref(""),
  password = ref(""),
  port = ref(8080),
  source = ref("");
const display = ref(""),
  login = ref(""),
  onlineTLS = ref(false);
const pref = ref({
  serverName: "Home Labs",
  theme: "night",
  clock: "24 jam",
  zone: "Asia/Jakarta",
  unit: "Celsius",
  timeout: 30,
  revision: 0,
  alerts: {
    backup: true,
    storage: true,
    container: true,
    access: true,
    updates: false,
  },
});
const idle = ref("30 menit");
const idleOptions: Record<string, number> = {
  "15 menit": 15,
  "30 menit": 30,
  "1 jam": 60,
  "4 jam": 240,
};
const alertNames = {
  backup: "Backup",
  storage: "Penyimpanan",
  container: "Container",
  access: "Keamanan",
  updates: "Pembaruan",
};
const zones: Record<string, string> = {
  "Asia/Jakarta": "WIB",
  "Asia/Makassar": "WITA",
  "Asia/Jayapura": "WIT",
  UTC: "UTC",
};
const menus = computed(() => [
  {
    title: "Preferensi",
    rows: [
      ["shield", "Keamanan"],
      ["bell", "Notifikasi"],
      ["screen", "Tampilan", "Night"],
    ],
  },
  {
    title: "Server",
    rows: [
      ["server", "Identitas server", pref.value.serverName],
      ["network", "Jaringan"],
      ["clock", "Tanggal & waktu", zones[pref.value.zone]],
    ],
  },
  {
    title: "Sistem",
    rows: [
      ["arrows", "Pembaruan"],
      ["info", "Tentang Home Labs"],
      ["power", "Daya server"],
    ],
  },
]);
const icons: Record<string, string> = glyphs,
  networks = ref<Row[]>([]);
let lastSetting: HTMLElement | null = null,
  scroll = 0;
const hostDraft = ref(""),
  hostEditable = ref(false);
async function saveSettings() {
  const x = pref.value;
  const body: Record<string, object> = {
    Notifikasi: { alerts: x.alerts },
    Tampilan: { unit: x.unit },
    "Identitas server": { serverName: x.serverName },
    "Tanggal & waktu": { clock: x.clock, zone: x.zone },
    Keamanan: { timeout: idleOptions[idle.value] },
  };
  if (section.value === "Profil") {
    const me = await request("me", { displayName: display.value }, "PATCH");
    profile.value.username = me.displayName;
  } else {
    if (section.value === "Keamanan") await verify();
    if (
      section.value === "Identitas server" &&
      hostEditable.value &&
      hostDraft.value !== profile.value.hostname
    ) {
      if (
        !await approve(
          "Ubah hostname sistem menjadi " +
            hostDraft.value +
            "? Periksa kembali nama DNS dan sertifikat setelah perubahan.",
        )
      )
        return;
      await verify();
      body[section.value] = {
        ...body[section.value],
        hostname: hostDraft.value,
      };
    }
    let result;
    try {
      result = await api(
        "settings",
        { ...body[section.value], revision: x.revision },
        "PATCH",
      );
    } catch (e) {
      const err = e as Error & { status?: number; data?: any };
      if (err.status !== 409) throw e;
      let latest = err.data?.preferences;
      try {
        const fresh = await api("settings");
        latest = fresh.preferences;
        profile.value.hostname = fresh.hostname;
        hostEditable.value = fresh.hostnameEditable;
        hostDraft.value = fresh.hostname;
      } catch {}
      if (latest) {
        pref.value = latest;
        idle.value =
          Object.keys(idleOptions).find(
            (k) => idleOptions[k] === pref.value.timeout,
          ) || "30 menit";
        window.dispatchEvent(
          new CustomEvent("hl-preferences", { detail: latest }),
        );
      }
      message.value =
        "Pengaturan berubah di tab lain. Nilai terkini dimuat ulang; periksa lalu simpan lagi.";
      return;
    }
    profile.value.hostname = result.hostname;
    pref.value = result.preferences;
    window.dispatchEvent(
      new CustomEvent("hl-preferences", { detail: result.preferences }),
    );
  }
  back();
  message.value = "Perubahan disimpan.";
}
function keyBack(e: KeyboardEvent) {
  if (e.key !== "Escape" || e.isComposing || !page.value || page.value==="terminal" || document.querySelector("#launch dialog[open]")) return;
  const target = e.target as HTMLInputElement;
  if (target?.matches?.('#launch input[type="search"]') && target.value) {
    e.preventDefault();
    target.value = "";
    target.dispatchEvent(new Event("input", { bubbles: true }));
    return;
  }
  if (!busy.value) back();
}
onMounted(() => window.addEventListener("keydown", keyBack));
onUnmounted(() => window.removeEventListener("keydown", keyBack));
const chosen = computed(() => sources.value.find((x) => x.id === source.value));
const restoreMode=ref("");
const importDB = ref(false),
  restoreCheck = ref(""),
  restorePlan = ref<{
    planId: string;
    destination: string;
    name: string;
    direct: boolean;
    mode:string;
  }>();
const dbName = ref(""),
  editSchedule = ref(""),
  review = ref<{
    planId: string;
    target: string;
    bytes: number;
    copies: string[];
    label?: string;
    sourceId: string;
  }>();
const logical = computed(
  () => source.value.startsWith("db:") && chosen.value?.method !== "redis",
);
const fullSource = () =>
  source.value + (logical.value ? ":" + dbName.value : "");
function readable(n?: number) {
  if (!n) return "0 B";
  let unit = 0;
  while (n >= 1024 && unit < 4) {
    n /= 1024;
    unit++;
  }
  return (
    n.toLocaleString("id-ID", { maximumFractionDigits: 1 }) +
    " " +
    ["B", "KiB", "MiB", "GiB", "TiB"][unit]
  );
}
const retention = ref(7),
  jobID = ref("");
const schedules = ref(false),
  clock = ref("02:00"),
  weekday = ref("Senin"),
  frequency = ref("Harian");
const backupOrder=ref("Urutan");
const filters: Record<string,string>={applications:"Aplikasi",containers:"Container",files:"Folder",settings:"Pengaturan",database:"Database"};
function tab(value: boolean) {
  if(busy.value || backupTask.value)return;
  backupOrder.value="Urutan";
  backupFilter.value="Semua";
  schedules.value = value;
  query.value = "";
  items.value = [];
  run(load);
}
async function schedule(action: string) {
  const x = selected.value!;
  if (
    action === "DELETE" &&
    !await approve("Hapus jadwal ini? Cadangan tetap disimpan.")
  )
    return;
  await api(
    "backups/schedules/" + x.id + (action === "POST" ? "/run" : ""),
    { ...x, enabled: !x.enabled },
    action,
  );
  reset();
  await load();
}
type Check = {
  app: string;
  service: string;
  status: string;
  checkedAt: number;
};
const reports = ref<Record<string, Check>>({}),
  ordering = ref("Urutan");
async function refreshImages() {
  if (!["container", "aplikasi"].includes(page.value)) return;
  try {
    reports.value = (await api("updates")).images || {};
  } catch {
    reports.value = {};
  }
}
onMounted(() => window.addEventListener("hl-images", refreshImages));
onUnmounted(() => window.removeEventListener("hl-images", refreshImages));
function checks(x: Row) {
  if (page.value === "container")
    return reports.value[x.id] ? [reports.value[x.id]] : [];
  if (page.value !== "aplikasi" || !x.installed) return [];
  return Object.values(reports.value).filter((r) => r.app === x.id);
}
function changed(x: Row) {
  return checks(x).some((r) => r.status === "Update");
}
const totalChanges = computed(() => items.value.filter(changed).length);
const groups = computed(() => [
  "Semua",
  ...(["container", "aplikasi"].includes(page.value) ? ["Update"] : []),
  ...new Set(
    items.value
      .map((x) => (page.value === "container" ? x.state : x.category))
      .filter(Boolean),
  ),
]);
const list = computed(() => {
  const rows = items.value.filter(
    (x) =>
      (page.value !== "backup" ||
        schedules.value ||
        backupFilter.value === "Semua" ||
        filters[x.kind || "database"]===backupFilter.value ||
        (backupFilter.value === "Terlindungi" && x.protected) ||
        (backupFilter.value === "Salinan" && x.replica) ||
        (backupFilter.value === "Utama" && !x.replica) ||
        (backupFilter.value === "ZIP" && x.bundle) ||
        (backupFilter.value === "SQLite" && !x.bundle)) &&
      (category.value === "Semua" ||
        (category.value === "Update" && changed(x)) ||
        x.category === category.value ||
        x.state === category.value) &&
      query.value
        .trim()
        .toLowerCase()
        .split(/\s+/)
        .filter(Boolean)
        .every((term) =>
          [x.name, x.category, x.state, x.image, x.id, ...(x.images ?? [])]
            .filter(Boolean)
            .some((field) => String(field).toLowerCase().includes(term)),
        ),
  );
  if (page.value === "aplikasi") {
    if (ordering.value === "Urutan")
      return rows.sort((a, b) => Number(!!b.installed) - Number(!!a.installed));
    return rows.sort(
      (a, b) =>
        a.name.localeCompare(b.name) * (ordering.value === "A–Z" ? 1 : -1),
    );
  }
  if(page.value==="backup") {
    switch(backupOrder.value) {
      case "Nama A–Z":return rows.sort((a,b)=>a.name.localeCompare(b.name,"id"));
      case "Terlama":return rows.sort((a,b)=>Number(a.at)-Number(b.at));
      case "Terbesar":return rows.sort((a,b)=>Number(b.bytes)-Number(a.bytes));
      case "Aktif dahulu":return rows.sort((a,b)=>Number(b.enabled)-Number(a.enabled));
      case "Waktu":return rows.sort((a,b)=>(a.clock||"").localeCompare(b.clock||""));
      default:return schedules.value?rows:rows.sort((a,b)=>Number(b.at)-Number(a.at));
    }
  }
  rows.sort((a,b)=>a.name.localeCompare(b.name));
  return reverse.value ? rows.reverse() : rows;
});
async function api(path: string, body?: object, method = "POST") {
  const r = await fetch(
    "/_core/" + path,
    body
      ? {
          method,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        }
      : {},
  );
  if (r.status === 401) showLogin();
  const data = await r.json().catch(() => ({}));
  if (!r.ok)
    throw Object.assign(Error(data.error || "Permintaan gagal."), {
      status: r.status,
      data,
    });
  return data;
}
async function load() {
  const key = page.value;
  if(key==="database" && !section.value)return;
  void refreshImages();
  if (["aplikasi","container","backup","database"].includes(key))
    logos.value = (await import("./icons.json")).default;
  const scheduleView=schedules.value;
  const data = await api(scheduleView ? "backups/schedules" : paths[key]);
  if (key !== page.value || scheduleView!==schedules.value) return;
  if (key === "pengaturan") {
    profile.value = data;
    const me = await request("me");
    login.value = me.username;
    profile.value.username = me.displayName;
    pref.value = data.preferences;
    onlineTLS.value = data.secure;
  } else items.value = data;
}
async function run(fn: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  message.value = "";
  try {
    await fn();
  } catch (e) {
    message.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
function reset() {
  variables.value="";
  custom.value.compose="";
  clearIcon();mainFolders.value=[];primaryIndex.value=-1;importPrimary.value="";appLimit.value=undefined;
  extraServices.value=[];
  extraPorts.value=[];
  backupStream?.close();
  backupTask.value="";
  backupPhase.value="";
  canCancel.value=false;
  initialPassword.value=""; adminPassword.value=""; mediaFolder.value="Files"; initialUsername.value="keluarga"; adminName.value=""; adminEmail.value=""; migrationFile.value=""; migrationURL.value=""; migrationPassphrase.value="";
  accessMode.value="http"; domain.value=""; githubToken.value=""; storagePath.value="";
  tables.value=[]; sample.value=undefined; rowTerm.value="";
  deployment.value = undefined;
  importDB.value = false;
  restoreMode.value="";
  restoreCheck.value = "";
  restorePlan.value = undefined;
  dbName.value = "";
  review.value = undefined;
  editSchedule.value = "";
  weekday.value="Senin";
  frequency.value="Harian";
  retention.value=7;
  clock.value="02:00";
  selected.value = undefined;
  enrollment.value = { id: "", secret: "" };
  code.value = "";
  section.value = input.value = password.value = message.value = "";
}
function open(key: string) {
  visibleJob.value=false;
  reset();
  schedules.value = false;
  query.value = "";
  ordering.value = "Urutan";
  category.value = "Semua";
  page.value = key;
  items.value = [];
  reverse.value = false;
  backupFilter.value = "Semua";
  backupOrder.value="Urutan";
  grid.value = false;
  if (key === "terminal") {
    terminal.value = true;
    return;
  }
  if (key)
    run(async () => {
      if(key==="backup"){
        const pending=localStorage.getItem("hl-backup-job");
        if(pending && /^backup-[a-zA-Z0-9_-]+$/.test(pending)){
          await followBackup(pending);
          return;
        }
      }
      await load();
      const job = localStorage.getItem("hl-job");
      if (["aplikasi","container"].includes(key) && job && job!==jobID.value && /^[A-Z2-7]{26}$/.test(job)) await track(job);
    });
}
const backupSections=["Tujuan penyimpanan","Retensi versi","Riwayat aktivitas"];
function back() {
  if(page.value==="backup"&&backupSections.includes(section.value)){section.value="Pengaturan Backup";return}
  if(visibleJob.value){hideInstall();return}
  if (page.value === "pengaturan" && section.value) {
    reset();
    nextTick(() => {
      const el = document.querySelector("#launch .body");
      if (el) el.scrollTop = scroll;
      lastSetting?.focus({ preventScroll: true });
    });
    return;
  }
  if (deployment.value) {
    deployment.value = undefined;
    return;
  }
  if (restorePlan.value) {
    password.value=code.value=restoreCheck.value="";
    restorePlan.value = undefined;
    return;
  }
  if (review.value) {
    review.value = undefined;
    return;
  }
  if(page.value==="database" && selected.value){reset();section.value="SQLite";return;}
  if (section.value || selected.value) reset();
  else open("");
}
function event(e: Event) {
  open((e as CustomEvent).detail);
}
onMounted(() => window.addEventListener("module", event));
onUnmounted(() => window.removeEventListener("module", event));
const tables=ref<string[]>([]);
const rowTerm=ref("");
const sample=ref<{table:string;term:string;sort:string;desc:boolean;columns:string[];rows:(string|null)[][];offset:number;more:boolean}>();
async function preview(table:string,offset=0,term="",sort="",desc=false){
 const row=selected.value;
 if(!row)return;
 const params=new URLSearchParams({table,offset:String(offset)});
 if(term)params.set("q",term);
 if(sort){params.set("sort",sort);params.set("dir",desc?"desc":"asc")}
 const data=await api(files+"/"+row.id+"?"+params);
 if(selected.value===row){sample.value={...data,table,term,sort,desc};rowTerm.value=term}
}
function browse(offset?:number,column?:string){
 const current=sample.value;
 if(!current)return;
 const sort=column??current.sort;
 const desc=column===undefined?current.desc:column===current.sort&&!current.desc;
 const term=offset!==undefined?current.term:rowTerm.value.trim();
 return run(()=>preview(current.table,offset??0,term,sort,desc));
}
function clearRowSearch(e: KeyboardEvent){
 if(e.isComposing || (!rowTerm.value && !sample.value?.term))return;
 e.preventDefault();
 e.stopPropagation();
 rowTerm.value="";
 browse();
}
function select(row: Row) {
  limits.value=undefined;
  reset();
  selected.value = row;
  if (page.value === "aplikasi")
    port.value = (row.port || 0) >= 1024 ? row.port! : 8080;
  if (page.value === "database")
    run(async () => {
      const data = await api(files + "/" + row.id);
      if(selected.value?.id!==row.id)return;
      tables.value=data.tables;
      if(!tables.value.length)message.value="Belum ada tabel.";
    });
}
async function create() {
  if (page.value === "database") {
    await api(files, { name: input.value });
    reset();
    section.value="SQLite";
    await load();
    message.value = "Database dibuat.";
  } else {
    if (schedules.value) {
      await api(
        "backups/schedules" +
          (editSchedule.value ? "/" + editSchedule.value : ""),
        {
          name: fullSource(),
          frequency: frequency.value,
          day: frequency.value==="Mingguan"?weekday.value:undefined,
          retention: retention.value,
          clock: clock.value,
          enabled: editSchedule.value
            ? items.value.find((x) => x.id === editSchedule.value)?.enabled
            : true,
        },
        editSchedule.value ? "PATCH" : "POST",
      );
      reset();
      await load();
      return;
    }
    const sourceId = fullSource();
    if (!review.value) {
      review.value = {
        ...(await api("backups/validate", { sourceId })),
        sourceId,
      };
      return;
    }
    const result = await request("backups", {
      sourceId: review.value.sourceId,
      planId: review.value.planId,
    },"POST",{Prefer:"respond-async"});
    reset();
    if(result.jobId){
      localStorage.setItem("hl-backup-job",result.jobId);
      await followBackup(result.jobId);
    }else{
      await load();
      message.value=backupResult(result);
    }
  }
}
type BackupState={kind?:string;processedBytes?:number;totalBytes?:number;state:string;phase?:string;cancelable?:boolean;failedCopies?:string[]};
const backupTask=ref(""), backupPhase=ref(""), canCancel=ref(false);
let backupStream:EventSource|undefined;
onUnmounted(()=>backupStream?.close());
function backupResult(job:BackupState){
  if(job.kind==="restore")return job.state==="interrupted"?"Pemulihan terputus. Periksa folder hasil sebelum mengulang.":job.phase||"Periksa hasil pemulihan.";
  if(job.state==="cancelled") return "Pencadangan dibatalkan.";
  if(job.state==="interrupted")return "Pencadangan terputus. Periksa hasil sebelum mencoba lagi.";
  if(job.state==="failed")return job.phase || "Pencadangan gagal.";
  return job.failedCopies?.length?"Cadangan utama tersimpan. Salinan gagal di "+job.failedCopies.join(", "):"Cadangan tersimpan.";
}
async function followBackup(id:string){
  backupStream?.close();
  backupTask.value=id;
  async function displayJob(job:BackupState) {
    if(backupTask.value!==id)return;
    if(job.state==="running"){
      backupPhase.value=job.phase||"Memproses cadangan…";
      if(job.totalBytes&&job.processedBytes!==undefined)backupPhase.value+=" · "+readable(job.processedBytes)+" dari "+readable(job.totalBytes);
      canCancel.value=!!job.cancelable;
      return;
    }
    backupStream?.close();
    backupTask.value="";
    backupPhase.value="";
    if(page.value!=="backup")return;
    if(localStorage.getItem("hl-backup-job")===id)localStorage.removeItem("hl-backup-job");
    await load();
    if(page.value==="backup")message.value=backupResult(job);
  }
  try{
    await displayJob(await request("jobs/"+id));
  }catch(e){
    backupTask.value="";
    backupPhase.value="";
    throw e;
  }
  if(backupTask.value!==id)return;
  const events=new EventSource("/_core/jobs/"+id+"/events");
  backupStream=events;
  events.addEventListener("job",e=>{
    displayJob(JSON.parse(e.data)).catch(()=>{message.value="Periksa daftar cadangan.";});
  });
  events.onerror=()=>{
    if(backupTask.value!==id)return;
    backupPhase.value="Koneksi terputus. Memeriksa status…";
    canCancel.value=false;
    request("jobs/"+id).then(displayJob).catch(()=>{backupPhase.value="Status belum tersedia. Buka kembali Backup.";});
  };
}
async function cancelBackup(){
  if(!backupTask.value || !await approve("Batalkan pekerjaan yang sedang berjalan?"))return;
  if(!backupTask.value)return;
  await request("jobs/"+backupTask.value+"/cancel",{});
  canCancel.value=false;
  backupPhase.value="Menunggu pembatalan…";
}
async function restore() {
  const id = selected.value!.id;
  const direct = importDB.value;
  const name = input.value;
  const data = await api(
    "backups/" + id + "/restore-plan",
    direct ? { import: true, name } : {mode:restoreMode.value,name},
  );
  restoreCheck.value = "";
  restorePlan.value = {
    planId: data.planId,
    destination: data.destination || "SQLite · ",
    name,
    direct,mode:restoreMode.value,
  };
}
async function confirmRestore() {
  const id = selected.value!.id,
    plan = restorePlan.value!;
  if (restoreCheck.value !== id) return;
  if(plan.mode==="application"){
    try{await verify()}finally{password.value="";code.value=""}
  }
  const result=await request("backups/" + id + "/restore", {
    planId: plan.planId,
    confirmName: id,
    name: plan.name, mode:plan.mode,
    ...(plan.direct ? { import: true } : {}),
  },"POST",{Prefer:"respond-async"});
  reset();
  if(result.jobId){
    localStorage.setItem("hl-backup-job",result.jobId);
    await followBackup(result.jobId);
    return;
  }
  message.value = "Pemulihan selesai · " + plan.destination + plan.name;
}
async function act(action: string, label: string) {
  if (!await approve(label + " " + selected.value!.name + "?")) return;
  const id = selected.value!.id;
  try {
    await api("containers/" + id + "/" + action, {});
  } catch (e) {
    const err = e as Error & { status?: number; data?: any };
    if (err.status !== 409) throw e;
    try {
      await load();
      selected.value =
        items.value.find((x) => x.id === id) ?? selected.value;
    } catch {}
    message.value = err.data?.error || err.message;
    return;
  }
  reset();
  await load();
  window.dispatchEvent(new Event("refreshDeploy"));
}
const custom = ref({
  name: "",
  image: "",
  data: "/data",
  containerPort: 8080,
  compose: "",
});
const variables=ref("");
type ExtraPort={server:number;container:number;protocol:"tcp"|"udp"};
type ExtraService={folders:string[];limit?:Limits;name:string;image:string;data:string;variables:string;ports:ExtraPort[];required:boolean};
const extraServices=ref<ExtraService[]>([]);
const iconInput=ref<HTMLInputElement>();
const customIconFile=ref<File>(),customLogo=ref("");
function clearIcon(){
 if(customLogo.value)URL.revokeObjectURL(customLogo.value);
 customLogo.value="";
 customIconFile.value=undefined;
}
onUnmounted(clearIcon);
function pickIcon(event:Event){
 const input=event.target as HTMLInputElement;
 const f=input.files?.[0];
 if(!f)return;
 input.value="";
 clearIcon();
 if(!["image/png","image/jpeg"].includes(f.type)||f.size>1048576){message.value="Gunakan PNG atau JPEG hingga 1 MiB.";return}
 customIconFile.value=f;
 customLogo.value=URL.createObjectURL(f);
 message.value="";
}
function payload(body:object){
 if(section.value!=="Custom")return body;
 const form=new FormData();
 const {compose,...config}=body as {compose?:string};
 form.append("config",JSON.stringify(config));
 if(compose)form.append("compose",compose);
 if(customIconFile.value)form.append("icon",customIconFile.value);
 return form;
}
const mainFolders=ref<string[]>([]), primaryIndex=ref(-1), importPrimary=ref(""), optionsRevision=ref("");
const primaryName=computed(()=>extraServices.value[primaryIndex.value]?.name||"app");
const appLimit=ref<Limits>();
const portConflicts=computed(()=>{
 const used=new Set<string>(), duplicates=new Set<string>();
 for(const entry of [{server:port.value,protocol:"tcp"},...extraPorts.value,...extraServices.value.flatMap(s=>s.ports)]){
  const key=entry.server+"/"+entry.protocol;
  if(entry.server&&used.has(key))duplicates.add(key);
  used.add(key);
 }
 return duplicates;
});
function choosePrimary(i:number){
 const current=extraServices.value[primaryIndex.value], next=extraServices.value[i];
 if(i===primaryIndex.value)return;
 if(current)current.limit=limits.value;
 else appLimit.value=limits.value;
 limits.value=next?next.limit:appLimit.value;
 if(next){next.required=false;next.limit=undefined}
 else appLimit.value=undefined;
 primaryIndex.value=i;
}
function removeService(i:number){
 if(primaryIndex.value===i)choosePrimary(-1);
 extraServices.value.splice(i,1);
 if(primaryIndex.value>i)primaryIndex.value--;
}
async function refreshOptions(){
 const data=await api("deployments/options");
 enabled.value=data.enabled;
 optionsRevision.value=data.revision||"";
}
const extraPorts=ref<ExtraPort[]>([]);
function addService(){
 if(extraServices.value.length<7)extraServices.value.push({folders:[],name:"",image:"",data:"/data",variables:"",ports:[],required:false});
}
function addPort(list:ExtraPort[]){
 const used=new Set([port.value,...extraPorts.value.map(x=>x.server),...extraServices.value.flatMap(x=>x.ports.map(y=>y.server))]);
 let server=8080;
 while(used.has(server))server++;
 list.push({server,container:8080,protocol:"tcp"});
}
function environmentFor(text:string){
 const env:Record<string,string>=Object.create(null);
 for(const line of text.split(/\r?\n/)){
  if(!line.trim())continue;
  const i=line.indexOf("="),key=line.slice(0,i);
  if(i<1||!/^[A-Za-z_][A-Za-z0-9_]{0,127}$/.test(key)||key in env)throw Error("Periksa nama variabel, tanda = dan duplikasi.");
  env[key]=line.slice(i+1);
 }
 return env;
}
function manualCompose(){
 const services:Record<string,object>=Object.create(null);
 const used=new Set<string>();
 const deps=extraServices.value.filter(x=>x.required).map(x=>x.name);
 const main={folders:mainFolders.value,name:"app",image:custom.value.image,data:custom.value.data,variables:variables.value,ports:[{server:port.value,container:custom.value.containerPort,protocol:"tcp"},...extraPorts.value]};
 for(const x of [main,...extraServices.value]){
  if(!/^[a-z][a-z0-9-]{1,39}$/.test(x.name)||x.name in services)throw Error("Periksa nama layanan. Setiap nama harus unik.");
  const ports=x.ports.map(p=>{
   const key=p.server+"/"+p.protocol;
   if(used.has(key))throw Error("Port server digunakan dua kali · "+key);
   used.add(key);
   return p.server+":"+p.container+"/"+p.protocol;
  });
  const source=extraServices.value.length||x.folders.length?"./data/"+x.name:"./data";
  const paths=[x.data,...x.folders];
  if(new Set(paths).size!==paths.length||paths.some(target=>!/^([/][a-zA-Z0-9_-]+)+$/.test(target)))throw Error("Periksa folder di layanan "+x.name+". Setiap tujuan harus unik.");
  const volumes=paths.map((target,i)=>source+(i?"-"+i:"")+":"+target);
  if(x.name===primaryName.value&&!ports.length)throw Error("Tambahkan port pada layanan utama.");
  services[x.name]={image:x.image,volumes,ports,environment:environmentFor(x.variables),depends_on:x.name===primaryName.value?deps:[]};
 }
 const data=JSON.stringify({services});
 if(new TextEncoder().encode(data).length>60000)throw Error("Konfigurasi melebihi 60 KB.");
 return data;
}
const initialPassword=ref("");
const adminPassword=ref(""), mediaFolder=ref("Files"), initialUsername=ref("keluarga");
const adminName=ref(""), adminEmail=ref(""), migrationFile=ref(""), migrationURL=ref(""), migrationPassphrase=ref("");
const accessMode=ref("http"), domain=ref(""), githubToken=ref(""), storagePath=ref("");
const importing = ref(false),
  enabled = ref(false);
const importedLimit=ref<Limits>();
watch([importPrimary,()=>custom.value.compose],()=>{importedLimit.value=undefined});
async function customForm() {
  importedLimit.value=undefined;
  enabled.value=false;
  port.value=8080;
  clearIcon();mainFolders.value=[];primaryIndex.value=-1;importPrimary.value="";appLimit.value=undefined;
  extraServices.value=[];
  extraPorts.value=[];
  variables.value="";
  importing.value=false;
  limits.value=undefined;
  section.value = "Custom";
  custom.value = {
    name: "",
    image: "",
    data: "/data",
    containerPort: 8080,
    compose: "",
  };
  await refreshOptions();
}
async function readFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (!file) return;
  if (file.size > 60000) {
    message.value = "Berkas melebihi 60 KB.";
    return;
  }
  custom.value.compose = await file.text();
}
type Limits = {cpuMax:number;ramMaxMiB:number;revision:string};
const limits=ref<Limits>();
const deployment = ref<{
  limits?:Limits;
  body: object;
  planId: string;
  folder: string;
  services: string[];
  bind: string;
  containerPort: number;
  data: string;
  image: string;
}>();
async function install() {
  const body =
    section.value === "Custom"
      ? {
          ...custom.value,
          appId: "custom",
          port: port.value,
          compose: importing.value ? custom.value.compose : "",
        }
      : { appId: selected.value!.id, port: port.value };
  if(body.appId==="qucloud"){
    if(accessMode.value==="https"){
      if(!/^(?=.{4,253}$)([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$/.test(domain.value.trim().toLowerCase())) throw Error("Isi domain HTTPS yang valid, contoh cloud.example.org.");
      Object.assign(body,{accessMode:"https",domain:domain.value.trim().toLowerCase()});
    } else Object.assign(body,{accessMode:"http"});
    if(githubToken.value){
      if(!/^[A-Za-z0-9_-]{20,512}$/.test(githubToken.value)) throw Error("Token GitHub tidak valid. Salin token utuh tanpa spasi.");
      Object.assign(body,{githubToken:githubToken.value});
    } else if(!selected.value!.nativeBinary) throw Error("Isi token GitHub yang punya akses repo Qucloud. Panel mengunduh rilis resmi Qucloud otomatis saat pemasangan.");
    if(storagePath.value.trim()){
      const sp=storagePath.value.trim();
      if(!sp.startsWith("/")||sp==="/"||sp.length>512) throw Error("Path storage lokal harus jalur absolut, contoh /data/qucloud/storage.");
      Object.assign(body,{storagePath:sp});
    }
    if(migrationFile.value.trim()&&migrationURL.value.trim()) throw Error("Pilih satu sumber paket .qcmig: link download atau jalur berkas di server.");
    if(migrationURL.value.trim()){
      let link:URL;
      try{ link=new URL(migrationURL.value.trim()); }catch{ throw Error("Link download paket .qcmig tidak valid."); }
      if(link.protocol!=="https:"||link.username||link.password) throw Error("Link download paket .qcmig harus HTTPS tanpa nama pengguna/kata sandi.");
      if(migrationPassphrase.value.length<12) throw Error("Isi passphrase paket .qcmig minimal 12 karakter.");
      Object.assign(body,{migrationURL:migrationURL.value.trim(),migrationPassphrase:migrationPassphrase.value});
    }
    else if(migrationFile.value.trim()){ if(migrationPassphrase.value.length<12) throw Error("Isi passphrase paket .qcmig minimal 12 karakter."); Object.assign(body,{migrationFile:migrationFile.value.trim(),migrationPassphrase:migrationPassphrase.value}); }
    else {
      if(!adminName.value.trim()||!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(adminEmail.value)||initialPassword.value.length<15) throw Error("Isi nama, email, dan kata sandi admin Qucloud minimal 15 karakter, atau paket .qcmig dari link/jalur berkas.");
      Object.assign(body,{adminName:adminName.value.trim(),adminEmail:adminEmail.value.trim(),initialPassword:initialPassword.value});
    }
  }
  if(body.appId==="networkserver"){
    if(initialPassword.value.length<8) throw Error("Kata sandi admin Network Server minimal 8 karakter.");
    Object.assign(body,{initialPassword:initialPassword.value});
  }
  if(body.appId==="vpnmanager"){
    if(initialPassword.value.length<10||/[\s"'\\$`]/.test(initialPassword.value)) throw Error("Kata sandi admin VPN Manager minimal 10 karakter tanpa spasi, tanda kutip, garis miring terbalik, dolar, atau backtick.");
    Object.assign(body,{initialPassword:initialPassword.value});
  }
  if(body.appId==="layarrumah"){
    if(!/^[A-Za-z0-9][A-Za-z0-9._-]{2,31}$/.test(initialUsername.value.trim())) throw Error("Isi nama pengguna keluarga 3–32 karakter huruf, angka, titik, garis bawah, atau strip. Bawaan: keluarga.");
    if(initialPassword.value.length<8||adminPassword.value.length<8||initialPassword.value===adminPassword.value) throw Error("Isi kata sandi keluarga dan admin yang berbeda, minimal 8 karakter.");
    if(!mediaFolder.value.trim()) throw Error("Isi folder media di HOME, contoh Files.");
    Object.assign(body,{initialUsername:initialUsername.value.trim(),initialPassword:initialPassword.value,adminPassword:adminPassword.value,mediaFolder:mediaFolder.value.trim()});
  }
  if(body.appId==="paperlessngx"||body.appId==="filebrowserquantum"){
    if(!/^[!-~]{12,128}$/.test(initialPassword.value)||initialPassword.value.includes("$")) throw Error("Gunakan 12–128 karakter ASCII tanpa spasi atau tanda dolar.");
    Object.assign(body,{initialPassword:initialPassword.value});
  }
  if(section.value==="Custom"){
    if(!enabled.value)throw Error("Custom belum tersedia.");
    Object.assign(body,{optionsRevision:optionsRevision.value,primaryService:importing.value?importPrimary.value.trim():primaryName.value});
    if(importing.value){
      if(!custom.value.compose.trim())throw Error("Masukkan Compose.");
      Object.assign(body,{image:"",data:"",containerPort:0,port:0});
    }else if(extraServices.value.length||extraPorts.value.length||mainFolders.value.length){
      const serviceLimits:Record<string,Limits>=Object.create(null);
      if(primaryIndex.value>=0&&appLimit.value)serviceLimits.app=appLimit.value;
      extraServices.value.forEach((svc,i)=>{if(i!==primaryIndex.value&&svc.limit)serviceLimits[svc.name]=svc.limit});
      Object.assign(body,{compose:manualCompose(),serviceLimits,image:"",data:"",containerPort:0,port:0});
    }else if(variables.value)Object.assign(body,{environment:environmentFor(variables.value)});
  }
  Object.assign(body,{limits:section.value==="Custom"&&importing.value?importedLimit.value:limits.value});
  try{
    const p = await request("deployments/validate", payload(body));
    deployment.value = { ...p, body };
  }catch(e){
    if(section.value==="Custom"&&(e as Error).message.startsWith("Pilihan server"))await refreshOptions();
    throw e;
  }
}
async function startInstall() {
  const p = deployment.value!;
  const job = await request("deployments", payload({ ...p.body, planId: p.planId }),"POST",{"Idempotency-Key":p.planId});
  variables.value="";
  custom.value.compose="";
  clearIcon();mainFolders.value=[];primaryIndex.value=-1;importPrimary.value="";appLimit.value=undefined;
  extraServices.value=[];
  extraPorts.value=[];
  localStorage.setItem("hl-job", job.jobId);
  reset();
  await track(job.jobId);
  visibleJob.value=true;
}
async function updateLayar() {
  const job = await request("installations/layarrumah/update", {}, "POST");
  localStorage.setItem("hl-job", job.jobId);
  await track(job.jobId);
  visibleJob.value=true;
}
async function removeApp(mode: string) {
  const result = await remove("installations/" + selected.value!.id, mode);
  if (!result) return;
  const kept = typeof result === "object" ? result.keptData : "";
  reset();
  await load();
  message.value = mode === "keep-data"
    ? "Aplikasi dilepas. Data tetap disimpan" + (kept ? " di " + kept : "") + "."
    : "Aplikasi dan datanya dihapus permanen.";
}
type DeploymentJob={app:string;state:string;phase?:string;retry?:boolean;cancelable?:boolean;total?:number;completed?:number;events?:{elapsed:number;text:string}[];limits?:Limits};
const visibleJob=ref(false), progressJob=ref<DeploymentJob>(), jobNotice=ref("");
const jobTitle=computed(()=>items.value.find(item=>item.id===progressJob.value?.app)?.name||progressJob.value?.app||"");
let stream: EventSource | undefined, generation=0;
let retryJob:number|undefined;
onUnmounted(() => {generation++;stream?.close();window.clearTimeout(retryJob)});
function hideInstall(){
 visibleJob.value=false;
 if(progressJob.value?.state!=="running"){
  if(localStorage.getItem("hl-job")===jobID.value)localStorage.removeItem("hl-job");
  jobID.value="";
  progressJob.value=undefined;
 }
}
onMounted(()=>{
 const id=localStorage.getItem("hl-job");
 if(id && /^[A-Z2-7]{26}$/.test(id))track(id).catch(()=>{});
});
async function cancelInstall(){
 const id=jobID.value;
 if(!id||!progressJob.value?.cancelable)return;
 try{await api("jobs/"+id+"/cancel",{});await track(id)}
 catch(e){jobNotice.value=(e as Error).message}
}
async function track(id:string){
 const epoch=++generation;
 stream?.close();
 window.clearTimeout(retryJob);
 const show=(job:DeploymentJob)=>{
  if(epoch!==generation||!job.app)return;
  progressJob.value=job;
  jobID.value=id;
  jobNotice.value=({
    running:job.phase||"Sedang dipasang",
    ready:job.phase||"Terpasang",
    failed:job.phase||(job.retry?"Gagal sebelum layanan dimulai. Silakan pasang ulang.":"Gagal. Periksa folder dan layanan sebelum mencoba lagi."),
    cancelled:job.retry?"Dibatalkan. Aplikasi dapat dipasang ulang.":"Dibatalkan. Periksa folder instalasi.",
    interrupted:job.phase||"Terputus · periksa instalasi"
  } as Record<string,string>)[job.state]||"Periksa status instalasi.";
  if(job.state!=="running"){

   window.dispatchEvent(new Event("refreshDeploy"));
   if(["aplikasi","container"].includes(page.value)&&!section.value&&!selected.value){
    message.value=job.app+" · "+jobNotice.value;
    load().catch(()=>{message.value="Daftar belum diperbarui."})
   }
  }
 };
 const job=await request("jobs/"+id);
 if(epoch!==generation)return;
 show(job);
 if(job.state!=="running"||!job.app)return;
 const conn=new EventSource("/_core/jobs/"+id+"/events");
 stream=conn;
 conn.addEventListener("job",event=>{
  const data=JSON.parse(event.data);
  if(data.state!=="running")conn.close();
  show(data)
 });
 conn.onerror=()=>{
  if(epoch!==generation||jobID.value!==id||progressJob.value?.state!=="running")return;
  conn.close();
  jobNotice.value="Menghubungkan kembali…";
  const retry=()=>{retryJob=window.setTimeout(()=>{if(jobID.value===id)track(id).catch(retry)},3000)};
  retry()
 };
}
async function settings(action: string) {
  if (action === "Keluar") {
    await api("logout", {});
    showLogin();
    return;
  }
  lastSetting = document.activeElement as HTMLElement;
  scroll = document.querySelector("#launch .body")?.scrollTop || 0;
  if (action === "Keamanan") await security();
  if (action === "Jaringan")
    networks.value = (await api("settings/network")) || [];
  if (action === "Pembaruan") {
    const result = await request("updates");
    message.value = result.status + " · v" + result.current;
  }
  const data = await api("settings");
  pref.value = data.preferences;
  idle.value =
    Object.keys(idleOptions).find(
      (k) => idleOptions[k] === pref.value.timeout,
    ) || "30 menit";
  hostEditable.value = data.hostnameEditable;
  hostDraft.value = data.hostname;
  profile.value.hostname = data.hostname;
  display.value = profile.value.username;
  section.value = action;
  await nextTick();
  document.querySelector<HTMLElement>("#launch h2")?.focus();
}
async function checkRelease() {
  const x = await request("updates/check", {});
  message.value = x.available
    ? "Tersedia v" + x.latest
    : "Versi terkini v" + x.current;
}
async function changePassword() {
  await api(
    "security/password",
    {
      currentPassword: password.value,
      newPassword: input.value,
      code: code.value,
    },
    "PATCH",
  );
  showLogin();
}
async function editTime() {
  const x = selected.value!;
  sources.value = await api("backups/sources");
  reset();
  section.value = "Buat";
  editSchedule.value = x.id;
  const parts = x.name.split(":");
  source.value = parts.slice(0, 2).join(":");
  dbName.value = parts[2] || "";
  frequency.value = x.frequency!;
  weekday.value=x.day||"Senin";
  clock.value = x.clock!;
  retention.value = (x as Row & { retention: number }).retention;
}
function editRetention(id:string){
 run(async()=>{
  const all:Row[]=await api("backups/schedules");
  const row=all.find(x=>x.id===id);
  if(!row)throw Error("Jadwal tidak tersedia.");
  schedules.value=true;
  items.value=all;
  selected.value=row;
  await editTime();
 });
}
function begin() {
  run(async () => {
    if (page.value === "backup") {
      if(schedules.value)retention.value=(await request("settings")).preferences.backupRetention;
      sources.value = await api("backups/sources");
      source.value = sources.value[0]?.id || "";
    }
    section.value = "Buat";
  });
}
</script>
<template>
  <Teleport to="body">
    <button v-if="!page && jobID && progressJob" class="deployResume" @click="open('aplikasi');visibleJob=true">{{jobTitle}} · {{jobNotice}} ›</button>
    <main
      v-show="page"
      id="launch"
      open
      :class="{
        console: visibleJob,
        customSetup: !visibleJob && section==='Custom',
        databasePage: page==='database',
        backupPage: page==='backup',
        tty: page === 'terminal',
        settingsPage: page === 'pengaturan',
        fleetPage: !visibleJob && page === 'container' && !selected,
        catalog: !visibleJob && page === 'aplikasi' && !selected && !section,
      }"
    >
      <Decision />
      <div
        v-if="terminal"
        :style="{ display: page === 'terminal' ? 'contents' : 'none' }"
      >
        <Console
          :endpoint="endpoint"
          @minimize="open('')"
          @close="
            terminal = false;
            endpoint = 'terminal/ws';
            open('');
          "
        />
      </div>
      <InstallProgress v-if="visibleJob && progressJob" :job="progressJob" :status="jobNotice" :name="jobTitle" :logo="logos[jobTitle]" :busy="busy" @cancel="run(cancelInstall)" @hide="hideInstall" />
      <template v-else-if="page && page !== 'terminal'">
        <header class="bar">
          <div class="wrap flex">
            <button aria-label="Kembali" @click="back" v-html="headers.back"></button>
            <span v-if="headers[page] && !section && !selected" class="headerIcon" v-html="headers[page]"></span>
            <span
              v-if="page === 'pengaturan' && !section"
              class="settingsGlyph"
              v-html="icons.header"
            ></span>
            <h2 tabindex="-1">
              {{ section === "Custom" ? "Pasang custom" : section || selected?.name || titles[page] }}
            </h2>
            <span class="push"></span
            ><button
              class="toApps39"
              v-if="page === 'container' && !selected"
              @click="open('aplikasi')"
            >
              ＋ Aplikasi</button
            ><button
              style="width: auto"
              v-if="page === 'aplikasi' && !section && !selected"
              @click="run(customForm)"
            >
              ＋ Custom</button
            ><button
              v-if="page === 'aplikasi' && !section && !selected"
              @click="open('container')"
            >
              Container</button
            ><button
              v-if="
                !selected && !section && ['database', 'backup'].includes(page)
              "
              class="add41" :disabled="page==='backup' && !!backupTask" @click="page==='database'?section='Tambah':begin()"
            >
              {{page==='database'?'＋ Tambah':schedules?'＋ Jadwal':'＋ Buat'}}</button
            ><button
              v-if="page === 'backup' && !selected && !section"
              @click="section = 'Pengaturan Backup'"
              aria-label="Pengaturan Backup"
            >
              <svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
                <path d="M3 7h4m6 0h8M3 17h9m6 0h3M13 7a3 3 0 1 1-6 0 3 3 0 1 1 6 0M18 17a3 3 0 1 1-6 0 3 3 0 1 1 6 0"/>
              </svg>
            </button>
          </div>
        </header>
        <div class="body">
          <div class="wrap">
            <p v-if="busy || message" role="status" class="msg">
              {{ busy ? "Memproses…" : message }}
            </p>
            <div v-if="page==='backup' && backupTask" role="status" class="msg">
              {{ backupPhase }}
              <button v-if="canCancel" @click="run(cancelBackup)">Batalkan</button>
              <button @click="open('')">Minimalkan</button>
            </div>
            <button class="job" v-if="['aplikasi','container'].includes(page) && jobID && progressJob && !section && !selected" @click="visibleJob=true">{{jobTitle}} · {{jobNotice}} ›</button>
            <section class="detail restoreReview" v-if="deployment">
              <div class="flex">
                <img
                  v-if="selected && logos[selected.name]"
                  :src="logos[selected.name]"
                  width="48"
                  alt=""
                />
                <div>
                  <img v-if="customLogo" :src="customLogo" width="32" height="32" alt=""/><small>Tinjau pemasangan</small>
                  <h3>{{ selected?.name || custom.name }}</h3>
                </div>
              </div>
              <small>Lokasi instalasi</small
              ><code>{{ deployment.folder }}</code>
              <small>Port lokal → Container</small
              ><code
                >{{ deployment.bind }} → {{ deployment.containerPort }}</code
              >
              <template v-if="deployment.limits"><small>Batas container utama</small><code>{{deployment.limits.cpuMax.toLocaleString("id-ID")}} vCPU · {{deployment.limits.ramMaxMiB}} MiB</code></template>
              <small>Layanan dan penyimpanan</small>
              <code
                v-for="service in deployment.services?.length
                  ? deployment.services
                  : [deployment.image + ' · ./data → ' + deployment.data]"
                :key="service"
                >{{ service }}</code
              >
              <p>
                Periksa port dan lokasi data. Proses tetap berjalan di server
                saat panel ditutup.
              </p>
              <button
                class="primary"
                :disabled="busy"
                @click="run(startInstall)"
              >
                Pasang sekarang
              </button>
              <button :disabled="busy" @click="deployment = undefined">
                Ubah konfigurasi
              </button>
            </section>
            <section class="detail" v-else-if="section === 'Laporan Docker'">
              <h3>Pemeriksaan image</h3>
              <p v-if="!Object.keys(reports).length">
                Belum ada hasil pemeriksaan. Pastikan Docker aktif dan layanan
                katalog sudah terpasang.
              </p>
              <p v-else>
                Pemeriksaan hanya membaca metadata. Pastikan cadangan tersedia
                sebelum memperbarui aplikasi.
              </p>
              <div class="entry" v-for="(r, id) in reports" :key="id">
                <span class="label"
                  >{{ items.find((x) => x.id === r.app)?.name || r.app }} ·
                  {{ r.service
                  }}<small>{{
                    new Date(r.checkedAt * 1000).toLocaleString("id-ID")
                  }}</small></span
                >
                <span :class="r.status === 'Update' ? 'change38' : 'badge'">{{
                  r.status
                }}</span>
              </div>
              <button @click="open('container')">Buka Container</button>
            </section>
            <template v-else-if="section==='Filter cadangan'">
              <button class="entry" v-for="f in ['Semua','Terlindungi',...Object.values(filters),'Utama','Salinan','SQLite','ZIP']" :key="f" :aria-pressed="backupFilter===f" @click="backupFilter=f;section=''">{{ f }}{{ backupFilter===f?' ✓':'' }}</button>
            </template>
            <DatabaseList v-else-if="page==='database' && !section && !selected" @open="openDatabase" />
            <template v-else-if="page==='database' && section==='Tambah'">
              <button class="entry" @click="begin">Buat berkas SQLite</button>
              <button class="entry" @click="dbProfile='';section='Sumber'">Hubungkan server</button>
              <button class="entry" @click="open('aplikasi');category='Database'">Pasang mesin database</button>
            </template>
            <Sources v-else-if="section === 'Sumber'" :initial="dbProfile" /><BackupOptions
              v-else-if="section === 'Pengaturan Backup'||(page==='backup'&&backupSections.includes(section))" :key="section" :section="section" @open="v=>section=v" @edit="editRetention"
            />
            <div v-else-if="section === 'Daya server'">
              <p>{{ profile.hostname }}</p>
              <input
                class="field"
                type="password"
                v-model="password"
                placeholder="Kata sandi saat ini"
              /><input
                class="field"
                placeholder="Kode 2FA jika aktif"
                v-model="code"
              /><button @click="run(() => power('restart'))">Mulai ulang</button
              ><button @click="run(() => power('shutdown'))">
                Matikan server
              </button>
            </div>
            <form
              v-else-if="section === 'Custom'"
              @submit.prevent="run(install)"
            >
              <div class="categories">
                <button
                  type="button"
                  :aria-pressed="!importing"
                  @click="importing = false"
                >
                  Manual</button
                ><button
                  type="button"
                  :aria-pressed="importing"
                  @click="importing = true"
                >
                  Impor Compose
                </button>
              </div>
              <p v-if="!enabled">
                Perlu volume terdaftar, Docker, dan izin Custom dari operator.
              </p>
              <label
                >Nama instalasi<input
                  required
                  class="field"
                  v-model="custom.name"
                  pattern="[a-z][a-z0-9\-]{1,39}"
                  placeholder="media"
              /></label>
              <div class="serviceTools"><img v-if="customLogo" :src="customLogo" width="32" height="32" alt=""/>
                 <button type="button" @click="iconInput?.click()">Pilih ikon</button>
                 <input ref="iconInput" hidden type="file" accept="image/png,image/jpeg" @change="pickIcon"/>
                 <button v-if="customLogo" type="button" @click="clearIcon">Hapus ikon</button>
                </div>
              <template v-if="importing"
                ><p>
                  Maksimal delapan layanan dengan image terkunci. Gunakan ./data
                  untuk satu layanan dengan satu folder. Untuk beberapa folder gunakan ./data/nama-layanan, lalu ./data/nama-layanan-1 dan seterusnya.
                </p>
                <input
                  type="file"
                  accept=".yaml,.yml"
                  @change="readFile"
                /><textarea
                  required
                  style="height: 14em"
                  class="field"
                  v-model="custom.compose"
                  placeholder="services:"
                ></textarea>
                <label>Layanan utama<input class="field" v-model="importPrimary" placeholder="Otomatis" pattern="[a-z][a-z0-9\-]{1,39}"/></label>
              </template>
              <template v-else
                ><label
                  >Image dan digest<input
                    required
                    class="field"
                    v-model="custom.image"
                    placeholder="repo/image@sha256:…" /></label
                >
                <div class="serviceTools"><strong>Port</strong><button type="button" v-if="extraPorts.length<15" @click="addPort(extraPorts)">＋ Port</button></div>
                <div class="customPorts"><label>Server<input aria-label="Port server" :aria-invalid="portConflicts.has(port+'/tcp')"
                    class="field"
                    required
                    type="number"
                    min="1024"
                    max="65535"
                    v-model.number="port" /></label
                ><label
                  >Container<input aria-label="Port container"
                    class="field"
                    required
                    type="number"
                    min="1"
                    max="65535"
                    v-model.number="custom.containerPort" /></label><label>Protokol<input class="field" value="TCP" readonly /></label></div
                >
                <small v-if="portConflicts.has(port+'/tcp')" role="alert">Port {{port}} TCP sudah dipakai layanan lain.</small>
                <PortFields :conflicts="portConflicts" :ports="extraPorts"/>
                <label>Folder data di container<input
                    required
                    class="field"
                    v-model="custom.data" /></label><BindFields :folders="mainFolders"/><label>Variabel lingkungan<textarea class="field" v-model="variables" spellcheck="false" autocomplete="off" placeholder="NAMA=nilai, satu per baris"></textarea></label
              >
                <div class="serviceTools"><strong>Layanan utama · {{primaryName}}</strong><button type="button" v-if="extraServices.length<7" @click="addService">＋ Layanan</button></div>
                <button v-if="primaryIndex>=0" type="button" @click="choosePrimary(-1)">Jadikan app utama</button>
                <InstallLimits v-if="enabled&&primaryIndex>=0" prefix="app-" caption="app" v-model="appLimit"/>
                <section v-for="(svc,index) in extraServices" :key="index" class="serviceEditor">
                  <div class="serviceTools"><strong>Layanan {{index+2}}</strong><button type="button" @click="removeService(index)">Hapus layanan</button></div>
                  <label>Nama layanan<input class="field" required pattern="[a-z][a-z0-9\-]{1,39}" v-model="svc.name"/></label>
                  <label>Image dan digest<input class="field" required v-model="svc.image" placeholder="repo/image@sha256:…"/></label>
                  <label>Folder data di container<input class="field" required v-model="svc.data"/></label><BindFields :folders="svc.folders"/>
                  <label>Variabel lingkungan<textarea class="field" v-model="svc.variables" spellcheck="false" autocomplete="off" placeholder="NAMA=nilai, satu per baris"></textarea></label>
                  <button v-if="index!==primaryIndex" type="button" :disabled="!svc.ports.length||!svc.name" @click="choosePrimary(index)">Jadikan utama</button>
                  <label v-if="index!==primaryIndex"><input type="checkbox" v-model="svc.required"/> Mulai sebelum layanan utama</label>
                  <div class="serviceTools"><strong>Port</strong><button type="button" v-if="svc.ports.length<16" @click="addPort(svc.ports)">＋ Port</button></div>
                  <PortFields :conflicts="portConflicts" :ports="svc.ports"/>
                  <InstallLimits v-if="enabled&&index!==primaryIndex" :prefix="'svc-'+index+'-'" :caption="svc.name||'pendamping'" v-model="svc.limit"/>
                </section>
              </template>
              <InstallLimits v-if="enabled&&importing" :caption="importPrimary||'utama'" v-model="importedLimit"/>
              <InstallLimits v-else-if="enabled" :caption="primaryName" v-model="limits"/>
              <div class="customFooter">
                <button type="button" @click="back">Batal</button>
                <button class="primary" :disabled="!enabled || busy || (!importing && portConflicts.size>0)">Lanjut</button>
              </div>
            </form>
            <form
              v-else-if="section === 'Keamanan'"
              @submit.prevent="run(changePassword)"
            >
              <input
                class="field"
                type="password"
                v-model="password"
                required
                placeholder="Kata sandi saat ini"
              />
              <p v-if="enrollment.secret">
                Masukkan kunci ini ke aplikasi autentikator. Simpan salinan
                privat. {{ enrollment.secret }}
              </p>
              <input
                class="field"
                v-if="factor || enrollment.id"
                v-model="code"
                placeholder="Kode autentikator baru"
                inputmode="numeric"
              />
              <button type="button" @click="run(configure)">
                {{
                  factor
                    ? "Nonaktifkan 2FA"
                    : enrollment.id
                      ? "Konfirmasi kode"
                      : "Aktifkan 2FA"
                }}
              </button>
              <input
                class="field"
                type="password"
                required
                minlength="8"
                v-model="input"
                placeholder="Kata sandi baru"
              /><button class="primary">Ganti kata sandi dan keluar</button>
              <h3 class="groupTitle">Passkey</h3>
              <button type="button" @click="run(() => keyAction())">
                Tambah passkey</button
              ><button
                v-for="key in keyList"
                :key="key.id"
                type="button"
                @click="run(() => keyAction(key.id))"
              >
                Hapus {{ key.name }}
              </button>
              <h3 class="groupTitle">Batas sesi</h3>
              <PreferencePicker
                title="Keluar saat tidak aktif"
                v-model="idle"
                :choices="Object.keys(idleOptions)"
              />
              <button type="button" @click="run(saveSettings)">
                Simpan batas sesi
              </button>
              <h3 class="groupTitle">Sesi aktif</h3>
              <div class="pref" v-for="sess in sessions" :key="sess.id">
                {{ sess.current ? "Sesi ini" : "Sesi lain" }} · sampai
                {{ new Date(sess.until * 1000).toLocaleString("id-ID")
                }}<button
                  type="button"
                  v-if="!sess.current"
                  @click="run(() => revoke(sess.id))"
                >
                  Cabut
                </button>
              </div>
            </form>
            <form
              class="detail"
              v-else-if="page === 'pengaturan' && section"
              @submit.prevent="run(saveSettings)"
            >
              <template v-if="section === 'Profil'">
                <label
                  >Nama tampilan<input
                    class="field"
                    required
                    maxlength="32"
                    v-model="display"
                /></label>
                <p>@{{ login }} · Administrator</p>
                <button type="button" @click="run(() => settings('Keluar'))">
                  Keluar dari akun
                </button>
              </template>
              <template v-else-if="section === 'Notifikasi'">
                <h3 class="groupTitle">Peringatan di Dashboard</h3>
                <label
                  class="pref"
                  v-for="(title, key) in alertNames"
                  :key="key"
                  >{{ title
                  }}<input
                    type="checkbox"
                    role="switch"
                    class="push"
                    v-model="pref.alerts[key]"
                /></label>
              </template>
              <template v-else-if="section === 'Tampilan'">
                <p>Tema · Night</p>
                <PreferencePicker
                  title="Satuan suhu"
                  v-model="pref.unit"
                  :choices="['Celsius', 'Fahrenheit']"
                />
              </template>
              <template v-else-if="section === 'Identitas server'">
                <label
                  >Nama server<input
                    class="field"
                    v-model="pref.serverName"
                    maxlength="36"
                    required
                /></label>
                <label v-if="hostEditable"
                  >Hostname<input
                    class="field"
                    required
                    pattern="[a-z0-9](?:[a-z0-9\-]{0,61}[a-z0-9])?"
                    maxlength="63"
                    v-model="hostDraft"
                /></label>
                <p v-else>Hostname · {{ profile.hostname }} · Hanya baca</p>
                <template v-if="hostEditable && hostDraft !== profile.hostname">
                  <input
                    type="password"
                    class="field"
                    required
                    v-model="password"
                    placeholder="Kata sandi saat ini" />
                  <input
                    class="field"
                    v-model="code"
                    placeholder="Kode 2FA jika aktif"
                /></template>
                <p>HOME · {{ profile.storageState }}</p>
              </template>
              <template v-else-if="section === 'Tanggal & waktu'">
                <PreferencePicker
                  title="Zona waktu"
                  v-model="pref.zone"
                  :choices="Object.keys(zones)"
                />
                <PreferencePicker
                  title="Format jam"
                  v-model="pref.clock"
                  :choices="['24 jam', '12 jam']"
                />
                <small
                  >Jam Dashboard mengikuti pilihan ini. Jadwal backup tetap
                  menggunakan WIB.</small
                >
              </template>
              <template v-else-if="section === 'Jaringan'">
                <h3>{{ profile.hostname }}</h3>
                <div v-for="n in networks" :key="n.name" class="entry">
                  {{ n.name }}<span class="push">{{ n.state }}</span>
                </div>
                <p v-if="!networks.length">Antarmuka belum tersedia.</p>
              </template>
              <template v-else-if="section === 'Pembaruan'"
                ><button type="button" @click="run(checkRelease)">
                  Periksa pembaruan
                </button>
                <p>
                  Pemeriksaan membaca manifest yang ditetapkan operator. Pemasangan tetap memerlukan persetujuan.
                </p></template
              >
              <template v-else-if="section === 'Tentang Home Labs'"
                ><h3>{{ pref.serverName }}</h3>
                <p>Home Labs v130 · Linux</p>
                <p>
                  {{ profile.hostname }} ·
                  {{ onlineTLS ? "HTTPS" : "HTTP lokal" }}
                </p>
                <p>{{ profile.sessions }} sesi</p></template
              >
              <button
                class="primary"
                :disabled="busy"
                v-if="
                  [
                    'Profil',
                    'Notifikasi',
                    'Tampilan',
                    'Identitas server',
                    'Tanggal & waktu',
                  ].includes(section)
                "
              >
                Simpan
              </button>
            </form>
            <div v-else-if="page === 'pengaturan'" id="list">
              <button
                class="pref profile"
                @click="run(() => settings('Profil'))"
              >
                <span class="identity">{{
                  profile.username[0]?.toUpperCase()
                }}</span><span class="maintext"
                  ><strong>{{ profile.username }}</strong
                  ><small>@{{ login }}</small></span
                ><span class="push">›</span>
              </button>
              <section v-for="group in menus" :key="group.title">
                <h3 class="groupTitle">{{ group.title }}</h3>
                <button
                  class="pref"
                  v-for="row in group.rows"
                  :key="row[0]"
                  @click="run(() => settings(row[1]))"
                >
                  <span v-html="icons[row[0]]" class="glyph40"></span
                  ><span class="maintext">{{ row[1] }}</span
                  ><small class="push">{{ row[2] }}</small
                  ><span class="arrow40">›</span>
                </button>
              </section>
            </div>
            <section v-else-if="review" class="detail">
              <h3>Tinjau cadangan</h3>
              <div class="entry">
                <span class="label"
                  >{{ review.label || chosen?.name
                  }}<small>{{
                    review.bytes
                      ? readable(review.bytes)
                      : "Ukuran diketahui setelah ekspor"
                  }}</small></span
                >
              </div>
              <p>Tujuan utama</p>
              <code>{{ review.target }}</code>
              <p v-for="name in review.copies" :key="name">
                Salinan · {{ name }}
              </p>
              <p>Integritas diperiksa setelah penulisan.</p>
              <button @click="review = undefined">Ubah</button>
              <button class="primary" :disabled="busy" @click="run(create)">
                Mulai backup
              </button>
            </section>
            <form v-else-if="section === 'Buat'" @submit.prevent="run(create)">
              <template v-if="page === 'database'"
                ><label>SQLite · /HOME/database/SQLite/</label
                ><input
                  required
                  pattern="[A-Za-z0-9][A-Za-z0-9_\-]{0,60}"
                  class="field"
                  placeholder="Nama database"
                  v-model="input"
              /></template>
              <template v-else
                ><label>Sumber cadangan</label
                ><Choice label="Sumber cadangan" v-model="source" :options="sources.map(x=>({value:x.id,label:x.name+' · '+x.method}))" />
                <input
                  v-if="logical"
                  required
                  v-model="dbName"
                  class="field"
                  pattern="hl_[a-z][a-z0-9_]{0,45}"
                  placeholder="Nama database hl_"
                />
                <p v-if="chosen" class="hint">
                  {{
                    source.includes(":")
                      ? "ZIP terverifikasi · Pemulihan ke folder baru"
                      : "SQLite · Pemulihan ke database baru"
                  }}
                </p>
                <p
                  v-if="
                    source.startsWith('app:') || source.startsWith('container:')
                  "
                  class="hint"
                >
                  Arsip dapat memuat rahasia instalasi. Gunakan hanya
                  penyimpanan privat.
                </p></template
              >
              <template v-if="schedules"
                ><label
                  >Jumlah versi tersimpan<input
                    class="field"
                    v-model.number="retention"
                    type="number"
                    min="1"
                    max="365" /></label
                ><label>Waktu WIB</label
                ><input
                  type="time"
                  required
                  class="field"
                  v-model="clock"
                /><Choice label="Frekuensi" v-model="frequency" :options="['Harian','Mingguan','Bulanan']" />
                <Choice v-if="frequency==='Mingguan'" label="Hari" v-model="weekday" :options="['Senin','Selasa','Rabu','Kamis','Jumat','Sabtu','Minggu']" />
                <small v-if="frequency==='Bulanan'">Setiap tanggal 1.</small></template
              >
              <button class="primary">
                {{ editSchedule ? "Simpan" : "Buat" }}
                {{
                  schedules
                    ? "jadwal"
                    : page === "backup"
                      ? "cadangan"
                      : "database"
                }}
              </button>
            </form>
            <div v-else-if="selected" class="detail">
              <div v-if="page === 'database'">
                <div v-if="tables.length">
                  <small>Tabel</small>
                  <div class="categories"><button v-for="t in tables" :key="t" :aria-pressed="sample?.table===t" @click="run(()=>preview(t))">{{t}}</button></div>
                  <section v-if="sample" class="sqlPreview">
                   <small>Pratinjau {{sample.table}} · Maksimal 256 karakter per nilai</small>
                   <form @submit.prevent="browse()">
                     <input v-model="rowTerm" type="search" maxlength="128" placeholder="Cari isi tabel" aria-label="Cari isi tabel" @keydown.esc="clearRowSearch" />
                     <button type="submit">Cari</button>
                   </form>
                   <div tabindex="0"><table><thead><tr><th v-for="c in sample.columns" :key="c" :aria-sort="sample.sort===c?(sample.desc?'descending':'ascending'):'none'"><button type="button" @click="browse(undefined,c)">{{c}}{{sample.sort===c?(sample.desc?' ↓':' ↑'):''}}</button></th></tr></thead><tbody>
                   <tr v-for="(row,i) in sample.rows" :key="i"><td v-for="(value,j) in row" :key="j">{{value??'NULL'}}</td></tr>
                   </tbody></table></div>
                   <small v-if="!sample.rows.length">Tidak ada baris.</small>
                   <button v-if="sample.offset" @click="browse(sample!.offset-25)">Sebelumnya</button>
                   <button v-if="sample.more" @click="browse(sample!.offset+25)">Berikutnya</button>
                  </section>
                </div>
                <button @click="run(exportFile)">Ekspor SQLite</button
                ><button @click="run(permanent)">Hapus berkas</button>
              </div>
              <div v-if="page === 'backup' && !schedules && !selected.replica">
                <button @click="run(protect)">
                  {{
                    selected.protected ? "Lepas proteksi" : "Lindungi"
                  }}</button><button @click="run(permanent)">
                  Hapus versi
                </button>
              </div>
              <VisitProject v-if="page === 'container' && selected.managed && selected.project" :project="selected.project" />
              <FleetDetail
                v-if="page === 'container' && selected.managed"
                :id="selected.id"
                :project="selected.project!"
                :key="selected.id"
                :service="selected.service!"
                @shell="shell"
                @removed="open('container')"
              />
              <template v-if="page === 'aplikasi'"
                ><img
                  v-if="logos[selected.name]"
                  :src="logos[selected.name]"
                  width="52"
                />
                <h3>{{ selected.name }}</h3>
                <p>{{ selected.category }}</p>
                <div v-for="r in checks(selected)" :key="r.service">
                  <strong>{{ r.service }} · {{ r.status }}</strong
                  ><small>{{
                    new Date(r.checkedAt * 1000).toLocaleString("id-ID")
                  }}</small>
                </div>
                <template v-if="selected.note"
                  ><p>{{ selected.note }}</p>
                  <div class="recipeMeta">
                    <span>{{ selected.native ? "Native" : (selected.images?.length || 0) + " layanan" }}</span
                    ><span>Port {{ selected.port }}</span
                    ><span>{{
                      selected.native ? "Bukan kontainer" : selected.id==='layarrumah' ? "Image lokal" : selected.locked ? "Digest terkunci" : "Perlu persiapan"
                    }}</span>
                  </div>
                  <details>
                    <summary>Image dan persiapan</summary>
                    <p v-for="image in selected.images" :key="image">
                      <code>{{ image }}</code>
                    </p>
                    <p v-if="!selected.locked">
                      Jalankan dari folder proyek di server.
                    </p>
                    <pre v-if="!selected.locked">
python3 tools/prepare-app.py {{ selected.id }}</pre>
                  </details></template
                >
                <p v-if="selected.installed">
                  Terpasang <VisitProject :project="selected.id" />
                  <button v-if="selected.id==='layarrumah'" class="primary" @click="run(updateLayar)">Perbarui aplikasi</button>
                  <button @click="run(() => removeApp('keep-data'))">Lepas aplikasi (data tetap)</button>
                  <button @click="run(() => removeApp('permanent'))">Hapus permanen (data terhapus)</button>
                </p>
                <template v-else-if="selected.ready"
                  ><label>Port lokal</label
                  ><input
                    type="number"
                    class="field"
                    v-model.number="port"
                    min="1024"
                    max="65535"
                  />
                  <template v-if="selected.id==='qucloud'">
                    <label>Akses<Choice label="Akses Qucloud" v-model="accessMode" :options="[{value:'http',label:'HTTP lokal (cuma port)'},{value:'https',label:'HTTPS (domain)'}]" /><small v-if="accessMode==='http'">Gunakan IP LAN panel dan port di atas jika akses HTTP LAN diaktifkan.</small><small v-else>Domain dipakai sebagai alamat HTTPS Qucloud; layanan tetap berjalan pada port lokal di atas.</small></label>
                    <label v-if="accessMode==='https'">Domain HTTPS<input class="field" v-model="domain" placeholder="cloud.example.org" autocomplete="off" maxlength="253" /></label>
                    <label>Token GitHub unduh rilis + auto update<input class="field" v-model="githubToken" type="password" autocomplete="off" maxlength="512" /><small>Wajib bila biner Qucloud belum ada di server: panel mengunduh rilis resmi Qucloud otomatis dan memverifikasi checksum. Disimpan aman di server (izin 0600), tidak ditampilkan lagi.</small></label>
                    <label>Path storage lokal (opsional)<input class="field" v-model="storagePath" placeholder="/data/qucloud/storage" autocomplete="off" maxlength="512" /><small>Kosong = bawaan di folder instalasi Qucloud. Bila diisi, folder beserta subfoldernya dibuat otomatis bila belum ada.</small></label>
                    <label>Nama admin<input class="field" v-model="adminName" autocomplete="name" maxlength="80" /></label>
                    <label>Email admin<input class="field" v-model="adminEmail" type="email" autocomplete="email" /></label>
                    <label>Kata sandi admin Qucloud<input class="field" v-model="initialPassword" type="password" autocomplete="new-password" minlength="15" maxlength="128" /><small>Minimal 15 karakter.</small></label>
                    <label>Atau migrasi dari VPS — link download paket .qcmig<input class="field" v-model="migrationURL" type="url" placeholder="https://…/qucloud-pindah.qcmig" autocomplete="off" /><small>Paket diunduh server dari link HTTPS, diverifikasi, lalu direstore. Tanpa upload. Bila diisi, nama/email/kata sandi tidak dipakai.</small></label>
                    <label>Atau jalur paket .qcmig di server<input class="field" v-model="migrationFile" placeholder="/home/.../qucloud-pindah.qcmig" /><small>Pilih satu sumber paket. Data, user, file, dan share dari paket dipertahankan.</small></label>
                    <label>Passphrase paket .qcmig<input class="field" v-model="migrationPassphrase" type="password" autocomplete="off" minlength="12" maxlength="256" /><small>Passphrase yang dipakai saat export di VPS, minimal 12 karakter.</small></label>
                  </template>
                  <label v-if="selected.id==='networkserver'">Kata sandi admin Network Server
                    <input class="field" v-model="initialPassword" type="password" required autocomplete="new-password" minlength="8" maxlength="128" />
                    <small>Khusus konek: impor konfigurasi tunnel klien WireGuard/OpenVPN lalu sambungkan. Bukan VPN Manager, tidak ada manajemen pengguna/kuota.</small>
                  </label>
                  <label v-if="selected.id==='vpnmanager'">Kata sandi admin VPN Manager
                    <input class="field" v-model="initialPassword" type="password" required autocomplete="new-password" minlength="10" maxlength="128" />
                    <small>WireGuard/OpenVPN berjalan native, bukan kontainer, dengan kuota terpisah. Secret 2FA admin dibuat otomatis di config/admin-totp.txt pada folder instalasi; masukkan ke aplikasi authenticator sebelum login pertama.</small>
                  </label>
                  <template v-if="selected.id==='layarrumah'">
                    <label>Nama pengguna keluarga<input class="field" v-model="initialUsername" required autocomplete="username" autocapitalize="none" spellcheck="false" minlength="3" maxlength="32" pattern="[A-Za-z0-9][A-Za-z0-9._-]{2,31}" placeholder="keluarga" /><small>Ini nama pengguna untuk login Layar Rumah. Bawaan: keluarga. Boleh diganti, contoh Taufiqul.</small></label>
                    <label>Kata sandi keluarga<input class="field" v-model="initialPassword" type="password" required autocomplete="new-password" minlength="8" maxlength="128" /><small>Login memakai nama pengguna di atas + kata sandi ini. Minimal 8 karakter.</small></label>
                    <label>Kata sandi admin<input class="field" v-model="adminPassword" type="password" required autocomplete="new-password" minlength="8" maxlength="128" /><small>Untuk halaman admin sesudah login keluarga. Wajib berbeda dari kata sandi keluarga.</small></label>
                    <label>Folder media cadangan di HOME<input class="field" v-model="mediaFolder" required autocomplete="off" maxlength="200" placeholder="Files" /><small>Admin dapat memilih video dari File Manager di HOME dan volume data terdaftar. Folder ini hanya-baca, untuk koleksi lama dan saat File Manager tidak tersedia. Image dibangun lokal saat pemasangan, perlu internet.</small></label>
                  </template>
                  <label v-if="selected.id==='paperlessngx'||selected.id==='filebrowserquantum'">Kata sandi awal admin {{selected.name}}
                    <input class="field" v-model="initialPassword" type="password" required autocomplete="new-password" minlength="12" maxlength="128" />
                    <small>Gunakan 12–128 karakter ASCII tanpa spasi atau tanda dolar. Simpan kata sandi sebelum memasang.</small>
                  </label>
                  <InstallLimits v-model="limits"/><button class="primary" @click="run(install)">
                    Tinjau pemasangan
                  </button></template
                >
                <p v-else>
                  {{
                    selected.native
                      ? "Biner native belum tersedia di server atau volume HOME belum aktif."
                      : "Pemasangan memerlukan resep terverifikasi, Docker dan volume HOME aktif."
                  }}
                </p></template
              >
              <template v-if="page === 'container'"
                ><p>{{ selected.image }}</p>
                <p>{{ selected.status }}</p>
                <p v-if="selected.recoverable && !selected.managed">
                  HOME berpindah. Mulai akan membuat ulang container di
                  lokasi saat ini; Hentikan hanya merekonsiliasi identitas.
                </p>
                <template v-if="selected.managed || selected.recoverable"
                  ><button
                    v-for="(label, key) in {
                      start: 'Mulai',
                      stop: 'Hentikan',
                      restart: 'Mulai ulang',
                    }"
                    :key="key"
                    @click="run(() => act(key, label))"
                  >
                    {{ label }}
                  </button></template
                >
                <p v-else>Hanya baca</p></template
              >
              <template v-if="schedules"
                ><p>
                  {{ selected.frequency === "Mingguan" ? "Setiap "+(selected.day || "Senin") : selected.frequency }} · {{ selected.clock }} WIB ·
                  {{ selected.result || "Belum dijalankan" }}
                </p>
                <button @click="run(editTime)">Edit jadwal</button
                ><button @click="run(() => schedule('PATCH'))">
                  {{ selected.enabled ? "Jeda" : "Aktifkan" }}</button
                ><button @click="run(() => schedule('POST'))">
                  Jalankan sekarang</button
                ><button @click="run(() => schedule('DELETE'))">
                  Hapus jadwal
                </button></template
              >
              <template v-else-if="page === 'backup'">
                <section v-if="restorePlan" class="restoreReview">
                  <h3>Konfirmasi pemulihan</h3>
                  <small>Sumber</small><strong>{{ selected.name }}</strong>
                  <small>{{restorePlan.mode==="application"?"Data aplikasi akan diganti":restorePlan.mode==="preferences"?"Preferensi aktif akan diganti":"Tujuan baru"}}</small
                  ><strong
                    >{{ restorePlan.destination }}{{ restorePlan.name }}</strong
                  >
                  <p>
                    Data lama tetap disimpan. Ketik ID cadangan untuk
                    melanjutkan.
                  </p>
                  <template v-if="restorePlan.mode==='application'">
                    <p>Semua layanan tetap berhenti setelah pemulihan. Periksa data sebelum menyalakannya kembali.</p>
                    <label>Kata sandi administrator<input type="password" class="field" v-model="password" autocomplete="current-password" /></label>
                    <label>Kode 2FA jika aktif<input class="field" inputmode="numeric" v-model="code" autocomplete="one-time-code" /></label>
                  </template>
                  <code>{{ selected.id }}</code>
                  <input
                    class="field"
                    v-model="restoreCheck"
                    autocomplete="off"
                    placeholder="ID cadangan"
                  />
                  <button
                    class="primary"
                    :disabled="busy || restoreCheck !== selected.id || (restorePlan.mode==='application'&&!password)"
                    @click="run(confirmRestore)"
                  >
                    {{ busy ? "Memulihkan…" : "Pulihkan sekarang" }}
                  </button>
                  <button :disabled="busy" @click="restorePlan = undefined;password=code=''">
                    Batal
                  </button>
                </section>
                <template v-else>
                  <div
                    v-if="selected.bundle && selected.kind === 'database'"
                    class="categories"
                  >
                    <button :aria-pressed="!importDB" @click="importDB = false">
                      Ekstrak ZIP
                    </button>
                    <button :aria-pressed="importDB" @click="importDB = true">
                      Impor otomatis
                    </button>
                  </div>
                  <div class="categories" v-if="selected.bundle && (selected.kind==='files'||selected.kind==='settings')">
                    <button :aria-pressed="!restoreMode" @click="restoreMode=''">Ekstrak ZIP</button>
                    <button :aria-pressed="!!restoreMode" @click="restoreMode=selected.kind==='files'?'files':'preferences'">{{selected.kind==='files'?'Pulihkan ke Files':'Terapkan preferensi'}}</button>
                  </div>
                  <div v-if="selected.appRestore" class="categories">
                    <button :aria-pressed="!restoreMode" @click="restoreMode=''">Ekstrak ZIP</button>
                    <button :aria-pressed="restoreMode==='application'" @click="restoreMode='application'">Pulihkan data aplikasi</button>
                  </div>
                  <p v-if="restoreMode==='application'">Hentikan semua layanan aplikasi dari Container. Data lama disimpan terpisah di /HOME/restore/. Konfigurasi dan akun panel tetap sama.</p>
                  <p v-else-if="restoreMode==='files'">Pulihkan ke folder baru dalam /HOME/Files/. Berkas lama tetap ada.</p>
                  <p v-else-if="restoreMode==='preferences'">Ganti preferensi aktif termasuk batas waktu sesi. Preferensi lama disimpan jika ada. Akun, jadwal dan tujuan tetap sama.</p>
                  <p v-else-if="importDB">
                    Gunakan arsip tepercaya. Impor ke database baru pada profil
                    asal atau awalan kunci baru untuk Redis. Operator perlu
                    mengaktifkan HL_DB_RESTORE.
                  </p>
                  <p v-else>
                    {{
                      selected.bundle
                        ? "Arsip ZIP · Ekstrak ke /HOME/restore/"
                        : "SQLite · Pulihkan ke nama baru"
                    }}
                  </p>
                  <small
                    >{{ readable(selected.bytes) }} · {{ selected.id }}</small
                  ><button
                    @click="
                      run(async () => {
                        await api('backups/' + selected!.id + '/verify', {});
                        message = 'Integritas valid.';
                      })
                    "
                  >
                    Verifikasi</button
                  ><input
                    class="field"
                    v-model="input"
                    :placeholder="
                      restoreMode==='application'?'Nama folder untuk data lama':restoreMode==='preferences'?'Nama salinan preferensi lama':importDB
                        ? 'hl_salinan'
                        : selected.bundle
                          ? 'Nama folder baru'
                          : 'Nama database baru'
                    "
                  /><button
                    class="primary"
                    :disabled="
                      busy ||
                      !input ||
                      (importDB && !/^hl_[a-z][a-z0-9_]{0,45}$/.test(input))
                    "
                    @click="run(restore)"
                  >
                    Pulihkan salinan
                  </button></template
                ></template
              >
            </div>
            <FleetList
              v-else-if="page === 'container'"
              :items="items"
              :reports="reports"
              :logos="logos"
              @select="select"
              @refresh="
                items = $event;
                if (message.startsWith('Docker Engine')) message = '';
              "
            />
            <template v-else>
              <div class="lookup38" v-if="page === 'aplikasi'">
                <label
                  ><svg viewBox="0 0 24 24">
                    <circle cx="10" cy="10" r="7" />
                    <path d="m15 15 6 6" /></svg
                  ><input
                    type="search"
                    v-model="query"
                    placeholder="Cari aplikasi"
                    aria-label="Cari aplikasi"
                /></label>
                <Choice compact label="Urutan" v-model="ordering" :options="['Urutan','A–Z','Z–A']" />
                <button
                  aria-label="Daftar"
                  :aria-pressed="!grid"
                  @click="grid = false"
                >
                  <svg viewBox="0 0 24 24">
                    <path d="M3 5h2m3 0h13M3 12h2m3 0h13M3 19h2m3 0h13" />
                  </svg>
                </button>
                <button
                  aria-label="Kisi"
                  :aria-pressed="grid"
                  @click="grid = true"
                >
                  <svg viewBox="0 0 24 24">
                    <path
                      d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z"
                    />
                  </svg>
                </button>
              </div>
              <div v-else-if="page==='backup'" class="fleet39">
                <div class="lookup38">
                  <label><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg><input type="search" v-model="query" :aria-label="schedules?'Cari jadwal':'Cari cadangan'" :placeholder="schedules?'Cari jadwal':'Cari cadangan'"></label>
                  <Choice compact ordering label="Urutan" :model-value="backupOrder" :options="schedules?['Urutan','Bawaan','Nama A–Z','Waktu','Aktif dahulu']:['Urutan','Terbaru','Terlama','Nama A–Z','Terbesar','Filter cadangan']" @update:model-value="v=>v==='Filter cadangan'?section=v:backupOrder=v"/>
                </div>
              </div>
              <div class="flex" v-else>
                <input
                  class="field"
                  type="search"
                  v-model="query"
                  :placeholder="'Cari ' + titles[page].toLowerCase()"
                  :aria-label="'Cari ' + titles[page].toLowerCase()"
                /><button @click="reverse = !reverse">
                  Urutan {{ reverse ? "↑" : "↓" }}</button
                ><button
                  v-if="page === 'aplikasi'"
                  aria-label="Ubah tampilan"
                  @click="grid = !grid"
                >
                  {{ grid ? "☰" : "▦" }}
                </button>
              </div>
              <div class="categories" v-if="page === 'database'">
                <button @click="begin">Buat SQLite</button
                ><button @click="picker?.click()">Impor SQLite</button
                ><input
                  ref="picker"
                  hidden
                  type="file"
                  accept=".db,.sqlite"
                  @change="run(() => importFile($event))"
                />
              </div>
              <div v-if="page === 'backup'" class="categories">
                <button :aria-pressed="!schedules" @click="tab(false)">
                  Cadangan</button
                ><button :aria-pressed="schedules" @click="tab(true)">
                  Jadwal
                </button>
              </div>
              <button v-if="page==='backup' && !schedules && backupFilter!=='Semua'" aria-label="Hapus filter" @click="backupFilter='Semua'">{{ backupFilter }} ×</button>
              <div class="categories" v-else-if="groups.length > 1">
                <button
                  v-for="g in groups"
                  :key="g"
                  :aria-pressed="category === g"
                  @click="category = g!"
                >
                  {{ g }}
                </button>
              </div>
              <h3 class="groupTitle" v-if="page === 'database'">
                {{ page === "database" ? "SQLite" : "Cadangan" }}
              </h3>
              <div v-if="page === 'aplikasi'" class="report38">
                <span>{{
                  Object.keys(reports).length
                    ? totalChanges +
                      " aplikasi dengan update" +
                      (Object.values(reports).some(
                        (r) => r.status === "Gagal diperiksa",
                      )
                        ? " · Sebagian gagal"
                        : "")
                    : "Belum ada hasil pemeriksaan"
                }}</span><button @click="section = 'Laporan Docker'">
                  Laporan Docker ›
                </button>
              </div>
              <div :class="{ tileset: grid }">
                <div
                  v-for="x in list"
                  :key="x.id"
                  class="entry"
                  role="button"
                  tabindex="0"
                  @click="select(x)"
                  @keydown.enter="select(x)"
                  @keydown.space.prevent="select(x)"
                >
                  <img v-if="logos[x.name]" :src="logos[x.name]" alt="" /><span
                    class="symbol"
                    v-else
                    >{{
                      page === "aplikasi"
                        ? "Q"
                        : page === "backup"
                          ? "↶"
                          : page === "database"
                            ? "▤"
                            : "⬡"
                    }}</span
                  >
                  <span class="label"
                    >{{ x.name
                    }}<small class="change38" v-if="changed(x)">↑ Update</small
                    ><small
                      v-else-if="
                        checks(x).some((r) => r.status === 'Gagal diperiksa')
                      "
                      >Gagal diperiksa</small
                    ><small v-if="x.at"
                      >{{ new Date(x.at * 1000).toLocaleString("id-ID") }} ·
                      {{ readable(x.bytes)
                      }}<span v-if="x.protected"> · Dilindungi</span></small
                    ><small v-if="x.frequency"
                      >{{ x.frequency === "Mingguan" ? "Setiap "+(x.day || "Senin") : x.frequency }} · {{ x.clock }} WIB ·
                      {{ x.enabled ? "Aktif" : "Dijeda" }}</small
                    ><small v-if="x.state">{{ x.image }}</small></span
                  >
                  <span v-if="page === 'aplikasi' && x.installed" @click.stop><VisitProject :project="x.id" /></span>
                  <span
                    v-if="page === 'aplikasi'"
                    :class="['badge', { ok: x.installed }]"
                    >{{
                      x.installed
                        ? "✓ Terpasang"
                        : x.ready
                          ? "＋ Pasang"
                          : "Detail"
                    }}</span><span
                    v-else-if="page === 'backup'"
                    aria-label="Detail"
                    >•••</span
                  ><span v-else>{{ x.state || "›" }}</span>
                </div>
              </div>
              <p v-if="!list.length && !busy && !message && !(page==='backup' && backupTask)">Tidak ada hasil.</p>
            </template>
          </div>
        </div>
      </template>
    </main>
  </Teleport>
</template>
