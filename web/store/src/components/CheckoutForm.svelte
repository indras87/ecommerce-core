<script lang="ts">
  import { onMount } from "svelte";
  import { ApiError, formatRupiah, type CheckoutResponse, type ShippingRate, type VoucherPreview } from "@core/shared";
  import { cart, clearCart, subtotal, type CartLine } from "../stores/cart";
  import { clientApi } from "../lib/api";
  import { validateAddress, type AddressInput } from "../lib/address";

  const fields: { key: keyof AddressInput; label: string; type?: string }[] = [
    { key: "recipientName", label: "Nama penerima" },
    { key: "phone", label: "Telepon (08… atau 62…)", type: "tel" },
    { key: "address", label: "Alamat" },
    { key: "district", label: "Kecamatan" },
    { key: "city", label: "Kota" },
    { key: "province", label: "Provinsi" },
    { key: "postalCode", label: "Kode pos" },
  ];

  let ready = $state(false);
  let lines = $state<CartLine[]>([]);
  let address = $state<AddressInput>({ recipientName: "", phone: "", address: "", district: "", city: "", province: "", postalCode: "" });
  let errors = $state<Record<string, string>>({});
  let rates = $state<ShippingRate[]>([]);
  let rateKey = $state("");
  let voucherInput = $state("");
  let preview = $state<VoucherPreview | null>(null);
  let voucherError = $state("");
  let loading = $state(false);
  let message = $state("");
  let shortages = $state<string[]>([]);

  onMount(() =>
    cart.subscribe((v) => {
      lines = v;
      ready = true;
    }),
  );

  const items = $derived(lines.map((l) => ({ variantId: l.variantId, quantity: l.quantity })));
  const rate = $derived(rates.find((r) => `${r.courier}|${r.service}` === rateKey));
  // Ubah alamat atau isi keranjang: tarif dan voucher lama tidak berlaku lagi.
  $effect(() => {
    JSON.stringify(address);
    JSON.stringify(items);
    rates = [];
    rateKey = "";
    preview = null;
  });

  const itemDiscount = $derived(preview?.itemDiscount ?? 0);
  const shippingDiscount = $derived(preview?.shippingDiscount ?? 0);
  // Hanya untuk tampilan; angka final dihitung server.
  const total = $derived(subtotal(lines) - itemDiscount + (rate?.price ?? 0) - shippingDiscount);

  const errText = (e: unknown, fallback: string) => (e instanceof ApiError ? e.message : fallback);

  async function loadRates() {
    errors = validateAddress(address);
    message = "";
    if (Object.keys(errors).length) return;
    loading = true;
    try {
      const res = await clientApi<{ rates: ShippingRate[] }>("/api/shipping/rates", { body: { address: { ...address, areaId: "" }, items } });
      rates = res.rates;
      if (rates.length === 0) message = "Tidak ada layanan pengiriman untuk alamat ini.";
    } catch (e) {
      message = errText(e, "Gagal mengambil ongkir. Coba lagi nanti.");
    }
    loading = false;
  }

  async function applyVoucher() {
    voucherError = "";
    if (!rate || !voucherInput.trim()) return;
    try {
      preview = await clientApi<VoucherPreview>("/api/vouchers/check", { body: { code: voucherInput.trim(), items, shippingCost: rate.price } });
    } catch (e) {
      preview = null;
      voucherError = errText(e, "Gagal memeriksa voucher.");
    }
  }

  // Ganti tarif: potongan ongkir voucher bergantung pada ongkir, jadi hitung ulang.
  const pickRate = (key: string) => {
    rateKey = key;
    if (preview) {
      voucherInput = preview.code;
      applyVoucher();
    }
  };

  async function pay() {
    if (!rate || loading) return;
    loading = true;
    message = "";
    shortages = [];
    try {
      const res = await clientApi<CheckoutResponse>("/api/checkout", {
        body: {
          items,
          address: { ...address, areaId: "" },
          shipping: { courier: rate.courier, service: rate.service },
          ...(preview ? { voucherCode: preview.code } : {}),
        },
      });
      clearCart();
      window.location.href = res.payment.redirectUrl;
      return;
    } catch (e) {
      if (e instanceof ApiError && e.status === 409 && e.code === "out_of_stock") {
        const list = (e.details as { items?: { variantId: number; available: number }[] } | undefined)?.items ?? [];
        shortages = list.map((s) => {
          const l = lines.find((x) => x.variantId === s.variantId);
          return `${l ? `${l.name} (${l.size.toUpperCase()}, ${l.color})` : `Varian ${s.variantId}`}: tersedia ${s.available}`;
        });
        message = "Stok tidak mencukupi.";
      } else {
        message = errText(e, "Checkout gagal. Coba lagi nanti.");
      }
    }
    loading = false;
  }
