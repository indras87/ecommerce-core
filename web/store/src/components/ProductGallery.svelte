<script lang="ts">
  import type { ProductDetail } from "@core/shared";
  import VariantPicker from "./VariantPicker.svelte";
  import PhotoZoom from "./PhotoZoom.svelte";
  import { productPhotos } from "../lib/gallery";
  import { formatRating, sizedImage } from "@core/shared";
  import Stars from "./Stars.svelte";
  import { RETURN_DAYS } from "../lib/promo";

  let { product }: { product: ProductDetail } = $props();
  const photos = productPhotos(product);
  let index = $state(0);
  // images[color] bisa hilang; foto yang sedang tampil dipertahankan.
  function showColor(c: string | null) {
    const i = photos.findIndex((p) => c && p.url === product.images[c]);
    if (i >= 0) index = i;
  }
  const notes = [
    { title: "Deskripsi", text: product.description },
    { title: "Pengiriman", text: "Dikirim ke seluruh Indonesia. Ongkir dihitung dari alamat Anda saat checkout." },
    { title: "Retur", text: `Bisa diajukan sampai ${RETURN_DAYS} hari setelah barang diterima.` },
  ].filter((n) => n.text);
</script>

<div class="grid gap-8 md:grid-cols-[1.2fr_1fr] md:gap-10 lg:grid-cols-[1fr_30rem] lg:gap-15">
  <div class="flex min-w-0 flex-col gap-2 md:self-start lg:flex-row-reverse">
    <div class="min-w-0 flex-1"><PhotoZoom {photos} bind:index /></div>
    {#if photos.length > 1}
      <!-- Layar lebar: kolom setinggi foto utama dan bisa digulir. Layar kecil: baris yang digeser. -->
      <div class="relative lg:w-26 lg:shrink-0">
        <ul class="flex gap-2 overflow-auto lg:absolute lg:inset-0 lg:flex-col" aria-label="Pilih foto">
          {#each photos as p, i (p.url)}
            <li class="shrink-0">
              <button type="button" aria-label={p.alt} aria-pressed={i === index} onclick={() => (index = i)} class={["block aspect-[4/5] w-18 overflow-hidden bg-nila-50 -outline-offset-2 lg:w-full", i === index ? "outline-2 outline-nila-900" : "opacity-80 hover:opacity-100"]}>
                <img src={sizedImage(p.url, 240)} alt="" width="104" height="130" loading="lazy" class="h-full w-full object-cover" />
              </button>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  </div>
  <div>
    <h1 class="text-[2.5rem] font-extrabold md:text-6xl">{product.name}</h1>
    <p class="mt-4 text-lg text-mist">{product.shortDescription}</p>
    {#if product.reviews?.count}
      <p class="mt-2 flex items-center gap-2.5"><Stars rating={product.reviews.average} /><span class="font-bold text-nila-900">{formatRating(product.reviews.average)}</span><a href="#ulasan" class="link inline-flex min-h-11 items-center">{product.reviews.count} ulasan</a></p>
    {/if}
    <div class="mt-4"><VariantPicker {product} onColor={showColor} /></div>
    <dl class="mt-7 divide-y divide-line border-t border-line">
      {#each notes as n (n.title)}
        <div class="py-4">
          <dt class="font-bold text-nila-900">{n.title}</dt>
          <dd class="mt-0.5 max-w-prose whitespace-pre-line">{n.text}</dd>
        </div>
      {/each}
    </dl>
  </div>
</div>
