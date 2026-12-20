import { apiFetch, type ApiFetchOptions } from "@core/shared";

type Opts = Omit<ApiFetchOptions, "token">;

/** Untuk kode server (frontmatter Astro): token sesi Clerk dari locals. */
export async function serverApi<T>(locals: App.Locals, path: string, opts: Opts = {}): Promise<T> {
  const token = await locals.auth().getToken();
  return apiFetch<T>(import.meta.env.API_URL, path, { ...opts, token });
}

/** Untuk island Svelte (browser): token sesi Clerk dari window.Clerk. */
export async function clientToken(): Promise<string | null> {
  const clerk = (window as unknown as { Clerk?: { load?: () => Promise<void>; session?: { getToken: () => Promise<string | null> } } }).Clerk;
  if (!clerk) return null;
  await clerk.load?.();
  return (await clerk.session?.getToken()) ?? null;
}

export async function clientApi<T>(path: string, opts: Opts = {}): Promise<T> {
  return apiFetch<T>(import.meta.env.PUBLIC_API_URL, path, { ...opts, token: await clientToken() });
}
