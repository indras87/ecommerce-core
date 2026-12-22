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
  <div class="panel mx-auto max-w-md px-6 py-14 text-center">
    <p class="font-display text-xl font-bold">Keranjang masih kosong</p>
    <p class="mt-2 text-sm text-mist">Pilih produk dulu, lalu kembali ke sini untuk checkout.</p>
    <a href="/products" class="btn-primary mt-6">Lihat produk</a>
  </div>
{:else}
  {#if error}
    <p class="mb-4 alert-error">{error}</p>
  {/if}
  <div class="grid items-start gap-8 lg:grid-cols-[1fr_20rem]">
    <ul class="panel divide-y divide-line">
      {#each lines as l (l.variantId)}
        <li class="flex items-start gap-4 p-4 md:gap-5 md:p-5">
          <div class="aspect-[4/5] w-20 shrink-0 overflow-hidden rounded-sm bg-nila-50 md:w-24">
            {#if l.image}<img src={l.image} alt={l.name} width="96" height="120" class="h-full w-full object-cover" />{/if}
          </div>
          <div class="min-w-0 flex-1">
            <p class="font-semibold">{l.name}</p>
            <p class="text-sm capitalize text-mist">{l.size.toUpperCase()} · {l.color}</p>
            <p class="price mt-2">{formatRupiah(l.price)}</p>
            <p class="mt-1 min-h-5 text-sm text-bad" role="alert">{warning(l)}</p>
          </div>
          <div class="flex flex-col items-end gap-3">
            <label class="text-xs text-mist">
              Jumlah
              <input
                type="number"
                min="1"
                max="20"
                value={l.quantity}
                aria-label={`Jumlah ${l.name}`}
                class="field mt-0.5 block w-20 text-ink"
                onchange={(e) => change(l, Number(e.currentTarget.value))}
              />
            </label>
            <button class="text-sm font-medium text-bad hover:underline" onclick={() => remove(l)}>Hapus</button>
          </div>
        </li>
      {/each}
    </ul>
    <aside class="panel p-5 lg:sticky lg:top-24">
      <h2 class="text-lg font-bold">Ringkasan</h2>
      <div class="mt-4 flex justify-between text-sm">
        <span class="text-mist">Subtotal</span>
        <span class="price">{formatRupiah(subtotal(lines))}</span>
      </div>
      <p class="mt-2 text-xs text-mist">Ongkir dan voucher dihitung saat checkout.</p>
      {#if blocked}
        <button disabled class="btn-primary mt-5 w-full">Checkout</button>
      {:else}
        <a href="/checkout" class="btn-primary mt-5 w-full">Checkout</a>
      {/if}
    </aside>
  </div>
{/if}
