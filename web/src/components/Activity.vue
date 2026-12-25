<template>
          <section class="deploy" aria-labelledby="deployTitle">
            <div class="deployTitle">
              <h2 id="deployTitle"><span class="activityPrefix">Aktivitas </span><span class="activityWord">deploy</span></h2>
              <span id="deployDemo" hidden>Demo</span>
              <div class="deployTabs" role="group" aria-label="Tampilan deploy">
                <button id="recentDeploy" type="button" aria-pressed="true" aria-controls="deployList">Terbaru</button>
                <button id="activeDeploy" type="button" aria-pressed="false" aria-controls="deployList">Aktif <span id="deployCount" hidden></span></button>
              </div>
            </div>
            <ol id="deployList" aria-label="Aktivitas deploy terbaru" hidden></ol>
            <p id="deployMessage" role="status">Memuat aktivitas…</p>
            <button id="deployAll" type="button" aria-haspopup="dialog" aria-controls="deployHistory">
              Lihat semua
              <svg viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" fill="none" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 12h15m-6-6 6 6-6 6"/></svg>
            </button>
          </section>
</template>
