<script lang="ts">
  import type { ProductDetail } from "@core/shared";
  import { addToCart } from "../stores/cart";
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

<div class="space-y-5">
  <p class="price text-2xl">{priceLabel(product.variants, selected)}</p>

  <div>
    <p class="field-label">Ukuran</p>
    <div class="flex flex-wrap gap-2">
      {#each sizes as s (s)}
        <button
          type="button"
          disabled={sizeDisabled(s)}
          aria-pressed={size === s}
          class={["min-w-12 rounded-md border px-3.5 py-2 text-sm font-medium transition-colors", size === s ? "border-nila-900 bg-nila-900 text-white" : "border-line bg-white hover:border-nila-600", "disabled:cursor-not-allowed disabled:text-mist/60 disabled:line-through"]}
          onclick={() => pick("size", s)}
        >
          {s.toUpperCase()}{sizeDisabled(s) ? " · Habis" : ""}
        </button>
      {/each}
    </div>
  </div>

  <div>
    <p class="field-label">Warna</p>
    <div class="flex flex-wrap gap-2">
      {#each colors as c (c)}
        <button
          type="button"
          disabled={colorDisabled(c)}
          aria-pressed={color === c}
          class={["inline-flex items-center gap-2 rounded-md border px-3.5 py-2 text-sm font-medium capitalize transition-colors", color === c ? "border-nila-900 bg-nila-900 text-white" : "border-line bg-white hover:border-nila-600", "disabled:cursor-not-allowed disabled:text-mist/60 disabled:line-through"]}
          onclick={() => pick("color", c)}
        >
          <span class="h-3 w-3 rounded-full border border-white/60 ring-1 ring-line" style="background:{c}"></span>{c}{colorDisabled(c) ? " · Habis" : ""}
        </button>
      {/each}
    </div>
  </div>

  <div class="min-h-6 text-sm">
    {#if selected}
      {#if isSoldOut(selected)}
        <span class="text-bad">Habis</span>
      {:else}
        <span class="text-mist">Stok {selected.stock}</span>
        {#if selected.stock <= 5}<span class="badge badge-warn ml-2">Tinggal {selected.stock}</span>{/if}
      {/if}
    {:else if size && color}
      <span class="text-bad">Kombinasi tidak tersedia</span>
    {:else}
      <span class="text-mist">Pilih ukuran dan warna</span>
    {/if}
  </div>

  <div class="flex items-end gap-3">
    <label class="field-label mb-0">
      Jumlah
      <input
        type="number"
        min="1"
        max={maxQty}
        bind:value={quantity}
        disabled={!selected || isSoldOut(selected)}
        class="field mt-1 block w-20"
      />
    </label>
    <button
      type="button"
      disabled={!selected || isSoldOut(selected)}
      class="btn-primary"
      onclick={add}
    >
      Tambah ke keranjang
    </button>
    {#if added}<span class="text-sm text-ok" role="status">Ditambahkan ke keranjang. <a href="/cart" class="link">Lihat keranjang</a></span>{/if}
  </div>
</div>
