<script lang="ts">
  import type { ProductDetail } from "@core/shared";
  import VariantPicker from "./VariantPicker.svelte";
  import { sizedImage } from "../lib/image";
  import { colorLabel } from "../lib/labels";
  import { RETURN_DAYS } from "../lib/promo";

  let { product }: { product: ProductDetail } = $props();
  let color = $state<string | null>(null);
  // images[color] bisa hilang; pakai gambar pertama sebagai cadangan.
  const image = $derived((color && product.images[color]) || Object.values(product.images)[0] || "");
  const photos = Object.entries(product.images);
  const notes = [
    { title: "Deskripsi", text: product.description },
    { title: "Pengiriman", text: "Dikirim ke seluruh Indonesia. Ongkir dihitung dari alamat Anda saat checkout." },
    { title: "Retur", text: `Bisa diajukan sampai ${RETURN_DAYS} hari setelah barang diterima.` },
  ].filter((n) => n.text);
</script>

<div class="grid gap-8 md:grid-cols-[1.2fr_1fr] md:gap-10 lg:grid-cols-[1fr_30rem] lg:gap-15">
  <div class="flex flex-col gap-2 md:self-start lg:flex-row-reverse">
    <div class="aspect-[4/5] min-w-0 flex-1 overflow-hidden bg-nila-50">
      {#if image}<img src={sizedImage(image, 1200)} alt={product.name} width="800" height="1000" fetchpriority="high" class="h-full w-full object-cover" />{/if}
    </div>
    {#if photos.length > 1}
      <div class="flex gap-2 lg:flex-col">
        {#each photos as [c, url] (c)}
          <button type="button" aria-label="Lihat foto warna {colorLabel(c)}" aria-pressed={url === image} onclick={() => (color = c)} class={["aspect-[4/5] w-21 overflow-hidden bg-nila-50 outline-offset-0 lg:w-26", url === image ? "outline-2 outline-nila-900" : "hover:outline hover:outline-edge"]}>
            <img src={sizedImage(url, 240)} alt="" width="104" height="130" class="h-full w-full object-cover" />
          </button>
        {/each}
      </div>
    {/if}
  </div>
  <div>
    <h1 class="text-[2.5rem] font-extrabold md:text-6xl">{product.name}</h1>
    <p class="mt-4 text-lg text-mist">{product.shortDescription}</p>
    <div class="mt-4"><VariantPicker {product} onColor={(c) => (color = c)} /></div>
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
