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
        <button type="button" class="b" id="theme" aria-label="Tema Night" title="Tema Night" disabled>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
               stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <g class="sun">
              <circle cx="12" cy="12" r="4"/>
              <path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.4 1.4m11.2 11.2L19 19M5 19l1.4-1.4M17.6 6.4 19 5"/>
            </g>
            <path class="moon" d="M20.8 14.2A9 9 0 0 1 9.8 3.2a9 9 0 1 0 11 11Z"/>
          </svg>
        </button>
        <button
          id="bb"
          aria-expanded="false"
          aria-controls="pop"
          class="b"
          aria-label="Informasi dan sesi"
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
        </button>
      </div>
    </header>
    <div class="g row pop" id="pop" role="status" hidden>
      <span style="color: #dc2626; margin-top: 1px">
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
          <circle cx="12" cy="12" r="9" />
          <path d="M12 8v5M12 16h.01" />
        </svg>
      </span>
      <div>
        <div class="h" style="font-size: 14px; word-break: break-word">
          Home Labs
        </div>
        <div class="t" style="margin-top: 2px">Monitoring server</div><button v-if="!demo" id="logout" @click="logout">Keluar</button>
      </div>
    </div>
</template>
