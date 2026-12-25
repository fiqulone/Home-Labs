let leaving = false;
export function showLogin() {
  if (leaving) return;
  leaving = true;
  location.replace("/login");
}
