<script setup lang="ts">
import { approve } from "./decision";
import { ref, nextTick, onMounted, onBeforeUnmount } from "vue";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { SearchAddon } from "@xterm/addon-search";
import "@xterm/xterm/css/xterm.css";
const props = defineProps<{ endpoint: string }>();
const emit = defineEmits(["close", "minimize"]);
const searchBox=ref<HTMLInputElement>();
const area = ref<HTMLElement>(),
  query = ref(""),
  searching = ref(false),
  menu = ref(false);
const keys = [
 ["Esc","Escape","\x1b"],["Tab","Lengkapi","\t"],["^C","Ctrl C","\x03"],
 ["/","Garis miring","/"],["−","Minus","-"],["←","Kiri","\x1b[D"],
 ["↑","Atas","\x1b[A"],["↓","Bawah","\x1b[B"],["→","Kanan","\x1b[C"],["↵","Kirim","\r"]
];
const optionsButton=ref<HTMLButtonElement>();
const optionsList=ref<HTMLElement>();
async function toggleMenu(){
 menu.value=!menu.value;
 await nextTick();
 if(menu.value)optionsList.value?.querySelector("button")?.focus();
 else optionsButton.value?.focus();
}
function outside(event:Event){
 const target=event.target as Node;
 if(menu.value&&!optionsList.value?.contains(target)&&!optionsButton.value?.contains(target))menu.value=false;
}
const size = ref(14),
  connected = ref(false),
  notice = ref("");
function resize(step: number) {
  size.value = Math.min(22, Math.max(10, size.value + step));
  term.options.fontSize = size.value;
  fit.fit();
}
function key(data: string) {
  send({ data });
  term.focus();
}
const term = new Terminal({
  fontSize: size.value,
  cursorBlink: true,
  scrollback: 1500,
  theme: { background: "#111419", foreground: "#e1e6ee", cursor: "#79e3c1" },
});
const fit = new FitAddon(),
  find = new SearchAddon();
let ws: WebSocket;
const send = (v: object) => {
  if (ws?.readyState === 1) ws.send(JSON.stringify(v));
};
const observer = new ResizeObserver(() => {
  if (area.value?.clientWidth) {
    fit.fit();
    if(!searching.value&&!menu.value&&!document.querySelector("dialog[open]"))term.focus();
  }
});
function keyboard(){
 const viewport=window.visualViewport;
 const host=area.value?.closest("main");
 if(viewport&&host)host.style.setProperty("--tty-height",Math.floor(viewport.height)+"px");
}
function clearSearch(){
 find.clearDecorations();term.clearSelection();if(notice.value==="Teks tidak ditemukan.")notice.value=""
}
async function toggleSearch(){
 searching.value=!searching.value;
 menu.value=false;
 await nextTick();
 if(searching.value)searchBox.value?.focus();
 else {query.value="";clearSearch();term.focus()}
}
function findKey(event:KeyboardEvent){
 if(event.ctrlKey&&event.shiftKey&&event.code==="KeyF"){event.preventDefault();void toggleSearch()}
}
function search(previous=false){
 if(!query.value){clearSearch();return}
 const found=previous?find.findPrevious(query.value):find.findNext(query.value);
 if(connected.value)notice.value=found?"":"Teks tidak ditemukan.";
}
function capturePaste(e:ClipboardEvent){
 e.stopPropagation();
 e.preventDefault();
 const text=e.clipboardData?.getData("text/plain");
 if(text)void paste(text);
}
onMounted(() => {
  document.addEventListener("pointerdown",outside);
  document.addEventListener("focusin",outside);
  term.loadAddon(fit);
  term.loadAddon(find);
  term.open(area.value!);
  area.value!.addEventListener("paste",capturePaste,true);
  window.visualViewport?.addEventListener("resize",keyboard);
  keyboard();
  term.attachCustomKeyEventHandler((event)=>{
    if(event.ctrlKey&&event.shiftKey&&event.code==="KeyF"){
     if(event.type==="keydown"){event.preventDefault();void toggleSearch()}
     return false;
    }
    return true;
  });
  observer.observe(area.value!);
  term.onData((data) => {
    if (new TextEncoder().encode(data).byteLength > 4800) {
      notice.value = "Tempel maksimal 4.800 byte sekali kirim.";
      return;
    }
    send({ data });
  });
  term.onResize(send);
  connect();
});
function connect() {
  if (ws && ws.readyState !== WebSocket.CLOSED) return;
  notice.value = "Menghubungkan…";
  term.options.disableStdin = true;
  keyboard();
  ws = new WebSocket(
    (location.protocol === "https:" ? "wss:" : "ws:") +
      "//" +
      location.host +
      "/_core/" +
      props.endpoint,
  );
  ws.binaryType = "arraybuffer";
  ws.onopen = () => {
    notice.value = "";
    term.options.disableStdin = false;
    connected.value = true;
    if(area.value?.clientWidth)fit.fit();
    send({ cols: term.cols, rows: term.rows });
    if(area.value?.clientWidth)term.focus();
  };
  ws.onmessage = (e) =>
    term.write(typeof e.data === "string" ? e.data : new Uint8Array(e.data));
  ws.onclose = () => {
    find.clearDecorations();
    term.reset();
    term.clear();
    query.value = "";
    searching.value = false;
    menu.value = false;
    notice.value = connected.value
      ? "Sesi ditutup."
      : "Tidak dapat terhubung. Periksa izin dan sesi aktif.";
    connected.value = false;
    term.options.disableStdin = true;
  };
 }
