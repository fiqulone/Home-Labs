<script setup lang="ts">
import "./glass.css";
import { passkey } from "./service";
const local = location.hostname === "localhost" || (location.protocol==="https:" && /[a-z]/i.test(location.hostname)&&!location.hostname.includes(":"));
async function loginKey() {
  try {
    await passkey(false);
  } catch (e) {
    error.value = (e as Error).message;
  }
}
import { ref, onMounted, nextTick } from "vue";
const setup = location.pathname === "/setup",
  welcome = location.pathname === "/welcome";
const username = ref(""),
  password = ref(""),
  repeat = ref(""),
  error = ref(""),
  busy = ref(false);
const created = sessionStorage.getItem("created") === "yes";
sessionStorage.removeItem("created");
function goWelcome() {
  location.replace("/setup");
}
function back() {
  location.replace("/welcome");
}
onMounted(() => {
  const repeat = document.getElementById("confirm");
  function eye(b: HTMLButtonElement, show: boolean) {
    const i = b.previousElementSibling as HTMLInputElement;
    i.type = show ? "text" : "password";
    b.setAttribute(
      "aria-label",
      (show ? "Sembunyikan " : "Tampilkan ") +
        (i === repeat ? "konfirmasi " : "") +
        "kata sandi",
    );
    b.innerHTML =
      '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      (show
        ? '<path d="M3 3l18 18M10 5.2A11 11 0 0 1 22 12a16 16 0 0 1-3 4M6 6A16 16 0 0 0 2 12Q9 23 17 18M10 10a3 3 0 0 0 4 4"/>'
        : '<path d="M2 12Q12 -2 22 12Q12 26 2 12Z"/><circle cx="12" cy="12" r="3"/>') +
      "</svg>";
  }

  document.querySelectorAll<HTMLButtonElement>(".eye").forEach((b) => {
    eye(b, false);
    b.onclick = () =>
      eye(
        b,
        (b.previousElementSibling as HTMLInputElement).type === "password",
      );
  });
});
const factor = ref(false),
  code = ref(""),
  invalid = ref("");
