export type ThemeMode = "system" | "light" | "dark";

export function applyTheme(mode: ThemeMode): void {
  const meta = document.querySelector('meta[name="color-scheme"]');
  if (!meta) return;
  if (mode === "system") {
    meta.setAttribute("content", "light dark");
    try {
      localStorage.removeItem("color-scheme");
    } catch {}
  } else {
    meta.setAttribute("content", mode);
    try {
      localStorage.setItem("color-scheme", mode);
    } catch {}
  }
}

export function getStoredTheme(): ThemeMode {
  try {
    const v = localStorage.getItem("color-scheme");
    if (v === "light" || v === "dark") return v;
  } catch {}
  return "system";
}
