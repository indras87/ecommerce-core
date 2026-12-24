import { fakeApi, screen } from "@core/shared/testing";
import { flushSync, mount, unmount, type Component } from "svelte";
import { afterEach, beforeEach, vi } from "vitest";

export * from "@core/shared/testing";

let mounted: Record<string, unknown>[] = [];
/** Pengganti window.location: mencatat tujuan pengalihan tanpa benar-benar berpindah halaman. */
export const page = { href: "", reload: vi.fn() };

beforeEach(() => {
  page.href = "";
  page.reload = vi.fn();
  vi.stubGlobal("location", page);
  vi.stubGlobal("Clerk", { load: async () => {}, session: { getToken: async () => "token-uji" } });
});

afterEach(() => {
  mounted.forEach((c) => void unmount(c));
  mounted = [];
  document.body.innerHTML = "";
  vi.unstubAllGlobals();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

export function render<P extends Record<string, any>>(component: Component<P, any, any>, props: P) {
  const target = document.body.appendChild(document.createElement("div"));
  mounted.push(mount(component, { target, props }));
  flushSync();
  return screen(target);
}

export function api(routes: Parameters<typeof fakeApi>[0]) {
  const fake = fakeApi(routes);
  vi.stubGlobal("fetch", fake.fetch);
  vi.stubGlobal("XMLHttpRequest", fake.XMLHttpRequest);
  return fake;
}

// Disimpan sebelum tes memasang jam palsu, supaya settle tetap jalan.
const realSetImmediate = setImmediate;

/** Menunggu semua janji yang sudah siap (jawaban API palsu) lalu memperbarui tampilan. */
export async function settle() {
  for (let i = 0; i < 5; i++) {
    await new Promise<void>((r) => realSetImmediate(r));
    flushSync();
  }
}

export async function click(el: HTMLElement) {
  el.click();
  await settle();
}