</script>

{#if !ready}
  <p class="text-mist">Memuat…</p>
{:else if lines.length === 0}
  <div class="panel mx-auto max-w-md px-6 py-14 text-center">
    <p class="font-display text-xl font-bold">Keranjang masih kosong</p>
    <p class="mt-2 text-sm text-mist">Tambahkan produk dulu sebelum checkout.</p>
    <a href="/cart" class="btn-primary mt-6">Ke keranjang</a>
  </div>
{:else}
  <div class="grid items-start gap-8 lg:grid-cols-[1fr_21rem]">
    <div class="space-y-6">
      <form
        class="panel grid gap-4 p-5 sm:grid-cols-2"
        onsubmit={(e) => {
          e.preventDefault();
          loadRates();
        }}
      >
        <h2 class="text-lg font-bold sm:col-span-2">Alamat pengiriman</h2>
        {#each fields as f (f.key)}
          <label class={["field-label", f.key === "address" ? "sm:col-span-2" : ""]}>
            {f.label}
            <input
              type={f.type ?? "text"}
              bind:value={address[f.key]}
              aria-invalid={!!errors[f.key]}
              class="field mt-1 w-full font-normal"
            />
            {#if errors[f.key]}<span class="field-error block">{errors[f.key]}</span>{/if}
          </label>
        {/each}
        <div class="sm:col-span-2">
          <button type="submit" disabled={loading} class="btn-ghost">Cek ongkir</button>
        </div>
      </form>

      {#if rates.length}
        <fieldset class="panel space-y-2 p-5">
          <legend class="float-left mb-3 w-full text-lg font-bold">Pengiriman</legend>
          {#each rates as r (r.courier + r.service)}
            <label class={["flex cursor-pointer items-center gap-3 rounded-md border p-3 text-sm transition-colors", rateKey === `${r.courier}|${r.service}` ? "border-nila-900 bg-nila-50" : "border-line hover:border-nila-600"]}>
              <input type="radio" name="rate" class="accent-nila-900" checked={rateKey === `${r.courier}|${r.service}`} onchange={() => pickRate(`${r.courier}|${r.service}`)} />
              <span>{r.courier} {r.service} · {r.estimatedDays} hari</span>
              <span class="price ml-auto">{formatRupiah(r.price)}</span>
            </label>
          {/each}
        </fieldset>

        <div class="panel p-5">
          <label class="text-lg font-bold" for="voucher">Voucher</label>
          <div class="mt-3 flex gap-2">
            <input id="voucher" bind:value={voucherInput} disabled={!rate} placeholder={rate ? "Kode voucher" : "Pilih pengiriman dulu"} class="field w-48 uppercase" />
            <button type="button" disabled={!rate || !voucherInput.trim()} onclick={applyVoucher} class="btn-ghost">Pakai</button>
          </div>
          {#if voucherError}<p class="mt-1 text-sm text-bad">{voucherError}</p>{/if}
          {#if preview}<p class="mt-1 text-sm text-ok">Voucher {preview.code} dipakai.</p>{/if}
        </div>
      {/if}
    </div>

    <aside class="panel space-y-2.5 p-5 text-sm lg:sticky lg:top-24">
      <h2 class="mb-1 text-lg font-bold">Ringkasan</h2>
      <div class="flex justify-between"><span class="text-mist">Subtotal</span><span class="tabular-nums">{formatRupiah(subtotal(lines))}</span></div>
      {#if itemDiscount}<div class="flex justify-between text-ok"><span>Diskon barang</span><span>-{formatRupiah(itemDiscount)}</span></div>{/if}
      <div class="flex justify-between"><span class="text-mist">Ongkir</span><span class="tabular-nums">{rate ? formatRupiah(rate.price) : "-"}</span></div>
      {#if shippingDiscount}<div class="flex justify-between text-ok"><span>Diskon ongkir</span><span>-{formatRupiah(shippingDiscount)}</span></div>{/if}
      <div class="flex items-baseline justify-between border-t border-line pt-3"><span class="font-semibold">Total</span><span class="price text-xl">{formatRupiah(total)}</span></div>
      <button type="button" disabled={!rate || loading} onclick={pay} class="btn-accent mt-2 w-full py-3 text-base">
        {loading ? "Memproses…" : "Bayar"}
      </button>
      {#if message}<p class="text-bad" role="alert">{message}</p>{/if}
      {#if shortages.length}
        <ul class="list-disc pl-5 text-bad">{#each shortages as s (s)}<li>{s}</li>{/each}</ul>
        <a href="/cart" class="underline">Kembali ke keranjang</a>
      {/if}
    </aside>
  </div>
{/if}
