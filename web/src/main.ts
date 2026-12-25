import { createApp } from "vue";
const page = location.pathname.slice(1);
document.body.dataset.page = page;
if (!page) {
  document.body.id = "home";
  document.documentElement.dataset.theme = "night";
}
window.addEventListener("pageshow", (e) => {
  if (e.persisted) location.reload();
});
async function boot() {
  const view = page
    ? await import("./Auth.vue")
    : await import("./Dashboard.vue");
  createApp(view.default).mount("#app");
}
boot();