async function focusField(id: string, select = false, mark = true) {
  invalid.value = mark ? id : "";
  await nextTick();
  const field = document.getElementById(id) as HTMLInputElement | null;
  field?.focus();
  if (select) field?.select();
}
function syncFields() {
  const read = (id: string) =>
    (document.getElementById(id) as HTMLInputElement | null)?.value;
  username.value = (read("user") ?? username.value).trim();
  password.value = read("pass") ?? password.value;
  if (setup) repeat.value = read("confirm") ?? repeat.value;
  if (factor.value) code.value = read("otp") ?? code.value;
}
async function submit() {
  if (busy.value) return;
  syncFields();
  if (!username.value || !password.value) {
    error.value = "Lengkapi username dan kata sandi.";
    await focusField(username.value ? "pass" : "user");
    return;
  }
  if (setup && [...password.value].length < 8) {
    error.value = "Periksa panjang dan konfirmasi kata sandi.";
    await focusField("pass", true);
    return;
  }
  if (setup && password.value !== repeat.value) {
    error.value = "Periksa panjang dan konfirmasi kata sandi.";
    await focusField("confirm", true);
    return;
  }
  invalid.value = "";
  busy.value = true;
  try {
    const r = await fetch("/_core" + location.pathname, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        username: username.value,
        code: code.value,
        password: password.value,
      }),
    });
    if (r.status === 428 || (r.status === 403 && !setup)) {
      factor.value = true;
      error.value = (await r.json()).error;
      await focusField("otp", true, r.status !== 428);
      return;
    }
    if (!r.ok) {
      error.value =
        r.status === 429
          ? "Terlalu banyak percobaan. Coba lagi nanti."
          : r.status === 401
            ? "Username atau kata sandi salah."
            : "Permintaan ditolak. Periksa data atau status server.";
      if (r.status === 401 && !setup) await focusField("pass", true);
      return;
    }
    password.value = repeat.value = "";
    if (setup) sessionStorage.setItem("created", "yes");
    location.replace(setup ? "/login" : "/");
  } catch {
    error.value = "Server tidak terjangkau.";
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="orbit" aria-hidden="true">
    <svg viewBox="0 0 800 800" fill="none">
      <defs>
        <linearGradient id="arc" x1="0" y1="0" x2=".86" y2=".65">
          <stop stop-color="#86b9ff" stop-opacity=".58" />
          <stop offset="1" stop-color="#86b9ff" stop-opacity="0" />
        </linearGradient>
      </defs>
      <g stroke="url(#arc)">
        <circle cx="674" cy="836" r="210" opacity="0.65" />
        <circle cx="674" cy="836" r="258" opacity="0.24" />
        <circle cx="674" cy="836" r="306" opacity="0.24" />
        <circle cx="674" cy="836" r="354" opacity="0.24" />
        <circle cx="674" cy="836" r="402" opacity="0.65" />
        <circle cx="674" cy="836" r="450" opacity="0.24" />
        <circle cx="674" cy="836" r="498" opacity="0.24" />
        <circle cx="674" cy="836" r="546" opacity="0.24" />
        <circle cx="674" cy="836" r="594" opacity="0.65" />
        <circle cx="674" cy="836" r="642" opacity="0.24" />
        <circle cx="674" cy="836" r="690" opacity="0.24" />
        <circle cx="674" cy="836" r="738" opacity="0.24" />
        <circle cx="674" cy="836" r="786" opacity="0.65" />
      </g>
    </svg>
  </div>
  <main>
    <section id="welcome" v-if="welcome">
      <div class="card">
        <div class="mark" aria-hidden="true">
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.7"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M3 11l9-7 9 7" />
            <path d="M5 10v9h14v-9" />
            <path d="M9.5 19v-5h5v5" />
          </svg>
        </div>
        <h1 tabindex="-1"><span>Selamat datang di</span><b>Home Labs</b></h1>
        <p class="lead">
          Kelola aplikasi, berkas, dan jaringan rumahmu dari satu tempat.
        </p>
        <button id="start" @click="goWelcome" class="cta">
          Mulai setup
          <svg
            aria-hidden="true"
            width="19"
            height="19"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M4 12h16m-7-7 7 7-7 7" />
          </svg>
        </button>
      </div>
    </section>
    <section id="auth" v-else>
      <div class="card">
        <div id="success" role="status" v-show="created">
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M5 12.5l4.5 4.5L19 7.5" /></svg
          >Akun administrator berhasil dibuat. Silakan masuk.
        </div>
        <form
          @submit.prevent="submit"
          tabindex="-1"
          aria-label="Autentikasi Home Labs"
          novalidate
        >
          <div class="fields">
            <div>
              <label for="user">Username</label
              ><input
                id="user"
                name="username"
                v-model.trim="username"
                required
                autocapitalize="none"
                spellcheck="false"
                autocomplete="username"
                enterkeyhint="next"
                placeholder="Masukkan username"
                aria-describedby="uerr"
                :aria-invalid="invalid === 'user' || undefined"
                @input="invalid = ''"
              />
              <p id="uerr" class="error"></p>
            </div>
            <div>
              <label for="pass">Kata sandi</label>
              <div class="control">
                <input
                  id="pass"
                  name="password"
                  v-model="password"
                  :placeholder="
                    setup ? 'Buat kata sandi' : 'Masukkan kata sandi'
                  "
                  type="password"
                  required
                  :autocomplete="setup ? 'new-password' : 'current-password'"
                  :enterkeyhint="setup || factor ? 'next' : 'done'"
                  aria-describedby="rules"
                  :aria-invalid="invalid === 'pass' || undefined"
                  @input="invalid = ''"
                /><button type="button" class="eye"></button>
              </div>
              <p class="hint" id="rules" aria-live="polite">
                {{ setup ? "Minimal 8 karakter" : "" }}
              </p>
            </div>
            <div v-if="factor">
              <label for="otp">Kode autentikator</label
              ><input
                id="otp"
                name="otp"
                inputmode="numeric"
                maxlength="6"
                v-model="code"
                autocomplete="one-time-code"
                enterkeyhint="done"
                :aria-invalid="invalid === 'otp' || undefined"
                @input="invalid = ''"
              />
            </div>
            <div id="again" v-show="setup">
              <label for="confirm">Konfirmasi kata sandi</label>
              <div class="control">
                <input
                  id="confirm"
                  name="confirm-password"
                  v-model="repeat"
                  type="password"
                  autocomplete="new-password"
                  enterkeyhint="done"
                  placeholder="Ulangi kata sandi"
                  aria-describedby="match"
                  :aria-invalid="invalid === 'confirm' || undefined"
                  @input="invalid = ''"
                /><button type="button" class="eye"></button>
              </div>
              <p class="hint" id="match" aria-live="polite"></p>
            </div>
          </div>
          <p class="error" id="error" role="alert" style="margin-top: 12px">
            {{ error }}
          </p>
          <div class="actions">
            <button type="button" id="back" v-show="setup" @click="back">
              Kembali</button
            ><button class="cta" id="submit" :disabled="busy">
              {{ setup ? "Buat akun" : "Masuk" }}
            </button>
          </div>
          <button type="button" v-if="local && !setup" @click="loginKey">
            Masuk dengan passkey
          </button>
        </form>
      </div>
    </section>
  </main>
  <footer aria-hidden="true">&nbsp;</footer>
</template>
