<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { request } from "./service";
type Limits = {cpuMax:number;ramMaxMiB:number;revision:string};
type Capacity = {allocatableCpu:number;allocatableRamMiB:number;totalCpu:number;totalRamMiB:number;revision:string};
const {prefix="",caption="utama"}=defineProps<{prefix?:string;caption?:string}>();
const model=defineModel<Limits>();
const capacity=ref<Capacity>();
const failed=ref(false);
const rows=computed(()=>{
 const cap=capacity.value;
 if(!cap)return [];
 return [
 {key:"cpuMax" as const,title:"CPU",max:cap.allocatableCpu,total:cap.totalCpu,step:.25,path:"M5 5h14v14H5zM9 9h6v6H9zM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3m14-6h3m-3 6h3"},
 {key:"ramMaxMiB" as const,title:"RAM",max:cap.allocatableRamMiB,total:cap.totalRamMiB,step:128,path:"M2 6h20v11H2zM6 10v3m4-3v3m4-3v3m4-3v3M5 17v2m4-2v2m6-2v2m4-2v2"}
 ];
});
function format(n:number,key:string){
 if(key==="cpuMax")return n.toLocaleString("id-ID")+" vCPU";
 return n>=1024?(n/1024).toLocaleString("id-ID")+" GiB":n+" MiB";
}
async function load(){
 failed.value=false;
 try {
  const c:Capacity=await request("resources");
  if(!c||c.allocatableCpu<.25||c.allocatableRamMiB<128)throw Error();
  capacity.value=c;
  if(model.value&&model.value.revision!==c.revision){model.value=undefined;failed.value=true}
 } catch {failed.value=true}
}
function toggle(){
 const c=capacity.value;
 if(!c)return;
 model.value=model.value?undefined:{cpuMax:c.allocatableCpu,ramMaxMiB:c.allocatableRamMiB,revision:c.revision};
}
onMounted(load);
</script>
<template>
 <div class="fields">
  <p v-if="failed">Periksa kembali kapasitas server. <button type="button" @click="load">Muat ulang</button></p>
  <div class="limits" v-if="capacity">
   <section class="serverBudget" aria-label="Kapasitas server">
    <h3>Dapat dialokasikan</h3>
    <div><div v-for="row in rows" :key="row.key"><span>{{row.title}}</span><strong>{{format(row.max,row.key)}}</strong><small>dari {{format(row.total,row.key)}}</small></div></div>
   </section>
   <button type="button" :aria-pressed="!!model" @click="toggle">{{model?'Gunakan pengaturan bawaan':'Atur batas CPU dan RAM'}}</button>
   <template v-if="model">
    <div class="limitRow" v-for="r in rows" :key="r.key">
     <label :for="prefix+r.key"><svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path :d="r.path"/></svg>Batas {{r.title}}<output :for="prefix+r.key">{{format(model[r.key],r.key)}}</output></label>
     <div class="rail">
      <button type="button" :disabled="model[r.key]<=r.step" :aria-label="'Kurangi '+r.title" @click="model[r.key]-=r.step"><span>−</span></button>
      <input type="range" :id="prefix+r.key" :min="r.step" :max="r.max" :step="r.step" v-model.number="model[r.key]" :aria-valuetext="format(model[r.key],r.key)" :style="{'--pct':(r.max===r.step?100:(model[r.key]-r.step)*100/(r.max-r.step))+'%'}">
      <button type="button" :disabled="model[r.key]>=r.max" :aria-label="'Tambah '+r.title" @click="model[r.key]+=r.step"><span>+</span></button>
     </div>
     <div class="limitEnds"><span>{{format(r.step,r.key)}}</span><span>{{format(r.max,r.key)}}</span></div>
    </div>
    <small>Berlaku untuk container {{caption}}.</small>
   </template>
  </div>
 </div>
</template>
