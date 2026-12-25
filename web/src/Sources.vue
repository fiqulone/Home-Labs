<script setup lang="ts">
import Choice from "./Choice.vue";
import { askText, approve } from "./decision";
import { ref, onMounted } from "vue";
import { request, remove } from "./service";
type Source = {
  id: string;
  name: string;
  engine: string;
  host: string;
  port: number;
  connected: boolean;
};
type CatalogItem = {
 name:string;
 kind:string;
 schema?:string;
 sample?:{columns:string[];rows:(string|null)[][];more:boolean;start:number};
};
type Entry = {
  name: string;
  id?: string;
  keyId?: string;
  acl?: {name:string;rights:string[]}[];
  managed?: boolean;
  targetId?: string;
  access?: string;
  type?: string;
  bytes?: number;
  ttl?: number;
  count?: number;
  charset?: string;
  collation?: string;
  tables?: number;
  objects?: CatalogItem[];
  offset?: number;
  more?: boolean;
  host?: string;
  owner?: string;
  roles?: { db: string; role: string }[];
};
const keyType=ref("String");
const cursor = ref("0");
const sources = ref<Source[]>([]),
  source = ref<Source>(),
  rows = ref<Entry[]>([]),
  message = ref(""),
  busy = ref(false),
  mode = ref(""),
  name = ref(""),
  value = ref(""),
  target = ref(""),
  access = ref("CONNECT"),
  ttl = ref(0);
