<template>
    <dialog id="deployHistory" aria-labelledby="historyTitle">
      <div class="historyBody">
        <div class="historyTop">
          <button type="button" id="historyBack" aria-label="Kembali ke dashboard" autofocus>
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.9" aria-hidden="true">
              <path d="m11 5-7 7 7 7M4 12h16"/>
            </svg>
          </button>
          <h2 id="historyTitle">Riwayat deploy</h2>
          <span id="historyDemo" hidden>Demo</span>
        </div>
        <div class="deployTabs" id="historyFilters" role="group" aria-label="Filter aktivitas">
          <button type="button" data-filter="all" aria-pressed="true">Semua</button>
          <button type="button" data-filter="ok" aria-pressed="false">Berhasil</button>
          <button type="button" data-filter="failed" aria-pressed="false">Gagal</button>
          <button type="button" data-filter="active" aria-pressed="false">Aktif</button>
        </div>
        <div id="historyScroll">
          <ol id="historyRows" aria-label="Hasil filter"></ol>
          <p id="historyMessage" role="status" hidden></p>
        </div>
        <div class="historyFoot">
          <span id="historyRange" role="status" aria-atomic="true"></span>
          <nav class="historyPager" aria-label="Halaman riwayat">
            <button type="button" id="historyPrev" aria-label="Halaman sebelumnya">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m15 6-6 6 6 6"/></svg>
            </button>
            <span id="historyPage"></span>
            <button type="button" id="historyNext" aria-label="Halaman berikutnya">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>
            </button>
          </nav>
        </div>
      </div>
    </dialog>
</template>
