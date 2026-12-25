<script setup lang="ts">
import { computed, ref, nextTick, onUnmounted } from "vue";

const props = defineProps<{
  label: string;
  options: (string | { value: string; label: string; disabled?: boolean })[];
  compact?: boolean;
  ordering?:boolean;
  actions?:boolean;
}>();
const model = defineModel<string>({required:true});
const emit = defineEmits(["change"]);
const entries = computed(() => props.options.map(o => typeof o === "string" ? {value:o,label:o,disabled:false} : o));
const current = computed(() => entries.value.find(o=>o.value===model.value));
const trigger = ref<HTMLButtonElement>();
const popup = ref<HTMLDialogElement>();
const opened = ref(false);
function position() {
  const r = trigger.value!.getBoundingClientRect();
  const el = popup.value!;
  const width = Math.min(innerWidth-24, Math.max(r.width, props.compact?Math.min(210,Math.max(...entries.value.map(o=>o.label.length))*9+32):0));
  const below = innerHeight-r.bottom-16;
  const above = r.top-16;
  const flip = below<Math.min(300,entries.value.length*42+10) && above>below;
  Object.assign(el.style,{
    width:width+"px",left:Math.max(12,Math.min(innerWidth-width-12,r.right-width))+"px",
    top:flip?"auto":r.bottom+4+"px",bottom:flip?innerHeight-r.top+4+"px":"auto",
    maxHeight:Math.min(320,Math.max(above,below,48))+"px"
  });
}
function move(step:number) {
  const items = Array.from(popup.value!.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"));
  const i = items.indexOf(document.activeElement as HTMLButtonElement);
  items[(i+step+items.length)%items.length]?.focus();
}
async function show() {
  if (!entries.value.length) return;
  opened.value = true;
  popup.value!.showModal();
  position();
  window.addEventListener("resize",position);
  await nextTick();
  popup.value?.querySelector<HTMLButtonElement>('button[aria-selected=true]:not(:disabled)')?.focus();
}
function done() {
  opened.value = false;
  window.removeEventListener("resize",position);
}
onUnmounted(done);
</script>
<template>
  <button ref="trigger" type="button" :class="actions?'more':compact?'orderChoice':'field choice'"
    :aria-label="label" :aria-haspopup="actions?'menu':'listbox'" :aria-expanded="opened"
    :disabled="!entries.length" @click="show" @keydown.down.prevent="show">
    <svg v-if="actions" viewBox="0 0 24 24" width="22" height="22" fill="currentColor" aria-hidden="true"><circle cx="12" cy="5" r="1.75"/><circle cx="12" cy="12" r="1.75"/><circle cx="12" cy="19" r="1.75"/></svg>
    <template v-else>
      <svg v-if="ordering" viewBox="0 0 24 24" aria-hidden="true" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h12M3 11h9M3 16h5M18 5v15m-4-4 4 4 4-4"/></svg>
      <span>{{ current?.label || label }}</span>⌄
    </template>
  </button>
  <dialog ref="popup" class="choices" :aria-label="label" @click.self="popup?.close()" @close="done"
    @keydown.stop @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)">
    <div :role="actions?'menu':'listbox'" :aria-label="label">
      <button type="button" v-for="item in entries" :key="item.value" :disabled="item.disabled"
         :role="actions?'menuitem':'option'" :aria-selected="actions?undefined:model===item.value"
        @click="popup?.close();model=item.value;emit('change')">{{ item.label }}</button>
    </div>
  </dialog>
</template>
<style scoped>
#launch button.more { flex:none;width:38px;min-height:42px;padding:0;color:var(--soft) }
#launch .choice, #launch .orderChoice { justify-content: space-between; gap: 6px; }
#launch .choice span, #launch .orderChoice span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
#launch dialog.choices {
  position: fixed;
  margin: 0;
  background: var(--paper);
  color: inherit;
  padding: 4px;
  border: 1px solid var(--edge);
  border-radius: 10px;
  overflow-y: auto;
}
#launch dialog.choices::backdrop { background: transparent; }
#launch dialog.choices button {
  display: flex;
  width: 100%;
  justify-content: flex-start;
  text-align: left;
  padding: 6px 10px;
  color: inherit;
  overflow-wrap: anywhere;
  font-size: 14px;
}
#launch dialog.choices button[aria-selected=true] { color: var(--hi); background: #111419; }
#launch dialog.choices button:disabled { opacity: .55; }
</style>
