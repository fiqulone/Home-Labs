<script setup lang="ts">
import {ref,watch} from 'vue';
import {request} from './service';
const props=defineProps<{project:string}>();
const href=ref('');
watch(()=>props.project,async (project,_,cleanup)=>{
 let current=true;
 cleanup(()=>{current=false});
 href.value='';
 try {
 const rows:{name:string;visitUrl?:string}[]=await request('deployments/active');
 const url=rows.find(x=>x.name===project||x.name==='homelabs-'+project)?.visitUrl;
 if(current&&url&&/^https?:\/\//.test(url))href.value=url;
 }catch{}
},{immediate:true});
</script>
<template><a v-if="href" :href="href" class="visitProject" target="_blank" rel="noopener noreferrer">Visit Projek ↗</a></template>
