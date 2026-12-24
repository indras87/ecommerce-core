<script lang="ts">
  import { ApiError, MAX_REVIEW_BODY, sizedImage, type OrderItem } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { variantLabel } from "../lib/labels";
  import PhotoUploader from "./PhotoUploader.svelte";
  import StarInput from "./StarInput.svelte";
  import Stars from "./Stars.svelte";

  type Item = Pick<OrderItem, "id" | "productId" | "name" | "size" | "color" | "image" | "review">;
  let { orderId, items, reviewerName, preset }: { orderId: number; items: Item[]; reviewerName: string; preset?: { item: number; rating: number } } = $props();

  type Draft = { rating: number; body: string; photoUrls: string[]; uploading: boolean };
  let drafts = $state<Record<number, Draft>>(
    Object.fromEntries(items.map((i) => [i.id, { rating: preset?.item === i.id ? preset.rating : (i.review?.rating ?? 0), body: i.review?.body ?? "", photoUrls: [...(i.review?.photoUrls ?? [])], uploading: false }])),
  );
  let loading = $state(false);
  let message = $state("");
  let sent = $state(false);

  const changed = (i: Item) => {
    const d = drafts[i.id];
    if (d.rating === 0) return false;
    return !i.review || d.rating !== i.review.rating || d.body.trim() !== i.review.body || d.photoUrls.join() !== i.review.photoUrls.join();
  };
  const toSend = $derived(items.filter(changed));
  const uploading = $derived(Object.values(drafts).some((d) => d.uploading));
  const waiting = $derived(items.filter((i) => drafts[i.id].rating === 0));
  const button = $derived(
    loading ? "Mengirim…" : toSend.length > 0 && toSend.every((i) => i.review) ? "Simpan perubahan" : toSend.length > 1 ? `Kirim ${toSend.length} ulasan` : "Kirim ulasan",
  );

  async function submit(e: Event) {
    e.preventDefault();
    if (loading || uploading || toSend.length === 0) return;
    loading = true;
    message = "";
    try {
      await clientApi(`/api/orders/${orderId}/reviews`, {
        method: "PUT",
        body: { items: toSend.map((i) => ({ orderItemId: i.id, rating: drafts[i.id].rating, body: drafts[i.id].body.trim(), photoUrls: $state.snapshot(drafts[i.id].photoUrls) })) },
      });
      sent = true;
      scrollTo({ top: 0 });
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Ulasan belum terkirim. Periksa koneksi Anda, lalu kirim lagi. Isian Anda masih ada di halaman ini.";
    }
    loading = false;
  }
  const visible = $derived(toSend.find((i) => i.productId && !i.review?.hidden));
</script>

