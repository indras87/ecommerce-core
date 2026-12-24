// Alat bantu tes komponen untuk store dan admin. Tidak diekspor dari index: hanya dipakai berkas .test.ts.

export type Call = { method: string; path: string; body: any; token: string | null };

/** Jawaban gagal dari API, dengan bentuk error yang sama dengan backend. */
export const fail = (status: number, code: string, message: string, details?: unknown) =>
  new Response(JSON.stringify({ error: { code, message, details } }), { status });

type Reply = unknown | ((body: any, url: URL) => unknown);

/**
 * Pengganti `fetch`. Kunci rute: "METHOD /path". Nilai: isi JSON, Response, atau fungsi (boleh async).
 * Rute yang tidak disiapkan melempar error, sehingga panggilan API yang tidak diharapkan membuat tes gagal.
 */
export function fakeApi(routes: Record<string, Reply>) {
  const calls: Call[] = [];
  const impl = async (input: string | URL | Request, init: RequestInit = {}): Promise<Response> => {
    const url = new URL(String(input));
    const method = init.method ?? "GET";
    const token = new Headers(init.headers).get("Authorization");
    const body = typeof init.body === "string" ? JSON.parse(init.body) : init.body;
    calls.push({ method, path: url.pathname + url.search, body, token });
    const key = `${method} ${url.pathname}`;
    if (!(key in routes)) throw new Error(`rute tidak disiapkan: ${key}`);
    const route = routes[key];
    const out = typeof route === "function" ? await route(body, url) : route;
    if (out instanceof Response) return out.clone();
    return out === undefined ? new Response(null, { status: 204 }) : new Response(JSON.stringify(out));
  };
  /** Unggahan memakai XMLHttpRequest; rutenya sama dengan fetch. */
  const uploads: FakeXhr[] = [];
  class FakeXhr {
    upload: { onprogress?: (e: object) => void } = {};
    onload?: () => void;
    onerror?: () => void;
    onloadend?: () => void;
    status = 0;
    responseText = "";
    #url = "";
    #aborted = false;
    open(_: string, url: string) {
      this.#url = url;
    }
    abort() {
      this.#aborted = true;
      this.onloadend?.();
    }
    async send(body: FormData) {
      uploads.push(this);
      try {
        const res = await impl(this.#url, { method: "POST", body });
        this.status = res.status;
        this.responseText = await res.text();
        if (!this.#aborted) this.onload?.();
      } catch {
        if (!this.#aborted) this.onerror?.();
      }
      if (!this.#aborted) this.onloadend?.();
    }
  }
  /** Melaporkan persen terkirim untuk unggahan ke-n (urut mulai 0). */
  const progress = (n: number, percent: number) => uploads[n].upload.onprogress?.({ lengthComputable: true, loaded: percent, total: 100 });
  return { calls, routes, fetch: impl as typeof fetch, XMLHttpRequest: FakeXhr as unknown as typeof XMLHttpRequest, progress };
}

/** Janji yang diselesaikan dari luar, untuk mengatur urutan jawaban server. */
export function deferred<T>() {
  let resolve!: (v: T) => void;
  const promise = new Promise<T>((r) => (resolve = r));
  return { promise, resolve };
}

/** Pencarian elemen seperti cara pengguna melihatnya: label, teks tombol, dan teks halaman. */
export function screen(root: ParentNode & { textContent: string | null }) {
  const clean = (s: string | null | undefined) => (s ?? "").replace(/[\s ]+/g, " ").trim();
  const named = (el: Element) => clean(el.getAttribute("aria-label")) || clean(el.textContent);
  const match = (name: string | RegExp) => (s: string) => (typeof name === "string" ? s === name : name.test(s));
  const need = <T>(el: T | undefined | null, what: string): T => {
    if (!el) throw new Error(`tidak ditemukan: ${what}\n${clean(root.textContent)}`);
    return el;
  };
  const all = <T extends Element>(sel: string) => [...root.querySelectorAll<T>(sel)];
  const buttons = (name: string | RegExp) => all<HTMLButtonElement>("button").filter((b) => match(name)(named(b)));
  return {
    /** Teks halaman; elemen yang bersebelahan dipisah spasi seperti tampak di layar. */
    text: () => {
      const copy = document.createElement("div");
      copy.innerHTML = (root as Element).innerHTML.replace(/<\/\w+>|<br\b[^>]*>/g, "$& ");
      return clean(copy.textContent);
    },
    buttons,
    button: (name: string | RegExp) => need(buttons(name)[0], `tombol ${name}`),
    link: (name: string | RegExp) => need(all<HTMLAnchorElement>("a").find((a) => match(name)(named(a))), `tautan ${name}`),
    /** Isian lewat aria-label, label for, atau label pembungkus. */
    field: <T extends HTMLElement = HTMLInputElement>(name: string | RegExp): T => {
      const direct = all<T>("input,select,textarea").find((el) => match(name)(clean(el.getAttribute("aria-label"))));
      if (direct) return direct;
      const label = need(all<HTMLLabelElement>("label").find((l) => match(name)(clean(l.textContent)) || match(name)(clean(l.firstChild?.textContent))), `isian ${name}`);
      const id = label.getAttribute("for");
      return need(id ? all<T>("input,select,textarea").find((el) => el.id === id) : label.querySelector<T>("input,select,textarea"), `isian untuk label ${name}`);
    },
    alert: () => all("[role=alert]").map((e) => clean(e.textContent)).filter(Boolean).join(" | "),
  };
}

/** Mengisi kolom dan memicu event yang didengar Svelte. */
export function fill(el: HTMLElement, value: string) {
  (el as HTMLInputElement).value = value;
  // happy-dom belum mengenal :checked pada <option>, padahal itu yang dibaca bind:value milik Svelte.
  if (el instanceof HTMLSelectElement) el.querySelector = ((q: string) => (q === ":checked" ? el.options[el.selectedIndex] : Element.prototype.querySelector.call(el, q))) as typeof el.querySelector;
  el.dispatchEvent(new Event("input", { bubbles: true }));
  el.dispatchEvent(new Event("change", { bubbles: true }));
}

/** Memilih berkas pada input file. */
export function chooseFiles(el: HTMLInputElement, ...files: File[]) {
  Object.defineProperty(el, "files", { value: files, configurable: true });
  el.dispatchEvent(new Event("change", { bubbles: true }));
}

export const image = (name: string, size = 10) => new File([new Uint8Array(size)], name, { type: "image/jpeg" });