const form = ref({
  engine: "postgresql",
  name: "",
  host: "127.0.0.1",
  port: 5432,
  manager: { username: "", password: "" },
});
async function work(fn: () => Promise<void>) {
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
const path = () => "databases/" + source.value!.id;
async function refresh() {
  source.value = undefined;
  mode.value = "";
  sources.value = (await request("databases/discovery", {})).filter(
    (s: Source) => s.id !== "sqlite",
  );
}
const props=defineProps<{ initial?:string }>();
onMounted(() => work(async()=>{
  await refresh();
  if(!props.initial) return;
  source.value=sources.value.find(x=>x.id===props.initial);
  if(!source.value) throw Error("Profil tidak ditemukan.");
  if(source.value.connected) await list(source.value.engine==="redis"?"keys":"catalogs");
  else mode.value="connect";
}));
const admin=ref(""),otp=ref(""),editable=ref(false);
async function verifyAcl(){
 if(source.value?.engine!=="redis")return;
 try{
  await request("security/reauthenticate",{currentPassword:admin.value,code:otp.value});
 }finally{admin.value=otp.value=""}
}
async function list(tab: string) {
  admin.value=otp.value="";editable.value=false;
  mode.value = tab;
  access.value = source.value?.engine === "postgresql" ? "CONNECT" : "read";
  name.value = value.value = target.value = "";
  rows.value = [];
  const data = await request(path() + "/" + tab);
  rows.value = data.items || data;
  editable.value=!!data.editable;
  cursor.value = data.nextCursor || "0";
}
async function objects(row: Entry, offset = 0) {
  const info = await request(path() + "/catalogs/" + encodeURIComponent(row.name) + "?objects=1&offset=" + offset);
  row.objects = info.objects;
  row.offset = offset;
  row.more = info.more;
}
async function previewObject(row: Entry, item: CatalogItem, start=0) {
  const params=new URLSearchParams({objects:"1",offset:String(row.offset||0),object:item.name,schema:item.schema||"",start:String(start)});
  const data=await request(path()+"/catalogs/"+encodeURIComponent(row.name)+"?"+params);
  for(const entry of row.objects||[]) entry.sample=undefined;
  item.sample=data;
}
async function exportProfile(targetId=""){
 const base=path();
 const result=await request(base+"/exports",{targetId});
 const anchor=document.createElement("a");
 anchor.href="/_core/"+base+"/exports/"+encodeURIComponent(result.exportId)+"/download";
 anchor.download=(targetId||"redis")+".zip";
 anchor.click();
 message.value="Arsip ekspor siap. Tautan privat berlaku sepuluh menit.";
}
async function backupProfile(targetId=""){
 const sourceId="db:"+source.value!.id+(targetId?":"+targetId:"");
 const plan=await request("backups/validate",{sourceId});
 if(!await approve("Cadangkan "+source.value!.name+" · "+(targetId||"kunci hl_")+" sekarang?"))return;
 const job=await request("backups",{sourceId,planId:plan.planId},"POST",{Prefer:"respond-async"});
 localStorage.setItem("hl-backup-job",job.jobId);
 message.value="Pencadangan dimulai. Buka Backup untuk memeriksa hasil.";
}
async function importProfile(){
 const base=path();
 const backupId=await askText("ID arsip terdaftar dari Backup untuk profil ini");
 if(!backupId)return;
 const name=await askText(source.value?.engine==="redis"?"Awalan baru untuk kunci, dimulai hl_":"Nama database baru, dimulai hl_");
 if(!name)return;
 const plan=await request(base+"/imports",{backupId,name});
 if(await askText("Impor ke "+plan.destination+name+"? Ketik ID cadangan untuk melanjutkan.",backupId)!==backupId)return;
 const result=await request(base+"/imports",{backupId,name,planId:plan.planId,confirmName:backupId});
 if(!result.imported)throw Error("Impor belum terkonfirmasi.");
 await list(mode.value);
 message.value="Impor selesai ke "+name+".";
}
async function nextKeys() {
  const base = path();
  const page = await request(
    base + "/keys?cursor=" + encodeURIComponent(cursor.value),
  );
  if (mode.value !== "keys" || !source.value || path() !== base) return;
  const all = new Map(rows.value.map((r) => [r.name, r]));
  for (const row of page.items) all.set(row.name, row);
  rows.value = Array.from(all.values());
  cursor.value = page.nextCursor;
}
async function checkAcl(row: Entry) {
  row.acl = undefined;
  const result = await request(path() + "/users?targetId=" + encodeURIComponent(row.name));
  row.acl = result.items;
}
async function keyInfo(row: Entry) {
  const entry = await request(path() + "/keys/" + row.name);
  row.bytes = entry.bytes;
  row.ttl = entry.ttl;
  row.type=entry.type;row.count=entry.count;
}
async function connect(test: boolean) {
  if (source.value) {
    await request(
      path() + "/profile",
      { manager: form.value.manager, endpointId: source.value.id },
      source.value.connected ? "PATCH" : "POST",
    );
  } else
    await request(
      test ? "databases/connection-tests" : "databases",
      form.value,
    );
  if (test) {
    message.value = "Koneksi berhasil.";
    return;
  }
  form.value.manager.password = "";
  await refresh();
}
async function add() {
  const base = path() + "/" + mode.value;
  if (mode.value === "catalogs") {
    const plan = await request(base + "/validate", { name: name.value });
    if (!await approve("Buat database " + name.value + " tanpa akun baru?")) return;
    await request(base, { planId: plan.planId, name: name.value });
  } else if (mode.value === "keys")
    await request(base, {
      name: name.value,
      value: value.value,
      ttlSeconds: ttl.value,
      type:keyType.value.toLowerCase(),
    });
  else {
    if(source.value?.engine==="redis" && !await approve("Buat akun "+name.value+" untuk key "+target.value+"?"))return;
    await verifyAcl();
    await request(base, {
      username: name.value,
      password: value.value,
      targetId: target.value,
      rights: [access.value],
    });
  }
  await list(mode.value);
}
async function role(user: string, action: string) {
  const data = {
    targetId: target.value,
    rights: [access.value],
    confirmName: user,
    newPassword: action === "reset" ? value.value : "",
  };
  const base = path() + "/users/" + user;
  if (action === "test") {
    if (!value.value || !target.value)
      throw Error("Isi database tujuan dan kata sandi pengguna.");
    await request(path() + "/connection-tests", {
      accountType: "application",
      userId: user,
      password: value.value,
      targetId: target.value,
    });
    value.value = "";
    message.value = "Koneksi berhasil ke " + target.value;
    return;
  }
  if (action === "reset") {
    if (!value.value || !await approve("Ganti kata sandi " + user + "?")) return;
    await verifyAcl();
    await request(base + "/password-reset", data);
  } else {
    if (!/^hl_[a-z][a-z0-9_]*$/.test(target.value))
      throw Error("Isi nama tujuan hl_.");
    if (
      action === "DELETE" &&
      await askText("Ketik " + user + " untuk mencabut izin.", user) !== user
    )
      return;
    if(source.value?.engine==="redis" && action!=="DELETE"&&!await approve("Terapkan "+access.value+" untuk "+user+" pada "+target.value+"?"))return;
    await verifyAcl();
    await request(
      base + "/grants" + (action === "POST" ? "" : "/" + target.value),
      data,
      action,
    );
  }
  await list("users");
  message.value = "Perubahan disimpan.";
}
async function disconnect() {
  if (await approve("Lepas profil tanpa menghapus data?")) {
    await request(path() + "/profile", undefined, "DELETE");
    await refresh();
  }
}
async function drop(row: Entry) {
  if (await remove(path() + "/" + mode.value + "/" + (row.id || row.keyId)))
    await list(mode.value);
}
</script>
<template>
  <p role="status" class="msg" v-if="busy || message">
    {{ busy ? "Memproses…" : message }}
  </p>
  <template v-if="!mode">
    <button
      class="entry"
      v-for="s in sources"
      :key="s.id"
      @click="
        source = s;
        work(async () => {
          if (s.connected)
            await list(s.engine === 'redis' ? 'keys' : 'catalogs');
          else mode = 'connect';
        });
      "
    >
      <span class="label"
        >{{ s.name
        }}<small>{{ s.engine }} · {{ s.host }}:{{ s.port }}</small></span
      >{{ s.connected ? "Buka" : "Hubungkan" }}
    </button>
    <button
      class="primary"
      @click="
        source = undefined;
        mode = 'connect';
      "
    >
      ＋ Hubungkan server
    </button>
  </template>
  <template v-else>
    <button @click="work(refresh)">← Semua sumber</button>
    <form
      v-if="mode === 'connect'"
      @submit.prevent="work(() => connect(false))"
    >
      <template v-if="!source">
        <Choice label="Mesin database" v-model="form.engine" :options="['PostgreSQL','MySQL','MariaDB','MongoDB','Redis'].map(label=>({label,value:label.toLowerCase()}))" @change="form.port=form.engine==='redis'?6379:form.engine==='mongodb'?27017:form.engine==='postgresql'?5432:3306" />
        <input
          class="field"
          v-model="form.name"
          required
          placeholder="Nama sumber"
        />
        <label>Host<input class="field" v-model="form.host" required /></label>
        <label
          >Port<input
            class="field"
            type="number"
            v-model.number="form.port"
            required
        /></label>
      </template>
      <input
        class="field"
        placeholder="Pengelola"
        v-model="form.manager.username"
        autocomplete="off"
      />
      <input
        class="field"
        type="password"
        autocomplete="new-password"
        v-model="form.manager.password"
        required
        placeholder="Kata sandi pengelola"
      />
      <button v-if="!source" type="button" @click="work(() => connect(true))">
        Uji koneksi</button
      ><button class="primary">Hubungkan</button>
    </form>
    <template v-else>
      <h3>{{ source?.name }}</h3>
      <div
        class="categories"
        v-if="
          source?.engine === 'redis' ||
          (source?.engine === 'postgresql' ||
            source?.engine === 'mongodb' ||
            source?.host === '127.0.0.1')
        "
      >
        <button
          v-for="(label, key) in source?.engine==='redis'?{keys:'Key',users:'ACL'}:{ catalogs: 'Database', users: 'Pengguna' }"
          :key="key"
          :aria-pressed="mode === key"
          @click="work(() => list(key))"
        >
          {{ label }}
        </button>
      </div>
      <div class="categories" v-if="mode === 'catalogs' || mode === 'keys'">
        <button :disabled="busy" @click="work(importProfile)">Impor dari Backup</button>
        <template v-if="mode === 'keys'">
          <button :disabled="busy" @click="work(() => exportProfile())">Ekspor hl_</button>
          <button :disabled="busy" @click="work(() => backupProfile())">Backup hl_</button>
        </template>
      </div>
      <template v-if="mode==='users'&&source?.engine==='redis'">
        <small v-if="!editable">Hanya baca. Pengelolaan memerlukan Redis lokal dan HL_REDIS_ACL=1.</small>
        <template v-else>
          <small>Satu key persis per akun. Baca mengizinkan GET, tulis menambahkan SET. Cabut menonaktifkan akun.</small>
          <input class="field" v-model="admin" type="password" autocomplete="off" placeholder="Kata sandi administrator panel"/>
          <input class="field" v-model="otp" inputmode="numeric" autocomplete="one-time-code" placeholder="Kode 2FA jika aktif"/>
        </template>
      </template>
      <form v-if="mode!=='users'||source?.engine!=='redis'||editable" @submit.prevent="work(add)">
        <input
          class="field"
          v-model="name"
          placeholder="Nama berawalan hl_"
          required
        />
        <template v-if="mode === 'users'"
          ><input
            class="field"
            v-model="target"
            :placeholder="source?.engine==='redis'?'Nama key persis hl_':'Database tujuan hl_'"
            required
          /><Choice label="Hak akses" v-model="access" :options="source?.engine==='postgresql'?['CONNECT','TEMPORARY','CREATE']:[{value:'read',label:'Baca'},{value:'readWrite',label:'Baca dan tulis'}]" /></template
        >
        <Choice v-if="mode==='keys'" label="Tipe" v-model="keyType" :options="['String','List','Set']" />
        <input
          v-if="mode !== 'catalogs'" :required="mode==='keys'"
          class="field"
          v-model="value"
          :type="mode === 'users' ? 'password' : 'text'"
          :placeholder="
            mode === 'users'
              ? 'Kata sandi baru · minimal 12 karakter'
              : 'Nilai awal'
          "
        />
        <label v-if="mode === 'keys'"
          >TTL dalam detik<input
            class="field"
            type="number"
            min="0" max="31536000"
            v-model.number="ttl"
        /></label>
        <button class="primary">
          Buat
          {{
            mode === "keys" ? "key" : mode === "users" ? "pengguna" : "database"
          }}
        </button>
      </form>
      <button v-if="mode === 'keys' && cursor !== '0'" @click="work(nextKeys)">
        Muat key berikutnya
      </button>
      <div class="entry" v-for="row in rows" :key="row.name">
        <div class="label">
          {{ row.name
          }}<small
            >{{ row.owner || row.type
            }}<template v-if="mode === 'keys'">
              ·
              {{ (row.ttl ?? -1) < 0 ? "Tanpa kedaluwarsa" : row.ttl + " detik"
              }}<template v-if="row.bytes !== undefined">
                · {{ row.bytes }} B<span v-if="row.count!==undefined"> · {{row.count}} anggota</span></template
              ><button @click="work(() => keyInfo(row))">
                Detail
              </button>
              <button v-if="row.bytes!==undefined" :disabled="busy" @click="work(()=>checkAcl(row))">Periksa ACL</button>
              <template v-if="row.acl">
                <small v-if="!row.acl.length">Tidak ada akun aplikasi hl_.</small>
                <small v-else>Izin perintah pada key ini</small>
                <small v-for="user in row.acl" :key="user.name">{{user.name}} · {{user.rights.join(", ") || "GET dan SET ditolak"}}</small>
              </template></template
            ></small
          ><small v-if="row.charset"
            >{{ row.tables }} tabel · {{ row.bytes }} B · {{ row.charset }} ·
            {{ row.collation }}</small
          ><small v-if="row.host">Host {{ row.host }}</small
          ><small v-for="(grant, index) in row.roles" :key="index"
            >{{ grant.db }} · {{ grant.role }}</small
          >
          <template v-if="mode === 'catalogs' && /^hl_[a-z][a-z0-9_]{0,45}$/.test(row.name)">
            <button :disabled="busy" @click="work(() => exportProfile(row.name))">Ekspor</button>
            <button :disabled="busy" @click="work(() => backupProfile(row.name))">Backup</button>
            <button :aria-expanded="!!row.objects" @click="row.objects ? row.objects = undefined : work(() => objects(row))">
              {{ row.objects ? 'Tutup' : source?.engine === 'mongodb' ? 'Koleksi' : 'Tabel' }}
            </button>
            <template v-if="row.objects">
              <small v-if="!row.objects.length">Belum ada objek yang terlihat.</small>
              <template v-for="item in row.objects" :key="JSON.stringify([item.schema,item.name])">
                <small>{{ item.kind }} · {{ item.schema ? item.schema + '.' : '' }}{{ item.name }}</small>
                <button v-if="(item.kind==='Tabel' && (source?.engine!=='postgresql'||item.schema==='public'))||(item.kind==='Koleksi'&&!item.name.startsWith('system.'))" :disabled="busy" :aria-expanded="!!item.sample" @click="item.sample ? item.sample=undefined : work(()=>previewObject(row,item))">{{item.sample?'Tutup pratinjau':'Pratinjau'}}</button>
                <section v-if="item.sample" class="sqlPreview">
                  <small>{{item.kind==='Koleksi'?'Maksimal 2.048 karakter per dokumen':'Maksimal 256 karakter per nilai'}} · Hanya baca</small>
                  <div tabindex="0">
                    <table><thead><tr><th v-for="column in item.sample.columns" :key="column">{{column}}</th></tr></thead>
                    <tbody><tr v-for="(line,i) in item.sample.rows" :key="i"><td v-for="(value,j) in line" :key="j">{{value??'NULL'}}</td></tr></tbody></table>
                  </div>
                  <small v-if="!item.sample.rows.length">Tidak ada baris.</small>
                  <button v-if="item.sample.start" :disabled="busy" @click="work(()=>previewObject(row,item,item.sample!.start-25))">Sebelumnya</button>
                  <button v-if="item.sample.more" :disabled="busy" @click="work(()=>previewObject(row,item,item.sample!.start+25))">Berikutnya</button>
                </section>
              </template>
              <button v-if="row.offset" @click="work(() => objects(row, (row.offset || 0) - 50))">Sebelumnya</button>
              <button v-if="row.more" @click="work(() => objects(row, (row.offset || 0) + 50))">Berikutnya</button>
            </template>
          </template>
          <small v-if="mode==='users'&&source?.engine==='redis'">{{row.managed?(row.targetId?row.targetId+' · '+row.access:'Akses dicabut'):'Di luar pengelolaan panel'}}</small>
          <template v-if="mode === 'users' && (source?.engine!=='redis'||(editable&&row.managed))"
            ><button
              v-for="(label, key) in {
                POST: 'Beri akses',
                PATCH: 'Ubah',
                DELETE: 'Cabut',
                reset: 'Ganti sandi',
                test: 'Uji koneksi',
              }"
              :key="key"
              :disabled="busy || (source?.engine==='redis' && (key==='POST'?!!row.targetId:key!=='reset'&&!row.targetId))"
              @click="work(() => role(row.name, key))"
            >
              {{ label }}
            </button></template
          >
        </div>
        <button
          v-if="
            mode !== 'users' &&
            row.name.startsWith('hl_') &&
            (source?.engine === 'postgresql' || source?.engine === 'redis' || row.managed)
          "
          @click="work(() => drop(row))"
        >
          Hapus
        </button>
      </div>
      <button @click="work(disconnect)">Putuskan profil</button>
    </template></template
  >
</template>
