<script setup lang="ts">
import VisitProject from "./VisitProject.vue";
import { ref, watch, nextTick, computed } from "vue";
import headers from "./headers.json";
const props=defineProps<{job:{state:string;app:string;phase?:string;events?:{elapsed:number;text:string}[];total?:number;completed?:number;cancelable?:boolean;limits?:{cpuMax:number;ramMaxMiB:number}};logo?:string;name:string;status:string;busy:boolean}>();
defineEmits(["cancel","hide"]);
const output=ref<HTMLElement>();
const follow=ref(true);
const lines=computed(()=>props.job.events||[]);
function stamp(n:number){
 return [Math.floor(n/60),n%60].map(v=>String(v).padStart(2,"0")).join(":");
}
function latest(){
 if(output.value)output.value.scrollTop=output.value.scrollHeight;
 follow.value=true;
}
function scroll(){
 const el=output.value;
 if(el)follow.value=el.scrollHeight-el.scrollTop-el.clientHeight<12;
}
watch(lines,async()=>{if(follow.value){await nextTick();latest()}},{immediate:true});
function save(){
 const log=[props.name,...lines.value.map(x=>stamp(x.elapsed)+" "+x.text),props.status];
 const a=document.createElement("a");
 a.href=URL.createObjectURL(new Blob([log.join("\n")],{type:"text/plain"}));
 a.download="instalasi-"+props.job.app+".txt";
 a.click();
 setTimeout(()=>URL.revokeObjectURL(a.href),1000);
}
</script>
<template>
<header class="bar"><div class="wrap flex"><button aria-label="Kembali" @click="$emit('hide')" v-html="headers.back"></button><h2>Terminal instalasi</h2></div></header>
<div class="body"><div class="wrap">
<div class="hero flex"><img v-if="logo" class="aico" :src="logo" alt=""><div><h1>{{name}}</h1><small>{{job.state==="running"?job.phase:status}}</small></div><span v-if="job.total" id="deployStep">{{job.completed}}/{{job.total}}</span></div>
<VisitProject v-if="job.state==='ready'" :project="job.app" />
<div class="progress" role="progressbar" aria-label="Tahap instalasi selesai" :aria-valuemax="job.total" :aria-valuenow="job.completed"><i :style="{width:100*(job.completed||0)/(job.total||1)+'%'}"></i></div>
<div class="termBox">
<div class="termTop"><svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m4 5 7 7-7 7m9 0h7"/></svg>{{["qucloud","networkserver","vpnmanager"].includes(job.app)?"Layanan native":"docker compose"}}<button aria-label="Unduh log instalasi" @click="save"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3v12m-5-5 5 5 5-5M4 17v4h16v-4"/></svg> Log</button></div>
<div ref="output" role="log" aria-label="Log instalasi" tabindex="0" class="log" @scroll="scroll">
<div v-if="job.limits"><time>00:00</time><span>{{job.limits.cpuMax}} vCPU · {{job.limits.ramMaxMiB}} MiB</span></div>
<div v-for="(line,i) in lines" :key="i" :class="{work:i===lines.length-1&&job.state==='running',end:i===lines.length-1&&job.state==='ready'}"><time>{{stamp(line.elapsed)}}</time><span>{{line.text}}</span></div>
</div>
<div class="termBottom"><span>{{stamp(lines[lines.length-1]?.elapsed||0)}} · {{lines.length}} baris</span><button :aria-pressed="follow" @click="latest">{{follow?"✓ Ikuti log":"↓ Ke terbaru"}}</button></div>
</div></div></div>
<div class="foot"><div class="wrap flex"><small role="status">{{status}}</small><button v-if="job.cancelable&&job.state==='running'" :disabled="busy" @click="$emit('cancel')">Batalkan</button><button class="cta" @click="$emit('hide')">{{job.state==="running"?"Minimalkan":"Kembali"}}</button></div></div>
</template>
