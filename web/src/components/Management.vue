<template>
          <section class="management" aria-labelledby="manageTitle">
            <h2 id="manageTitle">Manajemen Server</h2>
            <nav class="pg" aria-labelledby="manageTitle">
              <a href="#" class="pi" data-s="aplikasi">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-aplikasi)">
                    <defs>
                      <linearGradient id="menu-aplikasi" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#ff94c2"/>
                        <stop offset="1" stop-color="#cb3685"/>
                      </linearGradient>
                    </defs>
                    <rect x="6" y="6" width="23" height="23" rx="6"/>
                    <rect x="35" y="6" width="23" height="23" rx="6" opacity=".78"/>
                    <rect x="6" y="35" width="23" height="23" rx="6" opacity=".8"/>
                    <path d="M46.5 37v19M37 46.5h19" stroke="#ef71ae" stroke-width="6.5" stroke-linecap="round"/>
                  </svg>
                </span>
                <span class="pn">Aplikasi</span>
              </a>
              <a href="#" class="pi" data-s="container">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-container)">
                    <defs>
                      <linearGradient id="menu-container" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#73eee3"/>
                        <stop offset="1" stop-color="#1197ad"/>
                      </linearGradient>
                    </defs>
                    <path d="M29 4q3-1.5 6 0L56 15q3 1.5 3 5v24q0 3-3 5L35 60q-3 1.5-6 0L8 49q-3-2-3-5V20q0-3.5 3-5Z"/>
                    <path d="M32 31 59 17v30L32 61Z" fill="#0a5974" opacity=".45"/>
                    <path d="m6 17 26 14 26-14M32 31v29M19 9.5l26.5 14v11" fill="none" stroke="#e1ffff" stroke-linejoin="round" stroke-width="3" opacity=".9"/>
                  </svg>
                </span>
                <span class="pn">Container</span>
              </a>
              <a href="#" class="pi" data-s="database">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-database)">
                    <defs>
                      <linearGradient id="menu-database" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#93c9ff"/>
                        <stop offset="1" stop-color="#3872ed"/>
                      </linearGradient>
                    </defs>
                    <path d="M8 15h48v34c0 14-48 14-48 0z"/>
                    <ellipse cx="32" cy="15" rx="24" ry="10" fill="#93c8ff"/>
                    <path d="M8 15c0 14 48 14 48 0M8 32c0 14 48 14 48 0" stroke="#e2f4ff" stroke-width="3" fill="none"/>
                    <path d="M17 30v1m0 16v1" stroke="#fff" stroke-width="3.6" stroke-linecap="round"/>
                  </svg>
                </span>
                <span class="pn">Database</span>
              </a>
              <a href="#" class="pi" data-s="file">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-file)">
                    <defs>
                      <linearGradient id="menu-file" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#98dbff"/>
                        <stop offset="1" stop-color="#378cda"/>
                      </linearGradient>
                    </defs>
                    <path d="M4 17q0-7 7-7h13q3 0 5 2l5 5h19q7 0 7 7v24q0 7-7 7H11q-7 0-7-7Z" fill="#327abd"/>
                    <rect x="9" y="21" width="46" height="21" rx="3" fill="#e7f6ff"/>
                    <rect x="4" y="25" width="56" height="31" rx="6"/>
                  </svg>
                </span>
                <span class="pn">Files</span>
              </a>
              <a href="#" class="pi" data-s="terminal">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-terminal)">
                    <defs>
                      <linearGradient id="menu-terminal" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#9aaac8"/>
                        <stop offset="1" stop-color="#475974"/>
                      </linearGradient>
                    </defs>
                    <rect x="3" y="9" width="58" height="46" rx="8"/>
                    <rect x="6" y="12" width="52" height="40" rx="5" fill="#202c41"/>
                    <path d="m16 22 10 10-10 10m16-1h14" stroke="#d7efff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" fill="none"/>
                  </svg>
                </span>
                <span class="pn">Terminal</span>
              </a>
              <a href="#" class="pi" data-s="storage">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-storage)">
                    <defs>
                      <linearGradient id="menu-storage" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#c3a5ff"/>
                        <stop offset="1" stop-color="#7654d6"/>
                      </linearGradient>
                    </defs>
                    <path d="M9 13q1-6 7-6h32q6 0 7 6l5 29H4Z"/>
                    <rect x="4" y="33" width="56" height="24" rx="6" fill="#7152c9"/>
                    <rect x="8" y="37" width="48" height="16" rx="4" fill="#433784"/>
                    <path d="M16 45h13" stroke="#d6c7ff" stroke-linecap="round" stroke-width="3.5"/>
                    <circle cx="48" cy="45" r="3" fill="#88f8cc"/>
                  </svg>
                </span>
                <span class="pn">Storage</span>
              </a>
              <a href="#" class="pi" data-s="backup">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-backup)">
                    <defs>
                      <linearGradient id="menu-backup" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#89ecc8"/>
                        <stop offset="1" stop-color="#1fa87f"/>
                      </linearGradient>
                    </defs>
                    <path d="M16 17A23 23 0 1 1 9.5 37" stroke="url(#menu-backup)" stroke-width="8" stroke-linecap="round" fill="none"/>
                    <path d="m4 10 23 11-22 6Z" fill="#74e3b6" stroke="#74e3b6" stroke-width="3" stroke-linejoin="round"/>
                    <path d="M32 20v13l9 5" fill="none" stroke="#51c99e" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                  </svg>
                </span>
                <span class="pn">Backup</span>
              </a>
              <a href="#" class="pi" data-s="pengaturan">
                <span class="i">
                  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true" fill="url(#menu-pengaturan)">
                    <defs>
                      <linearGradient id="menu-pengaturan" x1="0" y1="0" x2=".25" y2="1">
                        <stop stop-color="#d2dfef"/>
                        <stop offset="1" stop-color="#7087a8"/>
                      </linearGradient>
                    </defs>
                    <path d="M26 4h12l2 7 5 3 7-2 6 10-5 6v8l5 6-6 10-7-2-5 3-2 7H26l-2-7-5-3-7 2-6-10 5-6v-8l-5-6 6-10 7 2 5-3Z M32 20a12 12 0 1 0 .01 0Z" fill-rule="evenodd" stroke-linejoin="round"/>
                    <circle cx="32" cy="32" r="12.5" fill="none" stroke="#637b9f" stroke-width="3"/>
                  </svg>
                </span>
                <span class="pn">Pengaturan</span>
              </a>
            </nav>
          </section>
</template>
