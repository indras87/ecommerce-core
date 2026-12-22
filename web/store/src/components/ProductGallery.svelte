<script lang="ts">
  import type { ProductDetail } from "@core/shared";
  import VariantPicker from "./VariantPicker.svelte";

  let { product }: { product: ProductDetail } = $props();
  let color = $state<string | null>(null);
  // images[color] bisa hilang; pakai gambar pertama sebagai cadangan.
  const image = $derived((color && product.images[color]) || Object.values(product.images)[0] || "");
</script>

<div class="grid gap-8 md:grid-cols-[1.1fr_1fr] md:gap-12">
  <div class="aspect-[4/5] overflow-hidden rounded-sm bg-nila-50 md:sticky md:top-24 md:self-start">
    {#if image}<img src={image} alt={product.name} width="800" height="1000" fetchpriority="high" class="h-full w-full object-cover" />{/if}
  </div>
  <div>
    <h1 class="font-display text-4xl font-extrabold tracking-tight">{product.name}</h1>
    <p class="mt-2 text-mist">{product.shortDescription}</p>
    <div class="mt-6"><VariantPicker {product} onColor={(c) => (color = c)} /></div>
    <p class="mt-8 max-w-prose whitespace-pre-line text-sm leading-relaxed text-ink">{product.description}</p>
  </div>
</div>
