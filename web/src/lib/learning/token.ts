const STORAGE_KEY = "traya_token";

export function saveTrayaToken(token: string) {
  try {
    window.sessionStorage.setItem(STORAGE_KEY, token);
  } catch {}
}

export function readTrayaToken(): string | null {
  try {
    return window.sessionStorage.getItem(STORAGE_KEY);
  } catch {
    return null;
  }
}

export function buildLearningURL(token: string | null, section?: string): string | null {
  const base = process.env["NEXT_PUBLIC_LEARNING_URL"]?.replace(/\/+$/, "");
  if (!base) return null;

  const params = new URLSearchParams({
    version: "v2",
    cross: "no",
    preventBack: "true",
    hideHeader: "true",
  });
  if (section) params.set("section", section);

  const path = token ? `/${encodeURIComponent(token)}` : "";
  return `${base}${path}?${params.toString()}`;
}
