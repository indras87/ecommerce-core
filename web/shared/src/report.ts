/** Laporan error sisi server toko dan admin ke pemantau (protokol Sentry), tanpa data pribadi. */
export const scrub = (s: string): string =>
  s.replace(/[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/g, "[email]").replace(/(\+?62|\b0)\d[\d -]{7,}\d/g, "[telepon]");

/** DSN kosong atau salah: tidak melakukan apa pun. Tidak pernah melempar. */
export async function reportError(dsn: string | undefined, error: unknown, path: string, fetchImpl: typeof fetch = fetch): Promise<void> {
  try {
    const u = new URL(dsn ?? "");
    const project = u.pathname.replace(/\//g, "");
    if (!u.username || !project) return;
    const event = { level: "error", platform: "node", message: scrub(String(error instanceof Error ? error.message : error)), extra: { path, stack: scrub(error instanceof Error ? (error.stack ?? "") : "") } };
    await fetchImpl(`${u.protocol}//${u.host}/api/${project}/envelope/`, {
      method: "POST",
      headers: { "Content-Type": "application/x-sentry-envelope", "X-Sentry-Auth": `Sentry sentry_version=7, sentry_key=${u.username}` },
      body: `{}\n{"type":"event"}\n${JSON.stringify(event)}\n`,
      signal: AbortSignal.timeout(5000),
    });
  } catch {
    // Pemantau mati tidak boleh mengganggu halaman.
  }
}
