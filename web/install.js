// Keep pairing independent of installation and service worker availability.
if ("serviceWorker" in navigator && isSecureContext) {
  navigator.serviceWorker.register("/sw.js").catch(() => {
    console.warn("Drift's offline screen is unavailable.");
  });
  const options = document.getElementById("install-options");
  const button = document.getElementById("install");
  const help = document.getElementById("install-help");
  const standalone = matchMedia("(display-mode: standalone)");
  let pending;
  options.hidden = standalone.matches || navigator.standalone === true;
  if (/iPhone|iPad|iPod/.test(navigator.userAgent) ||
      (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1)) {
    help.textContent = "To install Drift, open Share in Safari and choose Add to Home Screen.";
  }
  window.addEventListener("beforeinstallprompt", (event) => {
    if (options.hidden) return;
    event.preventDefault();
    pending = event;
    button.hidden = false;
    help.hidden = true;
  });
  button.addEventListener("click", async () => {
    if (!pending) return;
    const prompt = pending;
    pending = null;
    button.hidden = true;
    try {
      await prompt.prompt();
      if ((await prompt.userChoice).outcome === "accepted") {
        options.hidden = true;
        return;
      }
    } catch {
      // Some browsers only allow installation from their own menu.
    }
    help.hidden = false;
  });
  window.addEventListener("appinstalled", () => {
    pending = null;
    options.hidden = true;
  });
}
