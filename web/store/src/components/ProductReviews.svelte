<script lang="ts">
  import { ApiError, apiFetch, formatRating, sizedImage, type Page, type ProductReview, type ReviewSummary } from "@core/shared";
  import { formatDate, variantLabel } from "../lib/labels";
  import Stars from "./Stars.svelte";

  /** initial null: gagal dimuat di server; pengunjung bisa mencoba lagi. */
  let { productId, summary, initial, pageSize }: { productId: number; summary: ReviewSummary; initial: Page<ProductReview> | null; pageSize: number } = $props();

  const filters = [
    { key: "", label: "Semua" },
    { key: "photos", label: "Dengan foto" },
    { key: "high", label: "Bintang 4–5" },
    { key: "low", label: "Bintang 1–3" },
  ];
  let filter = $state("");
  let items = $state<ProductReview[]>(initial?.items ?? []);
  let total = $state(initial?.total ?? 0);
  let error = $state(initial ? "" : "Gagal memuat ulasan.");
  let loading = $state(false);

  // Hanya jawaban untuk saringan terakhir yang dipakai.
  let request = 0;
  async function load(next: string, more = false) {
    const mine = ++request;
    filter = next;
    loading = true;
    error = "";
    try {
      const q = new URLSearchParams({ filter: next, limit: String(pageSize), offset: String(more ? items.length : 0) });
      const res = await apiFetch<Page<ProductReview>>(import.meta.env.PUBLIC_API_URL, `/api/products/${productId}/reviews?${q}`);
      if (mine !== request) return;
      const known = new Set(more ? items.map((r) => r.id) : []); // ulasan baru bisa menggeser halaman
      items = [...(more ? items : []), ...res.items.filter((r) => !known.has(r.id))];
      total = res.total;
    } catch (e) {
      if (mine !== request) return;
      if (!more) items = [];
      error = e instanceof ApiError ? e.message : "Gagal memuat ulasan.";
    }
    loading = false;
  }

  let dialog: HTMLDialogElement;
  let photo = $state("");
  function show(url: string) {
    photo = url;
    dialog.showModal();
  }
  const extra = $derived(summary.photoCount - Math.min(summary.photos.length, 4));
</script>

