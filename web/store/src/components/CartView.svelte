<script lang="ts">
  import { onMount } from "svelte";
  import { ApiError, apiFetch, formatRupiah, type CartValidationItem } from "@core/shared";
  import { sizedImage } from "../lib/image";
  import { variantLabel } from "../lib/labels";
  import Stepper from "./Stepper.svelte";
  import { cart, count, removeFromCart, subtotal, updateQuantity, type CartLine } from "../stores/cart";

  let lines = $state<CartLine[]>([]);
  let status = $state<Record<number, CartValidationItem>>({});
  let loaded = $state(false);
  let error = $state("");

  async function validate(current: CartLine[]) {
    if (current.length === 0) {
      status = {};
      loaded = true;
      return;
    }
    try {
      const res = await apiFetch<{ items: CartValidationItem[] }>(import.meta.env.PUBLIC_API_URL, "/api/cart/validate", {
        method: "POST",
        body: { items: current.map((l) => ({ variantId: l.variantId, quantity: l.quantity })) },
      });
      status = Object.fromEntries(res.items.map((i) => [i.variantId, i]));
      error = "";
      // Perbarui harga dan nama dari server; harga di keranjang hanya untuk tampilan.
      const fresh = current.map((l) => {
        const s = status[l.variantId];
        return s?.found && s.price !== undefined ? { ...l, price: s.price, name: s.name ?? l.name } : l;
      });
      if (JSON.stringify(fresh) !== JSON.stringify(current)) cart.set(fresh);
    } catch (e) {
      error = e instanceof ApiError ? e.message : "Gagal memeriksa stok. Coba lagi nanti.";
    }
    loaded = true;
  }

  onMount(() => {
    let first = true;
    return cart.subscribe((v) => {
      lines = v;
      if (first) {
        first = false;
        validate(v);
      }
    });
  });

  const change = (l: CartLine, q: number) => {
    updateQuantity(l.variantId, q);
    validate(cart.get());
  };
  const remove = (l: CartLine) => {
    removeFromCart(l.variantId);
    validate(cart.get());
  };

  const warning = (l: CartLine): string => {
    const s = status[l.variantId];
    if (!s) return "";
    if (!s.found) return "Produk tidak tersedia";
    if (!s.available) return `Stok tinggal ${s.stock ?? 0}`;
    return "";
  };
  const blocked = $derived(lines.length === 0 || !loaded || !!error || lines.some((l) => warning(l) !== ""));
</script>

{#if lines.length === 0}
  <div class="panel-soft flex min-h-75 flex-col items-start justify-center gap-4 md:min-h-90 md:px-14">
    <p class="font-display text-[1.75rem] leading-tight font-extrabold text-nila-900 md:text-[2.5rem]">Keranjang masih kosong</p>
    <p>Tambahkan produk dulu sebelum checkout.</p>
    <a href="/products" class="btn-primary mt-1">Lihat produk</a>
  </div>
{:else}
  {#if error}
    <p class="mb-4 alert-error">{error}</p>
  {/if}
  <div class="grid items-start gap-8 lg:grid-cols-[1fr_27.5rem] lg:gap-15">
    <ul class="divide-y divide-line border-b border-line">
      {#each lines as l (l.variantId)}
        <li class="flex items-start gap-3.5 py-4 md:gap-7 md:py-6 lg:items-center">
          <div class="aspect-[4/5] w-24 shrink-0 bg-nila-50 md:w-33">
            {#if l.image}<img src={sizedImage(l.image, 264)} alt="" width="132" height="165" class="h-full w-full object-cover" />{/if}
          </div>
          <div class="grid min-w-0 flex-1 gap-1.5 lg:grid-cols-[1fr_auto_9.5rem] lg:items-center lg:gap-7">
            <div>
              <p class="font-display text-[1.0625rem] font-bold text-nila-900 md:text-2xl md:font-extrabold">{l.name}</p>
              <p class="text-mist">{variantLabel(l)}</p>
              <p class="hidden lg:block">{formatRupiah(l.price)} per barang</p>
              <p class="font-semibold text-bad" role="alert">{warning(l)}</p>
              <button type="button" class="link hidden min-h-9 lg:inline-block" onclick={() => remove(l)}>Hapus<span class="sr-only"> {l.name}</span></button>
            </div>
            <p class="price text-[1.0625rem] text-nila-900 md:text-2xl lg:order-last lg:text-right">{formatRupiah(l.price * l.quantity)}</p>
            <div class="flex items-center gap-4">
              <Stepper value={l.quantity} label="jumlah {l.name}" onchange={(q) => change(l, q)} />
              <button type="button" class="link min-h-11 lg:hidden" onclick={() => remove(l)}>Hapus<span class="sr-only"> {l.name}</span></button>
            </div>
          </div>
        </li>
      {/each}
    </ul>
    <aside class="on-dark panel-dark flex flex-col gap-5 lg:sticky lg:top-30">
      <h2 class="text-[1.75rem] font-extrabold">Ringkasan</h2>
      <div class="flex justify-between gap-4">
        <span>Subtotal, {count(lines)} barang</span>
        <span class="font-semibold tabular-nums">{formatRupiah(subtotal(lines))}</span>
      </div>
      <p>Ongkir dan voucher dihitung saat checkout.</p>
      {#if blocked}
        <button disabled class="btn-accent w-full">Checkout</button>
      {:else}
        <a href="/checkout" class="btn-accent w-full">Checkout</a>
      {/if}
      <a href="/products" class="link self-start">Lanjut belanja</a>
    </aside>
  </div>
{/if}
