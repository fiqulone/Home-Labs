<template>
        <section class="strip" aria-label="Status server">
          <article class="g storage" aria-labelledby="storageTitle">
            <div class="storageHead">
              <h2 id="storageTitle">Storage</h2>
              <div class="picker volumePicker">
                <button
                  id="volumeButton"
                  type="button"
                  aria-haspopup="listbox"
                  aria-expanded="false"
                  aria-controls="volumeList"
                >
                  <span id="volumeName">HOME</span>
                  <svg
                    width="18"
                    height="18"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linejoin="round"
                    stroke-linecap="round"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path d="m6 9 6 6 6-6" />
                  </svg>
                </button>
                <div id="volumeList" role="listbox" aria-label="Pilih volume" hidden></div>
              </div>
              <button
                type="button"
                id="settingsStorage"
                aria-label="Buka Storage Manager"
                aria-haspopup="dialog"
                aria-controls="sm"
              >
                <svg
                  width="21"
                  height="21"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.8"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <path
                    d="M19.39 8.94L19.76 10.06L22.24 10.19L22.24 13.81L19.76 13.94L19.39 15.06L18.86 16.12L20.52 17.97L17.97 20.52L16.12 18.86L15.06 19.39L13.94 19.76L13.81 22.24L10.19 22.24L10.06 19.76L8.94 19.39L7.88 18.86L6.03 20.52L3.48 17.97L5.14 16.12L4.61 15.06L4.24 13.94L1.76 13.81L1.76 10.19L4.24 10.06L4.61 8.94L5.14 7.88L3.48 6.03L6.03 3.48L7.88 5.14L8.94 4.61L10.06 4.24L10.19 1.76L13.81 1.76L13.94 4.24L15.06 4.61L16.12 5.14L17.97 3.48L20.52 6.03L18.86 7.88Z M15.4 12a3.4 3.4 0 1 1-6.8 0 3.4 3.4 0 1 1 6.8 0Z"
                  />
                </svg>
              </button>
            </div>
            <div class="capacity">
              <button id="openStorage" aria-label="Buka berkas volume" type="button" aria-controls="fm">
                <svg
                  class="driveArt"
                  viewBox="-1 0 122 95"
                  stroke-linejoin="round"
                  stroke-linecap="round"
                  aria-hidden="true"
                >
                  <polygon
                    points="4.25,67.92 4.25,70.08 50.75,92.4 55.25,92.4 116.75,62.88 116.75,60.72 70.25,38.4 65.75,38.4"
                    fill="#f8f3eb"
                    stroke="#f8f3eb"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="4.25,66.92 4.25,69.08 50.75,91.4 55.25,91.4 116.75,61.88 116.75,59.72 70.25,37.4 65.75,37.4"
                    fill="#f2ebe1"
                    stroke="#f2ebe1"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="4.25,65.92 4.25,68.08 50.75,90.4 55.25,90.4 116.75,60.88 116.75,58.72 70.25,36.4 65.75,36.4"
                    fill="#ece3d7"
                    stroke="#ece3d7"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="4.25,64.92 4.25,67.08 50.75,89.4 55.25,89.4 116.75,59.88 116.75,57.72 70.25,35.4 65.75,35.4"
                    fill="#e6dace"
                    stroke="#e6dace"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="4.25,63.92 4.25,66.08 50.75,88.4 55.25,88.4 116.75,58.88 116.75,56.72 70.25,34.4 65.75,34.4"
                    fill="#e0d2c4"
                    stroke="#e0d2c4"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="4.25,62.92 4.25,65.08 50.75,87.4 55.25,87.4 116.75,57.88 116.75,55.72 70.25,33.4 65.75,33.4"
                    fill="#dacaba"
                    stroke="#dacaba"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="2.25,59.92 2.25,62.08 48.75,84.4 53.25,84.4 114.75,54.88 114.75,52.72 68.25,30.4 63.75,30.4"
                    fill="var(--hardwareBase, #4a4039)"
                    stroke="var(--hardwareBase, #4a4039)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="2.25,48.92 2.25,51.08 48.75,73.4 53.25,73.4 114.75,43.88 114.75,41.72 68.25,19.4 63.75,19.4"
                    fill="var(--hardwareSide, #a49789)"
                    stroke="var(--hardwareSide, #a49789)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="2.25,62.08 48.75,84.4 48.75,73.4 2.25,51.08"
                    fill="var(--hardwareBase, #554d44)"
                    stroke="var(--hardwareBase, #554d44)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="53.25,84.4 114.75,54.88 114.75,43.88 53.25,73.4"
                    fill="var(--hardwareSide, #9a8e80)"
                    stroke="var(--hardwareSide, #9a8e80)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="48.75,84.4 53.25,84.4 53.25,73.4 48.75,73.4"
                    fill="var(--hardwareEdge, #736559)"
                    stroke="var(--hardwareEdge, #736559)"
                    stroke-width="0.35"
                  />
                  <path d="M60.0 78.16L60.0 73.16" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M63.0 76.72L63.0 71.72" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M66.0 75.28L66.0 70.28" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M69.0 73.84L69.0 68.84" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M72.0 72.4L72.0 67.4" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M75.0 70.96L75.0 65.96" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M78.0 69.52L78.0 64.52" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M81.0 68.08L81.0 63.08" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M5.25 57.52L18.0 63.64" stroke="var(--hardwareSlot, #272523)" stroke-width="2.2" />
                  <path d="M6.0 57.88L10.5 60.04" stroke="var(--hardwareLed, #f99949)" stroke-width="1.25" />
                  <circle cx="39.75" cy="74.08" r="1.1" fill="var(--hardwareTop, #e5ded0)" />
                  <circle cx="44.25" cy="76.24" r="1.1" fill="#91e6ab" />
                  <polygon
                    points="2.25,47.92 2.25,50.08 48.75,72.4 53.25,72.4 114.75,42.88 114.75,40.72 68.25,18.4 63.75,18.4"
                    fill="var(--hardwareTop, #e5ded3)"
                    stroke="var(--hardwareLight, #fdf9ee)"
                    stroke-width="0.7"
                  />
                  <polygon
                    points="2.25,44.92 2.25,47.08 48.75,69.4 53.25,69.4 114.75,39.88 114.75,37.72 68.25,15.4 63.75,15.4"
                    fill="var(--hardwareBase, #4a4039)"
                    stroke="var(--hardwareBase, #4a4039)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="2.25,33.92 2.25,36.08 48.75,58.4 53.25,58.4 114.75,28.88 114.75,26.72 68.25,4.4 63.75,4.4"
                    fill="var(--hardwareSide, #a49789)"
                    stroke="var(--hardwareSide, #a49789)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="2.25,47.08 48.75,69.4 48.75,58.4 2.25,36.08"
                    fill="var(--hardwareBase, #554d44)"
                    stroke="var(--hardwareBase, #554d44)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="53.25,69.4 114.75,39.88 114.75,28.88 53.25,58.4"
                    fill="var(--hardwareSide, #9a8e80)"
                    stroke="var(--hardwareSide, #9a8e80)"
                    stroke-width="0.35"
                  />
                  <polygon
                    points="48.75,69.4 53.25,69.4 53.25,58.4 48.75,58.4"
                    fill="var(--hardwareEdge, #736559)"
                    stroke="var(--hardwareEdge, #736559)"
                    stroke-width="0.35"
                  />
                  <path d="M60.0 63.16L60.0 58.16" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M63.0 61.72L63.0 56.72" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M66.0 60.28L66.0 55.28" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M69.0 58.84L69.0 53.84" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M72.0 57.4L72.0 52.4" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M75.0 55.96L75.0 50.96" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M78.0 54.52L78.0 49.52" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M81.0 53.08L81.0 48.08" stroke="var(--hardwareBase, #534c43)" stroke-width="1.15" />
                  <path d="M5.25 42.52L18.0 48.64" stroke="var(--hardwareSlot, #272523)" stroke-width="2.2" />
                  <path d="M6.0 42.88L10.5 45.04" stroke="var(--hardwareLed, #f99949)" stroke-width="1.25" />
                  <circle cx="39.75" cy="59.08" r="1.1" fill="var(--hardwareTop, #e5ded0)" />
                  <circle cx="44.25" cy="61.24" r="1.1" fill="#91e6ab" />
                  <polygon
                    points="2.25,32.92 2.25,35.08 48.75,57.4 53.25,57.4 114.75,27.88 114.75,25.72 68.25,3.4 63.75,3.4"
                    fill="var(--hardwareTop, #e5ded3)"
                    stroke="var(--hardwareLight, #fdf9ee)"
                    stroke-width="0.7"
                  />
                  <path d="M13.5 32.06L53.25 51.14" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M14.25 31.7L54.0 50.78" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M16.5 30.62L56.25 49.7" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M17.25 30.26L57.0 49.34" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M19.5 29.18L59.25 48.26" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M20.25 28.82L60.0 47.9" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M22.5 27.74L62.25 46.82" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M23.25 27.38L63.0 46.46" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M25.5 26.3L65.25 45.38" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M26.25 25.94L66.0 45.02" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M28.5 24.86L68.25 43.94" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M29.25 24.5L69.0 43.58" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M31.5 23.42L71.25 42.5" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M32.25 23.06L72.0 42.14" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M34.5 21.98L74.25 41.06" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M35.25 21.62L75.0 40.7" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M37.5 20.54L77.25 39.62" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M38.25 20.18L78.0 39.26" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M40.5 19.1L80.25 38.18" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M41.25 18.74L81.0 37.82" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M43.5 17.66L83.25 36.74" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M44.25 17.3L84.0 36.38" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M46.5 16.22L86.25 35.3" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M47.25 15.86L87.0 34.94" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M49.5 14.78L89.25 33.86" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M50.25 14.42L90.0 33.5" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M52.5 13.34L92.25 32.42" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M53.25 12.98L93.0 32.06" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M55.5 11.9L95.25 30.98" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M56.25 11.54L96.0 30.62" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M58.5 10.46L98.25 29.54" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M59.25 10.1L99.0 29.18" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M61.5 9.02L101.25 28.1" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M62.25 8.66L102.0 27.74" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <path d="M64.5 7.58L104.25 26.66" stroke="var(--hardwareSide, #c7b8a8)" stroke-width="0.75" />
                  <path d="M65.25 7.22L105.0 26.3" stroke="var(--hardwareLight, #fcf8ee)" stroke-width="0.75" />
                  <circle cx="7.5" cy="34.0" r="1" fill="var(--hardwareSide, #988978)" />
                  <circle cx="66.0" cy="5.92" r="1" fill="var(--hardwareSide, #988978)" />
                  <circle cx="51.0" cy="54.88" r="1" fill="var(--hardwareSide, #988978)" />
                  <circle cx="109.5" cy="26.8" r="1" fill="var(--hardwareSide, #988978)" />
                  <polygon
                    points="39.75,28.32 60.0,38.04 77.25,29.76 57.0,20.04"
                    fill="var(--hardwareLogo, #a74b13)"
                    stroke="var(--hardwareLight, #f9ede1)"
                    stroke-width="0.6"
                  />
                  <path d="M50.25 28.32L57.0 25.08" stroke="var(--hardwareLight, #ffedda)" stroke-width="1.7" />
                  <path d="M54.75 30.48L61.5 27.24" stroke="var(--hardwareLight, #ffedda)" stroke-width="1.7" />
                  <path d="M59.25 32.64L66.0 29.4" stroke="var(--hardwareLight, #ffedda)" stroke-width="1.7" />
                </svg>
              </button>
              <div class="volumeInfo">
                <div class="volumeHeading">
                  <span id="volumeDesc"></span>
                  <span id="percent"></span>
                </div>
                <div id="usage">
                  <strong id="used">—</strong>
                  <span id="total"></span>
                </div>
                <div
                  id="storageBar"
                  role="meter"
                  aria-label="Kapasitas terpakai"
                  aria-valuemin="0"
                  aria-valuemax="100"
                  aria-valuenow="0"
                  hidden
                >
                  <span></span>
                </div>
                <span id="available" class="t" role="status"></span>
              </div>
            </div>
            <dl class="vitals">
              <div>
                <dt>
                  <svg
                    width="18"
                    height="18"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linejoin="round"
                    stroke-linecap="round"
                    fill="none"
                    aria-hidden="true"
                  >
                    <rect x="4.5" y="4.5" width="15" height="15" rx="3" />
                    <rect x="9" y="9" width="6" height="6" rx="1" />
                    <path
                      d="M8 2v2.5M12 2v2.5M16 2v2.5M8 19.5V22M12 19.5V22M16 19.5V22M2 8h2.5M2 12h2.5M2 16h2.5M19.5 8H22M19.5 12H22M19.5 16H22"
                    />
                  </svg>
                  CPU
                </dt>
                <dd id="cpuLoad">—</dd>
              </div>
              <div>
                <dt>
                  <svg
                    width="18"
                    height="18"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linejoin="round"
                    stroke-linecap="round"
                    fill="none"
                    aria-hidden="true"
                  >
                    <rect x="1.6" y="5.5" width="20.8" height="12" rx="2" />
                    <path d="M6 9v3m4-3v3m4-3v3m4-3v3M2 14.6h20M5 17.5v2m3-2v2m3-2v2m5-2v2m3-2v2" />
                  </svg>
                  RAM
                </dt>
                <dd id="ramLoad">—</dd>
              </div>
              <div>
                <dt>
                  <svg
                    width="18"
                    height="18"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linejoin="round"
                    stroke-linecap="round"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path d="M8 13V5a3 3 0 0 1 6 0v8a5 5 0 1 1-6 0zM11 9v8m6-12h3m-3 4h2" />
                    <circle cx="11" cy="17" r="1.4" fill="currentColor" />
                  </svg>
                  Suhu CPU
                </dt>
                <dd id="cpuTemp">—</dd>
              </div>
            </dl>
            <div class="powerStrip" id="powerStrip" title="Daya total server">
              <span class="powerIcon" aria-hidden="true">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="M13 2 4.5 13.5H11L9.5 22 19 10h-6.5z"/></svg>
              </span>
              <span class="powerLabel">Daya total<small id="powerSource">Mengukur…</small></span>
              <strong id="powerValue">—</strong>
              <span class="powerCost" id="powerCost"></span>
            </div>
          </article>
          <article class="g network" id="network" tabindex="-1" aria-label="Trafik jaringan server">
            <div class="netHead row">
              <h2 class="h">Jaringan</h2>
              <span id="mode" class="t">—</span>
              <div class="picker" hidden>
                <button
                  id="iface"
                  type="button"
                  aria-haspopup="listbox"
                  aria-expanded="false"
                  aria-controls="portList"
                >
                  <span id="chosen"></span>
                  <svg
                    viewBox="0 0 16 16"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.7"
                    aria-hidden="true"
                  >
                    <path d="m4 6 4 4 4-4" />
                  </svg>
                </button>
                <div id="portList" role="listbox" aria-label="Antarmuka jaringan" hidden></div>
              </div>
            </div>
            <div class="chart">
              <svg viewBox="0 0 320 58" preserveAspectRatio="none" aria-hidden="true">
                <defs>
                  <linearGradient id="downloadGradient" x2="0" y2="1">
                    <stop stop-color="#209665" stop-opacity=".26" />
                    <stop offset="1" stop-color="#209665" stop-opacity=".02" />
                  </linearGradient>
                  <linearGradient id="uploadGradient" x2="0" y2="1">
                    <stop stop-color="#de782e" stop-opacity=".27" />
                    <stop offset="1" stop-color="#de782e" stop-opacity=".02" />
                  </linearGradient>
                </defs>
                <path
                  d="M0 5H320M0 30H320M0 55H320"
                  stroke="#d8cec3"
                  stroke-dasharray="3 4"
                  stroke-width=".8"
                />
                <path id="fillDown" fill="url(#downloadGradient)" />
                <path id="fillUp" fill="url(#uploadGradient)" />
                <path class="series" id="lineDown" stroke="#158459" />
                <path class="series" id="lineUp" stroke="#d66b1f" />
              </svg>
              <span id="notice" class="t" role="status" hidden></span>
            </div>
            <div class="legend">
              <span class="rate down" title="Unduh">
                <i aria-hidden="true"></i>
                <span data-value="down">–</span>
              </span>
              <span class="rate up" title="Unggah">
                <i aria-hidden="true"></i>
                <span data-value="up">–</span>
              </span>
              <span class="period t">1 menit</span>
            </div>
          </article>
        </section>
</template>
