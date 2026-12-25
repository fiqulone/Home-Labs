<script setup lang="ts">
defineProps<{folders:string[]}>();
</script>
<template>
 <div v-for="(_,i) in folders" :key="i" class="serviceTools">
  <label>Folder {{i+2}} di container<input required class="field" v-model="folders[i]" placeholder="/media"/></label>
  <button type="button" :aria-label="'Hapus folder '+(i+2)" @click="folders.splice(i,1)">Hapus</button>
 </div>
 <div class="serviceTools"><button type="button" v-if="folders.length<15" @click="folders.push('')">＋ Folder</button></div>
</template>
