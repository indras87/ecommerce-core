<script lang="ts">
  import { onMount } from "svelte";
  import { ApiError, apiFetch, formatRupiah, type CartValidationItem } from "@core/shared";
  import { cart, removeFromCart, subtotal, updateQuantity, type CartLine } from "../stores/cart";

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
  <div class="py-12 text-center">
    <p class="text-slate-500">Keranjang Anda kosong.</p>
    <a href="/products" class="mt-4 inline-block rounded bg-slate-900 px-4 py-2 text-sm text-white">Lihat produk</a>
  </div>
{:else}
  {#if error}
    <p class="mb-4 rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</p>
  {/if}
  <ul class="divide-y divide-slate-200 rounded border border-slate-200">
    {#each lines as l (l.variantId)}
      <li class="flex items-start gap-4 p-4">
        <div class="h-20 w-20 shrink-0 bg-slate-100">
          {#if l.image}<img src={l.image} alt={l.name} class="h-full w-full object-cover" />{/if}
        </div>
        <div class="min-w-0 flex-1">
          <p class="font-medium">{l.name}</p>
          <p class="text-sm text-slate-500">{l.size.toUpperCase()} · {l.color} · {l.sku}</p>
          <p class="mt-1 text-sm">{formatRupiah(l.price)}</p>
          <p class="min-h-5 text-sm text-red-600">{warning(l)}</p>
        </div>
        <div class="flex flex-col items-end gap-2">
          <input
            type="number"
            min="1"
            max="20"
            value={l.quantity}
            aria-label={`Jumlah ${l.name}`}
            class="w-20 rounded border border-slate-300 px-2 py-1 text-sm"
            onchange={(e) => change(l, Number(e.currentTarget.value))}
          />
          <button class="text-sm text-red-600 hover:underline" onclick={() => remove(l)}>Hapus</button>
        </div>
      </li>
    {/each}
  </ul>
  <div class="mt-6 flex items-center justify-between">
    <p class="text-lg font-semibold">Subtotal: {formatRupiah(subtotal(lines))}</p>
    {#if blocked}
      <button disabled class="cursor-not-allowed rounded bg-slate-300 px-5 py-2 text-sm text-white">Checkout</button>
    {:else}
      <a href="/checkout" class="rounded bg-slate-900 px-5 py-2 text-sm text-white">Checkout</a>
    {/if}
  </div>
{/if}
