const retry = document.querySelector("button");
async function reconnect() {
  if (retry.disabled) return;
  retry.disabled = true;
  retry.textContent = "Checking…";
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 15000);
  try {
    const response = await fetch("/healthz", { cache: "no-store", signal: controller.signal });
    if (response.ok) {
      location.reload();
      return;
    }
  } catch {
    // Keep the offline page visible while the server is unreachable.
  } finally {
    clearTimeout(timer);
  }
  retry.disabled = false;
  retry.textContent = "Try again";
  document.querySelector("p").textContent = "Still offline. Check your connection and try again.";
}
retry.onclick = reconnect;
window.addEventListener("online", reconnect);
