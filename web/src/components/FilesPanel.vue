<template>
    <main id="fm" aria-label="Files" tabindex="-1" hidden>
      <button type="button" id="fmShade" aria-label="Kembali ke berkas" tabindex="-1"></button>
      <aside id="fmSide" aria-label="Lokasi berkas">
        <div class="fmBrand">
          <svg viewBox="0 0 32 32" width="30" height="30" aria-hidden="true">
            <path d="M4 5q0-2 2-2h8l4 4h8q2 0 2 2v14H4Z" fill="var(--folderBack, #8f411d)" />
            <path fill="#fff7eb" d="M7 9h18v12H7z" />
            <path d="M3 13h26l-2 13q-.2 2-3 2H8q-2.8 0-3-2Z" fill="var(--folderBase, #cc6727)" />
            <path d="M12 17h8" stroke="#ffebc5" stroke-width="2" stroke-linecap="round" />
          </svg>
          <h2 id="fmTitle">Files</h2>
          <span id="fmMode">—</span>
        </div>
        <nav id="fmPlaces" aria-label="Pilih lokasi"></nav>
        <div id="fmQuota">
          <div>
            <strong id="fmVolume"></strong>
            <span id="fmPercent"></span>
          </div>
          <div class="fmMeter"><span id="fmFill"></span></div>
          <span id="fmFree"></span>
        </div>
      </aside>
      <section class="fmPane" aria-label="Isi folder">
        <div class="fmHead">
          <button
            type="button"
            class="fmIcon"
            id="fmMenu"
            aria-label="Lokasi Files"
            aria-controls="fmSide"
            aria-expanded="false"
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M4 4h16a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1ZM9 4v16" />
            </svg>
          </button>
          <button type="button" class="fmIcon" id="fmUp" aria-label="Kembali">
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="m14 6-6 6 6 6" />
            </svg>
          </button>
          <nav id="fmTrail" aria-label="Lokasi folder"></nav>
          <button
            type="button"
            class="fmIcon"
            id="fmRefresh"
            aria-label="Muat ulang folder"
            title="Muat ulang"
          >
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M20 7v5h-5M4 17v-5h5M5 8a8 8 0 0 1 14-1l1 4M4 13l1 4a8 8 0 0 0 14-1" />
            </svg>
          </button>
          <span class="fmSep"></span>
          <button type="button" class="fmIcon" id="fmClose" aria-label="Tutup Files">
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M6 6l12 12M18 6 6 18" />
            </svg>
          </button>
        </div>
        <div class="fmTools">
          <label>
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M16 10.5a6 6 0 1 1-12 0 6 6 0 1 1 12 0ZM14.5 15l5.5 5.5" />
            </svg>
            <input
              id="fmSearch"
              type="search"
              autocomplete="off"
              placeholder="Cari di folder ini"
              aria-label="Cari di folder ini"
            />
          </label>
          <button type="button" id="fmSort" aria-label="Urutkan nama Z ke A" title="Urutkan nama">
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M4 6h9M4 11h6M4 16h3M17 5v14m-4-4 4 4 4-4" />
            </svg>
          </button>
          <button type="button" class="fmIcon" id="fmLayout" aria-label="Tampilan daftar"></button>
          <button
            type="button"
            class="fmIcon"
            id="fmPaste"
            aria-label="Tempel salinan atau pindahan"
            title="Tempel"
            disabled
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 5H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-2M8 5a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2H8ZM9 12h6M9 16h4" /></svg>
          </button>
          <button
            type="button"
            class="fmIcon"
            id="fmUpload"
            aria-label="Unggah berkas"
            title="Unggah"
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 16V4m0 0-4 4m4-4 4 4M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" /></svg>
          </button>
        </div>
        <div id="fmRows"></div>
        <div class="fmFoot">
          <span id="fmCount" role="status"></span>
          <span id="fmLocation"></span>
          <span id="fmInfo">
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path
                d="M6 10h12a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Zm1 0V7a5 5 0 0 1 10 0v3m-5 5v2"
              />
            </svg>
            Volume lokal
          </span>
        </div>
      </section>
    </main>
</template>
