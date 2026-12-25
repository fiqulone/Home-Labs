<script setup lang="ts">
import { ref } from "vue";
const value = defineModel<string>({ required: true });
defineProps<{ title: string; choices: string[] }>();
const popup = ref<HTMLDetailsElement>();
function close() {
  if (popup.value) {
    popup.value.open = false;
    popup.value.querySelector("summary")?.focus();
  }
}
</script>
<template>
  <details
    class="pick40"
    ref="popup"
    @keydown.esc.stop.prevent="close"
    @focusout="
      (e) => {
        if (popup && !popup.contains(e.relatedTarget as Node))
          popup.open = false;
      }
    "
  >
    <summary>
      {{ title }}<strong>{{ value }} ⌄</strong>
    </summary>
    <button
      type="button"
      v-for="item in choices"
      :key="item"
      :aria-pressed="value === item"
      @click="
        value = item;
        close();
      "
    >
      {{ item }}
    </button>
  </details>
</template>
