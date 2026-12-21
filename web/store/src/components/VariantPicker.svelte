<script lang="ts">
  import { formatRupiah, type ProductDetail } from "@core/shared";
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
  <p class="text-2xl font-semibold">{priceLabel(product.variants, selected)}</p>

  <div>
    <p class="mb-2 text-sm font-medium">Ukuran</p>
    <div class="flex flex-wrap gap-2">
      {#each sizes as s (s)}
        <button
          type="button"
          disabled={sizeDisabled(s)}
          aria-pressed={size === s}
          class={["rounded border px-3 py-1 text-sm", size === s ? "border-slate-900 bg-slate-900 text-white" : "border-slate-300", "disabled:cursor-not-allowed disabled:text-slate-400 disabled:line-through"]}
          onclick={() => pick("size", s)}
        >
          {s.toUpperCase()}{sizeDisabled(s) ? " · Habis" : ""}
        </button>
      {/each}
    </div>
  </div>

  <div>
    <p class="mb-2 text-sm font-medium">Warna</p>
    <div class="flex flex-wrap gap-2">
      {#each colors as c (c)}
        <button
          type="button"
          disabled={colorDisabled(c)}
          aria-pressed={color === c}
          class={["rounded border px-3 py-1 text-sm capitalize", color === c ? "border-slate-900 bg-slate-900 text-white" : "border-slate-300", "disabled:cursor-not-allowed disabled:text-slate-400 disabled:line-through"]}
          onclick={() => pick("color", c)}
        >
          {c}{colorDisabled(c) ? " · Habis" : ""}
        </button>
      {/each}
    </div>
  </div>

  <div class="min-h-6 text-sm">
    {#if selected}
      {#if isSoldOut(selected)}
        <span class="text-red-600">Habis</span>
      {:else}
        <span>Harga {formatRupiah(selected.price)} · Stok: {selected.stock}</span>
        {#if selected.stock <= 5}<span class="ml-2 text-amber-600">Tinggal {selected.stock}</span>{/if}
      {/if}
    {:else if size && color}
      <span class="text-red-600">Kombinasi tidak tersedia</span>
    {:else}
      <span class="text-slate-500">Pilih ukuran dan warna</span>
    {/if}
  </div>

  <div class="flex items-center gap-3">
    <input
      type="number"
      min="1"
      max={maxQty}
      bind:value={quantity}
      disabled={!selected || isSoldOut(selected)}
      aria-label="Jumlah"
      class="w-20 rounded border border-slate-300 px-2 py-2 text-sm"
    />
    <button
      type="button"
      disabled={!selected || isSoldOut(selected)}
      class="rounded bg-slate-900 px-5 py-2 text-sm text-white disabled:cursor-not-allowed disabled:bg-slate-300"
      onclick={add}
    >
      Tambah ke keranjang
    </button>
    {#if added}<span class="text-sm text-green-700" role="status">Ditambahkan ke keranjang. <a href="/cart" class="underline">Lihat keranjang</a></span>{/if}
  </div>
</div>
