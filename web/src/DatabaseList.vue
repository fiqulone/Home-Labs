<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { request } from "./service";
import Choice from "./Choice.vue";
import logos from "./icons.json";

type Source = {
  id:string; name:string; engine:string; available?:boolean; connected?:boolean;
  status:string; count?:number;host?:string;port?:number;
};
const emit = defineEmits<{ open:[id:string] }>();
const engines:Record<string,keyof typeof logos> = { sqlite:"SQLite", mysql:"MySQL", mariadb:"MariaDB", postgresql:"PostgreSQL", mongodb:"MongoDB", redis:"Redis" };
const rows=ref<Source[]>([]), search=ref(""), order=ref("Urutan"), tab=ref("Semua"), error=ref(""), loading=ref(false);
const tabs=["Semua","Terhubung","Terputus"];
let active=true;
const count=(t:string)=>rows.value.filter(x=>t==="Semua" || x.status===t).length;
const list=computed(()=>{
 const q=search.value.trim().toLowerCase();
 const result=rows.value.filter(x=>(tab.value==="Semua" || x.status===tab.value) && (x.name+" "+x.engine).toLowerCase().includes(q));
 if(order.value!=="Urutan") result.sort((a,b)=>a.name.localeCompare(b.name)*(order.value==="A–Z"?1:-1));
 return result;
});
const info=ref("");
async function action(x:Source, choice:string){
 info.value="";
 if(choice==="Kelola"){emit("open",x.id);return}
 if(choice==="Informasi koneksi"){info.value=x.name+" · "+x.host+" · Port "+x.port;return}
 if(choice!=="Uji koneksi"||loading.value)return;
 loading.value=true;
 x.status="Memeriksa…";
 try{
  await request("databases/"+x.id+"/connection-tests",{accountType:"manager"});
  x.status="Terhubung";
 }catch{x.status="Terputus"}
 finally{loading.value=false;info.value=x.name+" · "+x.status}
}
async function scan(){
 info.value="";
 if(loading.value) return;
 error.value="";
 loading.value=true;
 try {
  const source:Source[]=await request("databases/discovery",{});
  rows.value=source.map(x=>({...x,status:x.engine==="sqlite"?(x.available?"Tersedia":"Perlu pemeriksaan"):x.connected?"Memeriksa…":"Perlu koneksi"}));
  for(const x of rows.value) {
   if(!active) return;
   try{
    if(x.engine==="sqlite"){
     if(x.available) x.count=(await request("databases/sqlite/files")).length;
    }else if(x.connected){
     await request("databases/"+x.id+"/connection-tests",{accountType:"manager"});
     x.status="Terhubung";
    }
   }catch{x.status=x.engine==="sqlite"?"Perlu pemeriksaan":"Terputus"}
  }
 }catch(e){error.value=(e as Error).message}
 finally{loading.value=false}
}
onMounted(scan);
onUnmounted(()=>{active=false});
</script>
<template>
  <div class="fleet39 database41">
    <div class="lookup38">
      <label><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg><input type="search" aria-label="Cari database" placeholder="Cari database" v-model="search"></label>
      <Choice compact ordering label="Urutan database" :options="['Urutan','A–Z','Z–A']" v-model="order"/>
    </div>
    <div class="categories">
      <button v-for="t in tabs" :key="t" :aria-pressed="tab===t" @click="tab=t">{{ t }} {{ count(t) }}</button>
    </div>
    <p role="status" v-if="error || !list.length">{{ error || (loading?'Memeriksa…':'Tidak ada hasil.') }}</p>
    <p v-if="info" role="status">{{info}}</p>
    <div class="entry" v-for="x in list" :key="x.id">
      <button class="manage" @click="emit('open',x.id)">
      <img v-if="engines[x.engine]" :src="logos[engines[x.engine]]" alt="">
      <span class="label">{{ x.name }}<small>{{ x.engine==='sqlite'?'Lokal':engines[x.engine] }}{{ x.count!==undefined?' · '+x.count+' berkas':'' }}</small></span>
      <span class="state" :class="{up:x.status==='Terhubung',down:x.status==='Terputus'}">{{ x.status }}</span>
      </button>
      <Choice compact actions :label="'Menu '+x.name" model-value="" :options="x.engine==='sqlite'?['Kelola']:['Kelola','Informasi koneksi',...(x.connected?[{value:'Uji koneksi',label:'Uji koneksi',disabled:loading}]:[])]" @update:model-value="v=>action(x,v)" />
    </div>
    <div class="flex"><small>{{ list.length }} dari {{ rows.length }} sumber</small><span class="push"></span><button :disabled="loading" @click="scan">Deteksi mesin ›</button></div>
  </div>
</template>
<style scoped>
#launch .database41 .entry { min-height:77px; gap:0; padding:0; }
#launch .database41 .manage { display:flex; align-items:center; min-width:0; flex:1; padding:14px 0; min-height:76px; gap:10px; text-align:left; font-size:15px; color:inherit }
#launch .database41 .state::before { content:"";display:inline-block;width:6px;height:6px;background:currentColor;border-radius:50%;margin-right:4px }
#launch .database41 .entry img { width:32px; height:32px; }
#launch .database41 .label { flex:1; min-width:0;font-weight:600;overflow-wrap:anywhere; }
#launch .database41 .state { font-size:11px; font-weight:400; color:var(--hi); max-width:35%; }
#launch .database41 .up { color:var(--ok); }
#launch .database41 .down { color:var(--warn); }
#launch .database41 .flex button { color:var(--hi); font-size:13px; }
</style>