{#if sent}
  <div class="on-dark grid bg-nila-700 text-white lg:grid-cols-2">
    <div class="flex flex-col items-start justify-center gap-5 p-6 md:gap-7 md:p-14">
      <div role="status">
        <h1 class="text-[2.875rem] leading-none font-extrabold md:text-[4.75rem]">Terima kasih{reviewerName === "Pembeli" ? "" : `, ${reviewerName.split(" ")[0]}`}</h1>
        <p class="mt-5 max-w-130 text-[1.0625rem] md:text-xl">
          {visible ? "Ulasan Anda sudah tampil di halaman produk." : "Ulasan Anda sudah tersimpan."}
          {#if waiting.length}{waiting.map((i) => i.name).join(", ")} masih bisa diulas dari halaman pesanan.{/if}
        </p>
      </div>
      <div class="flex flex-wrap gap-2.5">
        {#if visible}<a href="/products/{visible.productId}#ulasan" class="btn-accent">Lihat di halaman produk</a>{/if}
        <a href="/orders/{orderId}" class="btn-light">Kembali ke pesanan</a>
      </div>
    </div>
    <ul class="flex flex-col items-center justify-center gap-7 overflow-clip bg-nila-600 px-5 py-12 md:min-h-160">
      {#each toSend as i, n (i.id)}
        {@const d = drafts[i.id]}
        <li class="lembar w-full max-w-100 space-y-3 rounded-sm bg-white p-5 text-ink shadow-2xl shadow-black/30" style="--miring:{n % 2 ? 2.5 : -2.5}deg;--urut:{n}">
          <div class="flex items-center gap-3">
            {#if i.image}<img src={sizedImage(i.image, 96)} alt="" width="48" height="60" class="h-15 w-12 object-cover" />{/if}
            <div><p class="text-[1.0625rem] font-bold text-nila-900">{i.name}</p><Stars rating={d.rating} /></div>
          </div>
          {#if d.body.trim()}<p class="wrap-anywhere whitespace-pre-line">{d.body.trim()}</p>{/if}
          {#if d.photoUrls.length}<div class="flex gap-2">{#each d.photoUrls as u (u)}<img src={sizedImage(u, 152)} alt="" width="76" height="95" class="h-24 w-19 object-cover" />{/each}</div>{/if}
          <p class="text-sm text-mist">{reviewerName} membeli {variantLabel(i)}</p>
        </li>
      {/each}
    </ul>
  </div>
{:else}
  <nav aria-label="Jejak halaman" class="md:-mt-3">
    <ol class="flex flex-wrap items-center gap-x-2.5">
      <li><a href="/orders/{orderId}" class="link inline-flex min-h-11 items-center">Pesanan #{orderId}</a></li>
      <li aria-hidden="true" class="text-mist">/</li>
      <li aria-current="page" class="text-mist">Ulasan</li>
    </ol>
  </nav>
  <h1 class="page-title mt-4 !mb-3">Beri ulasan</h1>
  <p class="max-w-180 text-mist md:text-lg">Cukup bintangnya saja, atau tambahkan cerita dan foto supaya pembeli lain terbantu.</p>

  <form class="mt-7 grid items-start gap-5 md:mt-9 lg:grid-cols-[1fr_27.5rem] lg:gap-15" onsubmit={submit}>
    <div class="min-w-0 space-y-3.5 md:space-y-4.5">
      {#each items as i (i.id)}
        {@const d = drafts[i.id]}
        <section class={["rounded-md border p-5 md:p-7", d.rating ? "border-nila-900 bg-nila-50 outline outline-nila-900" : "border-edge"]} aria-labelledby="barang-{i.id}">
          <div class="flex flex-wrap items-center gap-x-6 gap-y-3 md:flex-nowrap">
            <div class="aspect-[4/5] w-14 shrink-0 bg-nila-50 md:w-24">{#if i.image}<img src={sizedImage(i.image, 192)} alt="" width="96" height="120" class="h-full w-full object-cover" />{/if}</div>
            <div class="contents md:block">
              <div class="min-w-0 max-md:flex-1">
                <h2 id="barang-{i.id}" class="text-xl font-bold md:text-[1.375rem]">{i.name}</h2>
                <p class="text-mist">{variantLabel(i)}</p>
              </div>
              <div class="max-md:w-full md:mt-1.5"><StarInput bind:value={d.rating} name="bintang-{i.id}" label="Bintang untuk {i.name}" /></div>
            </div>
          </div>
          {#if i.review?.hidden}
            <p class="mt-4 alert-error"><strong>Disembunyikan toko.</strong> Isinya melanggar aturan ulasan. Setelah Anda ubah, toko akan memeriksanya lagi.</p>
          {/if}
          {#if d.rating}
            <div class="mt-5 space-y-5 md:mt-6">
              <div>
                <label for="cerita-{i.id}" class="field-label">Cerita Anda, boleh dikosongkan</label>
                <textarea id="cerita-{i.id}" rows="3" maxlength={MAX_REVIEW_BODY} bind:value={d.body} placeholder="Bahannya, ukurannya, atau hal yang perlu diketahui pembeli lain." class="field block w-full"></textarea>
                <p class="mt-1.5 text-sm text-mist">{d.body.length}/{MAX_REVIEW_BODY}</p>
              </div>
              <PhotoUploader bind:urls={d.photoUrls} bind:uploading={d.uploading} />
            </div>
          {/if}
        </section>
      {/each}
    </div>

    <aside class="on-dark panel-dark space-y-3.5 lg:sticky lg:top-30">
      <h2 class="block-title">Ulasan Anda</h2>
      <ul class="space-y-3.5">
        {#each items as i (i.id)}
          <li class="flex justify-between gap-4"><span>{i.name}</span><span class="shrink-0 font-semibold">{drafts[i.id].rating ? `${drafts[i.id].rating} bintang` : "Belum diisi"}</span></li>
        {/each}
      </ul>
      <p class="flex justify-between gap-4 border-t border-nila-600 pt-3.5"><span>Tampil dengan nama</span><span class="font-semibold">{reviewerName}</span></p>
      <button type="submit" disabled={loading || uploading || toSend.length === 0} class="btn-accent w-full">{button}</button>
      <p class="text-[0.9375rem]">
        {#if waiting.length === items.length}Beri bintang minimal untuk satu barang.{:else if uploading}Tunggu sampai foto selesai diunggah.{:else}Ulasan langsung tampil di halaman produk dan bisa Anda ubah kapan saja.{/if}
      </p>
      {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
    </aside>
  </form>
{/if}

<style>
  .lembar {
    rotate: var(--miring);
  }
  @media (prefers-reduced-motion: no-preference) {
    .lembar {
      animation: jatuh 700ms cubic-bezier(0.23, 1, 0.32, 1) calc(var(--urut) * 120ms + 150ms) both;
    }
  }
  @keyframes jatuh {
    from {
      opacity: 0;
      translate: 0 -3rem;
      rotate: 0deg;
    }
  }
</style>
