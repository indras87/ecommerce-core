<script lang="ts">
  import type { ProductDetail } from "@core/shared";
  import { addToCart } from "../stores/cart";
  import { colorLabel } from "../lib/labels";
  import Stepper from "./Stepper.svelte";
  import { colorsOf, findVariant, isSoldOut, priceLabel, sizesOf } from "../lib/variants";

  let { product, onColor }: { product: ProductDetail; onColor?: (color: string | null) => void } = $props();

  const sizes = sizesOf(product.variants);
  const colors = colorsOf(product.variants);
  let size = $state<string | null>(null);
  let color = $state<string | null>(null);
  let quantity = $state(1);
  let added = $state(false);

  const selected = $derived(findVariant(product.variants, size, color));
  const maxQty = $derived(selected ? Math.min(selected.stock, 20) : 1);

  // Ukuran dan warna dinonaktifkan jika tidak ada varian berstok untuk kombinasi dengan pilihan lain.
  const sizeDisabled = (s: string) => isSoldOut(color ? findVariant(product.variants, s, color) : product.variants.find((v) => v.size === s && v.stock > 0));
  const colorDisabled = (c: string) => isSoldOut(size ? findVariant(product.variants, size, c) : product.variants.find((v) => v.color === c && v.stock > 0));

  function pick(kind: "size" | "color", value: string) {
    if (kind === "size") size = value;
    else {
      color = value;
      onColor?.(value);
    }
    quantity = 1;
    added = false;
  }

  function add() {
    if (!selected || isSoldOut(selected)) return;
    const q = Math.min(Math.max(1, Math.floor(quantity) || 1), maxQty);
    addToCart(
      {
        variantId: selected.id,
        quantity: q,
        name: product.name,
        sku: selected.sku,
        size: selected.size,
        color: selected.color,
        image: product.images[selected.color] ?? Object.values(product.images)[0] ?? "",
        price: selected.price,
      },
      selected.stock,
    );
    added = true;
    setTimeout(() => (added = false), 2500);
  }
</script>

{#snippet option(kind: "size" | "color", value: string, text: string, on: boolean, off: boolean)}
  <button
    type="button"
    disabled={off}
    aria-pressed={on}
    class={["min-h-12 min-w-14 rounded-md border px-5 font-semibold transition-colors", on ? "border-nila-900 bg-nila-900 text-white" : "border-edge bg-white text-nila-900 enabled:hover:border-nila-900 enabled:hover:bg-nila-100", "disabled:cursor-not-allowed disabled:border-line disabled:bg-white disabled:text-mist disabled:line-through"]}
    onclick={() => pick(kind, value)}
  >
    {text}{#if off}<span class="sr-only">, habis</span>{/if}
  </button>
{/snippet}

<div class="space-y-5">
  <p class="price text-3xl text-nila-900 md:text-4xl">{priceLabel(product.variants, selected)}</p>

  <fieldset>
    <legend class="mb-2.5 font-semibold text-nila-900">Warna</legend>
    <div class="flex flex-wrap gap-2">
      {#each colors as c (c)}{@render option("color", c, colorLabel(c), color === c, colorDisabled(c))}{/each}
    </div>
  </fieldset>

  <fieldset>
    <legend class="mb-2.5 font-semibold text-nila-900">Ukuran</legend>
    <div class="flex flex-wrap gap-2">
      {#each sizes as s (s)}{@render option("size", s, s.toUpperCase(), size === s, sizeDisabled(s))}{/each}
    </div>
  </fieldset>

  <p class="min-h-6 font-semibold" aria-live="polite">
    {#if selected}
      {#if isSoldOut(selected)}
        <span class="text-bad">Habis</span>
      {:else if selected.stock <= 5}
        <span class="badge badge-warn">Tinggal {selected.stock}</span>
      {:else}
        <span class="text-ok">Stok {selected.stock}</span>
      {/if}
    {:else if size && color}
      <span class="text-bad">Kombinasi tidak tersedia</span>
    {:else}
      <span class="font-normal text-mist">Pilih warna dan ukuran</span>
    {/if}
  </p>

  <div class="flex flex-wrap items-center gap-3">
    <Stepper value={quantity} max={maxQty} label="jumlah" disabled={!selected || isSoldOut(selected)} onchange={(q) => (quantity = q)} />
    <button type="button" disabled={!selected || isSoldOut(selected)} class="btn-accent flex-1 whitespace-nowrap sm:flex-none" onclick={add}>Tambah ke keranjang</button>
  </div>
  <p class="min-h-6" role="status">{#if added}<span class="font-semibold text-ok">Ditambahkan ke keranjang.</span> <a href="/cart" class="link">Lihat keranjang</a>{/if}</p>
</div>
