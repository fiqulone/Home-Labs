import { showLogin } from "./session";
import { askText } from "./decision";
export async function request(
  path: string,
  body?: unknown,
  method = body === undefined ? "GET" : "POST",
  headers: Record<string, string> = {},
) {
  const form = body instanceof FormData;
  const r = await fetch("/_core/" + path, {
    method,
    headers: form
      ? headers
      : { "Content-Type": "application/json", ...headers },
    body: form ? body : JSON.stringify(body),
  });
  if (r.status === 401 && path !== "login") showLogin();
  const result = await r.json().catch(() => ({}));
  if (!r.ok)
    throw Error(result.error || "Permintaan ditolak (" + r.status + ").");
  return result;
}
export async function remove(path: string, mode = "permanent") {
  const plan = await request(path + "/removal-plan?mode=" + mode);
  if (plan.blocked)
    throw Error("Dilindungi atau masih digunakan. Penghapusan diblokir.");
  const ports = plan.ports?.length ? " Aturan firewall port " + plan.ports.join(", ") + " akan ditutup." : "";
  const message = mode === "keep-data"
    ? "Lepas " + plan.name + "? Aplikasi berhenti." + ports + " Data tetap disimpan di folder terpisah" + (plan.folder ? " dari " + plan.folder : "") + " dan tidak terhapus. Ketik nama persis untuk melanjutkan."
    : "Hapus permanen " + plan.name + "? Aplikasi dan seluruh datanya" + (plan.folder ? " di " + plan.folder : "") + " akan terhapus permanen dan tidak bisa dibatalkan." + ports + " Ketik nama persis untuk melanjutkan.";
  if (await askText(message, plan.name) !== plan.name) return false;
  const result = await request(path, undefined, "DELETE", {
    "X-Confirmation-Token": plan.confirmationToken,
    "X-Confirm-Name": plan.name,
    "X-Removal-Mode": mode,
  });
  return result?.keptData ? result : true;
}
export async function passkey(create: boolean) {
  if (
    location.hostname !== "localhost" &&
    (location.protocol !== "https:" ||
      !/[a-z]/i.test(location.hostname) ||
      location.hostname.includes(":"))
  )
    throw Error(
      "Buka melalui localhost atau hostname HTTPS untuk memakai passkey.",
    );
  if (!window.PublicKeyCredential)
    throw Error("Perangkat tidak mendukung passkey.");
  const path = "security/passkeys/registrations";
  const info = create
    ? await request(path, {})
    : await request("login", {}, "POST", { "X-Passkey": "begin" });
  const options = info.options.publicKey;
  const parser = PublicKeyCredential as any;
  const key = create
    ? await navigator.credentials.create({
        publicKey: parser.parseCreationOptionsFromJSON(options),
      })
    : await navigator.credentials.get({
        publicKey: parser.parseRequestOptionsFromJSON(options),
      });
  if (!key) throw Error("Verifikasi dibatalkan.");
  if (create) await request(path + "/" + info.id + "/verify", key);
  else {
    await request("login", key, "POST", { "X-Passkey": info.id });
    location.replace("/");
  }
}
