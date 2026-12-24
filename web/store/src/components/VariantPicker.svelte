<script lang="ts">
  import { ApiError, formatPriceRange, type ProductDetail } from "@core/shared";
  import { formatDateTime } from "../lib/labels";
  import { clientApi, clientToken } from "../lib/api";
  import { onMount } from "svelte";
  import { addToCart, cart, count, inFlight } from "../stores/cart";
  import { sizedImage } from "@core/shared";
  import { colorLabel } from "../lib/labels";
  import Stepper from "./Stepper.svelte";
  import SizeGuide from "./SizeGuide.svelte";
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

  // Yang tidak pernah dijual dimatikan; yang habis tetap bisa dipilih (dicoret) supaya bisa minta dikabari.
  const sizeOptions = (s: string) => product.variants.filter((v) => v.size === s && (!color || v.color === color));
  const colorOptions = (c: string) => product.variants.filter((v) => v.color === c && (!size || v.size === size));
  const soldOut = (vs: typeof product.variants) => vs.length > 0 && vs.every((v) => v.stock <= 0);

  let alert = $state<{ sent?: string; error?: string; busy?: boolean }>({});

  async function notify() {
    if (!selected || alert.busy) return;
    if (!(await clientToken())) {
      window.location.href = `/sign-in?redirect_url=${encodeURIComponent(`/products/${product.id}`)}`;
      return;
    }
    alert = { busy: true };
    try {
      await clientApi("/api/stock-alerts", { body: { variantId: selected.id } });
      const clerk = (window as unknown as { Clerk?: { user?: { primaryEmailAddress?: { emailAddress: string } } } }).Clerk;
      alert = { sent: clerk?.user?.primaryEmailAddress?.emailAddress ?? "email akun Anda" };
    } catch (e) {
      alert = { error: e instanceof ApiError ? e.message : "Gagal menyimpan. Coba lagi nanti." };
    }
  }

  function pick(kind: "size" | "color", value: string) {
    if (kind === "size") size = value;
    else {
      color = value;
      onColor?.(value);
    }
    quantity = 1;
    added = false;
    alert = {};
  }

  // Dimuat lebih dulu di latar belakang, supaya klik pertama langsung bergerak.
  const loadFlight = () => import("../scripts/flyToCart");
  onMount(() => void loadFlight().catch(() => {}));

  let button: HTMLButtonElement;
  async function add() {
    if (!selected || isSoldOut(selected)) return;
    const q = Math.min(Math.max(1, Math.floor(quantity) || 1), maxQty);
    const image = product.images[selected.color] ?? Object.values(product.images)[0] ?? "";
    const before = count(cart.get());
    inFlight.set(inFlight.get() + 1);
    addToCart(
      {
        variantId: selected.id,
        quantity: q,
        name: product.name,
        sku: selected.sku,
        size: selected.size,
        color: selected.color,
        image,
        price: selected.price,
      },
      selected.stock,
    );
    added = true;
    setTimeout(() => (added = false), 2500);
    const gained = count(cart.get()) - before;
    try {
      if (gained > 0) await (await loadFlight()).flyToCart({ image: sizedImage(image, 480), button, gained });
    } catch {
      // Animasi gagal dimuat: barang sudah masuk, angka diperbarui di bawah.
    } finally {
      inFlight.set(inFlight.get() - 1);
    }
  }
</script>

{#snippet option(kind: "size" | "color", value: string, text: string, on: boolean, off: boolean, out: boolean)}
  <button
    type="button"
    disabled={off}
    aria-pressed={on}
    class={["min-h-12 min-w-14 rounded-md border px-5 font-semibold transition-colors", on ? "border-nila-900 bg-nila-900 text-white" : "border-edge bg-white text-nila-900 enabled:hover:border-nila-900 enabled:hover:bg-nila-100", "disabled:cursor-not-allowed disabled:border-line disabled:bg-white disabled:text-mist disabled:line-through", out && "line-through"]}
    onclick={() => pick(kind, value)}
  >
    {text}{#if off || out}<span class="sr-only">, habis</span>{/if}
  </button>
{/snippet}

<div class="space-y-5">
  <div>
    {#if product.sale && (selected ? selected.compareAtPrice : product.compareAtMin) != null}
      <p class="flex flex-wrap items-center gap-2"><span class="badge badge-bad">-{product.sale.percent}%</span><span class="sr-only">Harga semula</span><s class="text-mist">{selected ? formatPriceRange(selected.compareAtPrice!, selected.compareAtPrice!) : formatPriceRange(product.compareAtMin!, product.compareAtMax!)}</s></p>
    {/if}
    <p class="price text-3xl text-nila-900 md:text-4xl">{priceLabel(product.variants, selected)}</p>
    {#if product.sale}<p class="text-sm font-semibold text-bad">Promo sampai {formatDateTime(product.sale.endsAt)} WIB</p>{/if}
  </div>

  <fieldset>
    <legend class="mb-2.5 font-semibold text-nila-900">Warna</legend>
    <div class="flex flex-wrap gap-2">
      {#each colors as c (c)}{@render option("color", c, colorLabel(c), color === c, colorOptions(c).length === 0, soldOut(colorOptions(c)))}{/each}
    </div>
  </fieldset>

  <fieldset>
    <legend class="mb-2.5 font-semibold text-nila-900">Ukuran</legend>
    <div class="float-right -mt-11"><SizeGuide text={product.sizeGuide ?? ""} /></div>
    <div class="flex flex-wrap gap-2">
      {#each sizes as s (s)}{@render option("size", s, s.toUpperCase(), size === s, sizeOptions(s).length === 0, soldOut(sizeOptions(s)))}{/each}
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
    {#if selected && isSoldOut(selected)}
      <button type="button" disabled={alert.busy || !!alert.sent} class="btn-primary flex-1 whitespace-nowrap sm:flex-none" onclick={notify}>Kabari saya</button>
    {:else}
      <button bind:this={button} type="button" disabled={!selected || isSoldOut(selected)} class="btn-accent flex-1 whitespace-nowrap sm:flex-none" onclick={add}>Tambah ke keranjang</button>
    {/if}
  </div>
  {#if alert.sent}<p class="font-semibold text-ok" role="status">Kami akan mengirim email ke {alert.sent} saat stoknya ada lagi.</p>{/if}
  {#if alert.error}<p class="alert-error" role="alert">{alert.error}</p>{/if}
  <p class="min-h-6" role="status">{#if added}<span class="font-semibold text-ok">Ditambahkan ke keranjang.</span> <a href="/cart" class="link">Lihat keranjang</a>{/if}</p>
</div>
