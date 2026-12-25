<script setup lang="ts">
import Choice from "./Choice.vue";
import { ref, onMounted } from "vue";
import { request } from "./service";
import { approve } from "./decision";
const props=defineProps<{section:string}>();
const emit=defineEmits<{open:[name:string];edit:[id:string]}>();
const keep=ref("7"),busy=ref(false),loaded=ref(false),revision=ref(0);
const plans=ref<{id:string;name:string;retention:number}[]>([]);
async function save(){
 if(busy.value||!loaded.value)return;
 busy.value=true;
 try{
  const result=await request("settings",{backupRetention:Number(keep.value),revision:revision.value},"PATCH");
  revision.value=result.preferences.revision;
  emit("open","Pengaturan Backup");
 }catch(e){status.value=(e as Error).message;try{const current=(await request("settings")).preferences;keep.value=String(current.backupRetention);revision.value=current.revision}catch{}}
 finally{busy.value=false}
}
async function detach(id:string){
 if(await approve("Lepas tujuan ini? Berkas yang sudah disalin tetap tersimpan."))await change("/"+id,"DELETE");
}
const volumes = ref<
    {
      id: string;
      kind?: string;
      status: string;
      ready: boolean;
      availableBytes: number;
    }[]
  >([]),
  volume = ref("home");
const targets = ref<
    { volumeId?: string; id: string; name: string; enabled: boolean }[]
  >([]),
  logs = ref<{ action: string; name: string; at: number }[]>([]),
  name = ref(""),
  status = ref("");
async function change(path = "", method = "GET", data?: object) {
  try {
    if (path) {
      const x = await request("backups/targets" + path, data, method);
      status.value =
        x.availableBytes != null
          ? Math.round(x.availableBytes / 1048576) + " MiB tersedia"
          : "Disimpan.";
    }
    volumes.value = await request("storage/volumes");
    targets.value = await request("backups/targets");

  } catch (e) {
    status.value = (e as Error).message;
  }
}
async function add() {
  try {
    await request("backups/targets", {
      name: name.value,
      enabled: true,
      volumeId: volume.value,
    });
    name.value = "";
    await change();
  } catch (e) {
    status.value = (e as Error).message;
  }
}
onMounted(async()=>{
 try{
  if(props.section==="Tujuan penyimpanan")await change();
  if(props.section==="Riwayat aktivitas")logs.value=await request("backups/activities");
  if(props.section==="Retensi versi"){
   const current=(await request("settings")).preferences;keep.value=String(current.backupRetention);revision.value=current.revision;
   plans.value=await request("backups/schedules");
  }
  loaded.value=true;
 }catch(e){status.value=(e as Error).message}
});
</script>
<template>
  <p v-if="status" role="status">{{status}}</p>
  <template v-if="section==='Pengaturan Backup'">
    <h3 class="groupTitle">Penyimpanan</h3>
    <button class="entry" @click="emit('open','Tujuan penyimpanan')"><span class="label">Tujuan penyimpanan</span>›</button>
    <div class="entry"><span class="label">Tujuan utama</span>Lokal</div>
    <div class="entry"><span class="label">Folder lokal</span>/HOME/backup/</div>
    <h3 class="groupTitle">Pencadangan</h3>
    <button v-for="name in ['Retensi versi','Riwayat aktivitas']" :key="name" class="entry" @click="emit('open',name)"><span class="label">{{name}}</span>›</button>
  </template>
  <template v-else-if="section==='Retensi versi'&&loaded">
    <h3 class="groupTitle">Jadwal baru</h3>
    <label>Jumlah versi yang disimpan<Choice label="Jumlah versi yang disimpan" v-model="keep" :options="['3','5','7','14','30']"/></label>
    <p>Versi lama dibersihkan setelah cadangan baru lolos verifikasi. Versi yang dilindungi tetap disimpan.</p>
    <button class="primary" :disabled="busy" @click="save">{{busy?'Menyimpan…':'Simpan'}}</button>
    <h3 class="groupTitle">Jadwal yang sudah ada</h3>
    <button v-for="plan in plans" :key="plan.id" class="entry" @click="emit('edit',plan.id)"><span class="label">{{plan.name}} · {{plan.retention}} versi</span>›</button>
    <p v-if="!plans.length">Belum ada jadwal.</p>
  </template>
  <template v-else-if="section==='Tujuan penyimpanan'">
  <p>
    Salinan utama tetap di HOME. Pilih drive atau NAS terdaftar untuk menyimpan
    salinan tambahan.
  </p>
  <Choice label="Volume tujuan" v-model="volume" :options="volumes.map(v=>({value:v.id,disabled:!v.ready,label:v.id+' · '+(v.kind||'Volume')+' · '+(v.ready?Math.round(v.availableBytes/1048576)+' MiB tersedia':v.status)}))" />
  <form class="flex" @submit.prevent="add">
    <input
      class="field"
      required
      v-model="name"
      placeholder="Nama tujuan"
    /><button>Tambah</button>
  </form>

  <div v-for="x in targets" class="entry" :key="x.id">
    <span class="label"
      >{{ x.name
      }}<small
        >{{ x.volumeId || "home" }} ·
        {{
          volumes.find((v) => v.id === (x.volumeId || "home"))?.status
        }}</small
      ></span
    ><button @click="change('/' + x.id + '/test', 'POST', {})">Uji</button
    ><template v-if="x.id !== 'local'"
      ><button
        @click="change('/' + x.id, 'PATCH', { ...x, enabled: !x.enabled })"
      >
        {{ x.enabled ? "Jeda" : "Aktifkan" }}</button
      ><button @click="detach(x.id)">Lepas</button></template
    >
  </div>
  </template>
  <template v-else-if="section==='Riwayat aktivitas'&&loaded">
  <p v-if="!logs.length">Belum ada aktivitas.</p>
  <div v-for="x in logs" class="entry">
    <span class="label"
      >{{ x.action }} · {{ x.name
      }}<small>{{
        x.at ? new Date(x.at * 1000).toLocaleString("id-ID") : ""
      }}</small></span
    >
  </div>
  </template>
  <p v-else-if="!status" role="status">Memuat…</p>
</template>
