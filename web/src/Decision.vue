<script setup lang="ts">
import { computed, ref, watch, onUnmounted } from "vue";
import { decision } from "./decision";

const panel = ref<HTMLDialogElement>();
const input = ref("");
const valid = computed(() => {
  const target = decision.value?.expected;
  return target === undefined || (target ? input.value === target : !!input.value.trim());
});
watch(decision, (current) => {
  input.value = "";
  if (current) panel.value?.showModal();
  else panel.value?.close();
}, { flush: "post" });
onUnmounted(() => decision.value?.finish(null));
</script>

<template>
  <dialog ref="panel" aria-labelledby="decisionText" @cancel.prevent="decision?.finish(null)" @keydown.stop>
    <form v-if="decision" @submit.prevent="valid && decision.finish(input)">
      <p id="decisionText">{{ decision.text }}</p>
      <input v-if="decision.expected !== undefined" class="field" autofocus
        aria-labelledby="decisionText" autocomplete="off" autocapitalize="off"
        spellcheck="false" v-model="input" />
      <footer>
        <button type="button" @click="decision.finish(null)">Batal</button>
        <button type="submit" :disabled="!valid">Lanjutkan</button>
      </footer>
    </form>
  </dialog>
</template>

<style scoped>
#launch dialog {
  width: min(380px, calc(100% - 32px));
  margin: auto;
  padding: 20px;
  border: 1px solid var(--edge);
  background: #111419;
  color: inherit;
  border-radius: 14px;
  overflow-wrap: anywhere;
}
dialog::backdrop { background: rgb(0 0 0 / 60%); }
p { margin: 0; }
footer { display: flex; justify-content: end; gap: 12px; margin-top: 12px; }
#launch dialog button { padding: 0 14px; }
#launch dialog button[type=submit] { color: var(--hi); background: var(--paper); }
#launch dialog button:disabled { opacity: .45; }
</style>