onBeforeUnmount(() => {
  document.removeEventListener("pointerdown",outside);
  document.removeEventListener("focusin",outside);
  observer.disconnect();
  window.visualViewport?.removeEventListener("resize",keyboard);
  area.value?.removeEventListener("paste",capturePaste,true);
  area.value?.closest("main")?.style.removeProperty("--tty-height");
  if(!ws){term.dispose();return}
  ws.onopen = null;
  ws.onclose = null;
  ws.onmessage = null;
  ws.close();
  term.dispose();
});
async function close() {
  if (ws.readyState > 1 || await approve("Akhiri sesi terminal?")) emit("close");
}
async function fullscreen() {
  try{
   if(document.fullscreenElement)await document.exitFullscreen();
   else await area.value!.closest("main")!.requestFullscreen();
   keyboard();
   fit.fit();
  }catch{notice.value="Mode layar penuh tidak tersedia."}
}
async function paste(text?:string) {
  if (!connected.value) return;
  try {
    const session=ws;
    const value = text??await navigator.clipboard.readText();
    if (new TextEncoder().encode(value).byteLength > 4700) {
      notice.value = "Teks terlalu panjang. Tempel maksimal 4.700 byte.";
      return;
    }
    if (/[\x00-\x1f\x7f]/.test(value) && !(await approve("Teks memuat baris baru atau karakter kontrol. Tempel ke terminal?"))) return;
    if (session === ws && connected.value && session.readyState===WebSocket.OPEN) {
      term.paste(value);
      term.focus();
      menu.value = false;
    }
  } catch {
    notice.value = "Akses papan klip ditolak.";
  }
}
async function copy() {
  if (!term.hasSelection()) term.selectAll();
  try {
    await navigator.clipboard.writeText(term.getSelection());
    notice.value = "Disalin.";
  } catch {
    notice.value = "Clipboard tidak tersedia.";
  } finally {
    term.clearSelection();
  }
}
</script>
<template>
  <div class="top">
    <div class="lights">
      <button aria-label="Akhiri sesi" @click="close">
        <span style="background: #ff605c"><b>×</b></span></button
      ><button aria-label="Minimalkan" @click="emit('minimize')">
        <span style="background: #ffbd44"><b>−</b></span></button
      ><button aria-label="Layar penuh" @click="fullscreen">
        <span style="background: #28c840"><b>↗</b></span>
      </button>
    </div>
    <div class="session-name">Terminal</div>
    <div class="right">
      <button @click="toggleSearch" aria-label="Cari"><svg width="18" height="18" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0M15 15l6 6"/></svg></button
      ><button
        aria-label="Opsi terminal"
        :aria-expanded="menu"
        ref="optionsButton" @click="toggleMenu"
      >
        <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="5" cy="12" r="1.8"/><circle cx="12" cy="12" r="1.8"/><circle cx="19" cy="12" r="1.8"/></svg>
      </button>
    </div>
  </div>
  <div v-if="menu" class="dropList" ref="optionsList" @keydown.esc.prevent="toggleMenu">
    <button @click="menu=false;copy()">Salin keluaran</button><button :disabled="!connected" @click="menu=false;paste()">Tempel</button
    ><button @click="menu=false;term.clear();clearSearch();term.focus()">Bersihkan layar</button
    ><button aria-label="Perkecil teks" @click="resize(-1)">Perkecil teks · {{size}} px</button><button aria-label="Perbesar teks" @click="resize(1)">Perbesar teks · {{size}} px</button><button class="warn" @click="menu=false;close()">Akhiri sesi</button>
  </div>
  <div class="findbar" v-if="searching"><input aria-label="Cari keluaran" type="search"
    ref="searchBox"
    placeholder="Cari keluaran"
    v-model="query"
    @input="nextTick(()=>{if(!query)search()})"
    @keydown.enter.exact.prevent="search()"
    @keydown.shift.enter.prevent="search(true)"
    @keydown.esc="toggleSearch"
    @keydown="findKey"
  /><button @click="search(true)" aria-label="Sebelumnya">↑</button><button @click="search()" aria-label="Berikutnya">↓</button><button @click="toggleSearch">Tutup</button></div>
  <div ref="area" class="terminal"></div>
  <small role="status" v-if="notice">{{ notice }}</small>
  <button v-if="!connected && notice && notice !== 'Menghubungkan…'" @click="connect">Mulai sesi baru</button>
  <div class="keys" v-if="connected">
    <template v-for="([label,name,data],i) in keys" :key="name">
      <span v-if="i===5" class="sep"></span>
      <button :aria-label="name" :class="{enter:i===9}" @pointerdown.prevent @click="key(data)">{{ label }}</button>
    </template>
  </div>
</template>
