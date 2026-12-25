<template>
    <dialog id="sm" aria-labelledby="smTitle">
      <div class="smTop">
        <h2 id="smTitle">Storage Manager</h2>
        <button type="button" id="smClose" autofocus aria-label="Tutup Storage Manager">
          <svg
            width="22"
            height="22"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M6 6l12 12M18 6 6 18" />
          </svg>
        </button>
      </div>
      <div class="smTabs">
        <div role="tablist" aria-label="Tampilan storage">
          <button id="smStorage" role="tab" aria-selected="true" aria-controls="smRows">Storage</button>
          <button id="smDrive" role="tab" aria-selected="false" tabindex="-1" aria-controls="smRows">
            Drive
          </button>
        </div>
        <button class="smLocked" id="smCreate" aria-describedby="smNote">
          <svg
            width="17"
            height="17"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path
              d="M6 10h12a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Zm1 0V7a5 5 0 0 1 10 0v3m-5 5v2"
            />
          </svg>
          Buat storage
        </button>
      </div>
      <div id="smRows" role="tabpanel" tabindex="0" aria-labelledby="smStorage"></div>
      <div class="smBottom">
        <div id="smNote" role="status" hidden></div>
        <div class="smAction">
          <span id="smMeta"></span>
          <button id="smMerge" class="smLocked" aria-describedby="smNote">
            <svg
              width="17"
              height="17"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path
                d="M6 10h12a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Zm1 0V7a5 5 0 0 1 10 0v3m-5 5v2"
              />
            </svg>
            Gabungkan storage
          </button>
        </div>
      </div>
    </dialog>
</template>
