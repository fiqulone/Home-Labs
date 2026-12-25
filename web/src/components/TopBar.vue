<script setup lang="ts">
import { showLogin } from "../session";
const demo=import.meta.env.MODE==="demo"
async function logout(){const r=await fetch("/_core/logout",{method:"POST"}); if(r.ok||r.status===401)showLogin()}
</script>
<template>
    <svg class="wl" viewBox="0 0 1440 900" preserveAspectRatio="xMaxYMax slice" aria-hidden="true">
      <circle cx="1267" cy="945" r="140" fill="none" stroke="#e0bf9f" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="240" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="340" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="440" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="540" fill="none" stroke="#e0bf9f" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="640" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="740" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="840" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="940" fill="none" stroke="#e0bf9f" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1040" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1140" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1240" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1340" fill="none" stroke="#e0bf9f" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1440" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1540" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1640" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1740" fill="none" stroke="#e0bf9f" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1840" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="1940" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
      <circle cx="1267" cy="945" r="2040" fill="none" stroke="#e5dbd0" stroke-width="1.5" />
    </svg>
    <header class="row tray">
      <a class="uptime" href="#home" aria-label="Uptime server, kembali ke atas">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor"
             stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="12" cy="14" r="8"/>
          <path d="M10 2h4m-2 0v4m6.1 2.3L20 6.4M12 14l3-4"/>
        </svg>
        <span class="uptimeLabel">Uptime</span>
        <span id="uptime">—</span>
      </a>
      <a href="#network" class="mini" id="jump">
        <span class="rate down">
          <i aria-hidden="true"></i>
          <span data-value="down">–</span>
        </span>
        <span class="rate up">
          <i aria-hidden="true"></i>
          <span data-value="up">–</span>
        </span>
      </a>
      <div class="trayActions">
        <button
          id="bb"
          aria-expanded="false"
          aria-controls="pop"
          class="b"
          aria-label="Notifikasi dan sesi"
        >
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M6 16v-5a6 6 0 1112 0v5l2 2H4zM10 21h4" />
          </svg>
          <span class="bx" id="bbBadge" hidden></span>
        </button>
      </div>
    </header>
    <div class="g pop" id="pop" role="dialog" aria-label="Notifikasi" hidden>
      <div class="popHead">
        <strong>Notifikasi</strong>
        <span id="popCount"></span>
      </div>
      <div class="popList" id="popList">
        <p class="popEmpty">Memuat…</p>
      </div>
      <div class="popFoot">
        <span>Home Labs · Monitoring server</span>
        <button v-if="!demo" id="logout" @click="logout">Keluar</button>
      </div>
    </div>
</template>
