<script setup lang="ts">
defineProps<{conflicts:Set<string>;ports:{server:number;container:number;protocol:"tcp"|"udp"}[]}>();
</script>
<template>
  <div v-for="(entry,index) in ports" :key="index">
    <div class="customPorts">
      <label>Server<input required class="field" type="number" min="1024" max="65535" v-model.number="entry.server" :aria-invalid="conflicts.has(entry.server+'/'+entry.protocol)"/></label>
      <label>Container<input required class="field" type="number" min="1" max="65535" v-model.number="entry.container"/></label>
      <label>Protokol<button type="button" class="field" @click="entry.protocol=entry.protocol==='tcp'?'udp':'tcp'">{{entry.protocol.toUpperCase()}}</button></label>
    </div>
    <small v-if="conflicts.has(entry.server+'/'+entry.protocol)" role="alert">Port {{entry.server}} {{entry.protocol.toUpperCase()}} sudah dipakai layanan lain.</small>
    <div class="serviceTools"><span>127.0.0.1</span><button type="button" @click="ports.splice(index,1)">Hapus port</button></div>
  </div>
</template>
