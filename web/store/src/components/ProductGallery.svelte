<script lang="ts">
  import type { ProductDetail } from "@core/shared";
  import VariantPicker from "./VariantPicker.svelte";

  let { product }: { product: ProductDetail } = $props();
  let color = $state<string | null>(null);
  // images[color] bisa hilang; pakai gambar pertama sebagai cadangan.
  const image = $derived((color && product.images[color]) || Object.values(product.images)[0] || "");
</script>

<div class="grid gap-8 md:grid-cols-2">
  <div class="aspect-square bg-slate-100">
    {#if image}<img src={image} alt={product.name} class="h-full w-full object-cover" />{/if}
  </div>
  <div>
    <h1 class="text-2xl font-semibold">{product.name}</h1>
    <p class="mt-1 text-slate-500">{product.shortDescription}</p>
    <div class="mt-6"><VariantPicker {product} onColor={(c) => (color = c)} /></div>
    <p class="mt-8 whitespace-pre-line text-sm text-slate-700">{product.description}</p>
  </div>
</div>
