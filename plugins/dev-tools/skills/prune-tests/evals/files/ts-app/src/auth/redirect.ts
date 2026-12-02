const ALLOWED_HOSTS = new Set(["app.example.com", "docs.example.com"]);

/** Returns a safe post-login redirect target, falling back to "/". */
export function safeRedirect(target: string | null): string {
  if (!target) return "/";
  if (target.startsWith("/") && !target.startsWith("//")) return target;
  try {
    const url = new URL(target);
    if (url.protocol === "https:" && ALLOWED_HOSTS.has(url.hostname)) return url.toString();
  } catch {
    /* not a URL */
  }
  return "/";
}