<section id="ulasan" class="scroll-mt-[calc(var(--kop)+1.5rem)]" aria-labelledby="judul-ulasan">
  <h2 id="judul-ulasan" class="mb-5 text-[1.75rem] font-extrabold md:mb-6.5 md:text-[2.125rem]">Ulasan pembeli</h2>
  {#if summary.count === 0}
    <div class="panel-soft space-y-2.5">
      <Stars rating={0} size={28} />
      <p class="font-display text-[1.75rem] font-extrabold text-nila-900">Belum ada ulasan</p>
      <p>Ulasan muncul di sini setelah pembeli menerima barangnya.</p>
    </div>
  {:else}
    <div class="grid items-start gap-7 lg:grid-cols-[27.5rem_1fr] lg:gap-15">
      <div class="bg-kunyit-400 p-6 text-ink md:px-7 md:pt-9 md:pb-8 lg:sticky lg:top-30">
        <p class="flex items-center gap-4 lg:block">
          <span class="font-display text-[6rem] leading-[0.9] font-extrabold tracking-[-0.05em] lg:text-[8.5rem]">{formatRating(summary.average)}</span>
          <span class="font-semibold lg:mt-3 lg:block">dari 5, menurut {summary.count} pembeli</span>
        </p>
        <dl class="mt-5 space-y-1.5 md:mt-7">
          {#each [5, 4, 3, 2, 1] as n (n)}
            <div class="flex items-center gap-3">
              <dt class="w-3.5 font-bold">{n}<span class="sr-only"> bintang</span></dt>
              <dd class="flex flex-1 items-center gap-3">
                <span aria-hidden="true" class="h-3 flex-1 overflow-hidden rounded-full bg-white"><span class="block h-full rounded-full bg-nila-900" style="width:{(summary.stars[n - 1] / summary.count) * 100}%"></span></span>
                <span class="w-7 text-right tabular-nums">{summary.stars[n - 1]}</span>
              </dd>
            </div>
          {/each}
        </dl>
      </div>

      <div class="min-w-0">
        {#if summary.photos.length}
          <ul class="mb-5 flex gap-2 overflow-x-auto" aria-label="Foto dari pembeli">
            {#each summary.photos.slice(0, 4) as u, n (n)}
              <li class="shrink-0"><button type="button" onclick={() => show(u)} aria-label="Perbesar foto pembeli {n + 1}" class="block h-32.5 w-26 cursor-zoom-in overflow-hidden bg-nila-50 -outline-offset-2 md:h-41 md:w-33"><img src={sizedImage(u, 264)} alt="" loading="lazy" class="h-full w-full object-cover" /></button></li>
            {/each}
            {#if extra > 0}
              <li class="shrink-0"><button type="button" onclick={() => load("photos")} class="flex h-32.5 w-26 flex-col items-center justify-center bg-nila-900 text-white transition-colors hover:bg-nila-700 md:h-41 md:w-33"><span class="text-2xl font-extrabold">+{extra}</span><span class="text-sm font-semibold">foto lagi</span></button></li>
            {/if}
          </ul>
        {/if}

        <div class="-m-1 flex gap-2 overflow-x-auto p-1" role="group" aria-label="Saring ulasan">
          {#each filters as f (f.key)}
            <button type="button" aria-pressed={filter === f.key} onclick={() => load(f.key)} class={["chip shrink-0", filter === f.key && "chip-on"]}>{f.label}</button>
          {/each}
        </div>

        <ul class="divide-y divide-line" aria-busy={loading}>
          {#each items as r (r.id)}
            <li class="space-y-3 py-6">
              <div class="flex items-center justify-between gap-4"><Stars rating={r.rating} /><time datetime={r.createdAt} class="text-[0.9375rem] text-mist">{formatDate(r.createdAt)}</time></div>
              {#if r.body}<p class="text-[1.0625rem] wrap-anywhere whitespace-pre-line md:text-lg">{r.body}</p>{/if}
              {#if r.photoUrls.length}
                <div class="flex gap-2">
                  {#each r.photoUrls as u, n (n)}<button type="button" onclick={() => show(u)} aria-label="Perbesar foto {n + 1} dari {r.author}" class="h-27.5 w-22 cursor-zoom-in overflow-hidden bg-nila-50"><img src={sizedImage(u, 176)} alt="" loading="lazy" class="h-full w-full object-cover" /></button>{/each}
                </div>
              {/if}
              <p><span class="font-semibold text-nila-900">{r.author}</span> <span class="text-mist">membeli {variantLabel(r)}</span></p>
              {#if r.reply}<div class="bg-nila-50 px-5 py-4"><p class="text-[0.9375rem] font-bold text-nila-900">Balasan toko</p><p class="mt-1 wrap-anywhere whitespace-pre-line">{r.reply}</p></div>{/if}
            </li>
          {/each}
        </ul>
        {#if error}
          <div class="alert-error mt-6" role="alert">{error} <button type="button" onclick={() => load(filter, items.length > 0)} class="font-semibold underline underline-offset-4">Coba lagi</button></div>
        {:else if !loading && items.length === 0}
          <p class="py-8 text-mist">Tidak ada ulasan untuk saringan ini.</p>
        {:else if items.length < total}
          <button type="button" disabled={loading} onclick={() => load(filter, true)} class="btn-ghost mt-2">{loading ? "Memuat…" : `Muat ${Math.min(pageSize, total - items.length)} ulasan lagi`}</button>
        {/if}
      </div>
    </div>
  {/if}
</section>

<dialog bind:this={dialog} aria-label="Foto dari pembeli" onclick={(e) => e.target === dialog && dialog.close()} class="m-auto max-h-[92dvh] max-w-[94vw] bg-white p-3 backdrop:bg-nila-900/80">
  <div class="flex justify-end pb-2"><button type="button" onclick={() => dialog.close()} class="min-h-11 px-3 font-semibold text-nila-900 underline-offset-4 hover:underline">Tutup</button></div>
  {#if photo}<img src={sizedImage(photo, 1400)} alt="Foto dari pembeli" class="max-h-[78dvh] max-w-full object-contain" />{/if}
</dialog>
