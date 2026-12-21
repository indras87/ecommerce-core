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
  <p class="text-slate-500">Memuat…</p>
{:else if lines.length === 0}
  <div class="py-12 text-center">
    <p class="text-slate-500">Keranjang Anda kosong.</p>
    <a href="/cart" class="mt-4 inline-block rounded bg-slate-900 px-4 py-2 text-sm text-white">Ke keranjang</a>
  </div>
{:else}
  <div class="grid gap-8 md:grid-cols-[1fr_20rem]">
    <div class="space-y-6">
      <form
        class="grid gap-3 sm:grid-cols-2"
        onsubmit={(e) => {
          e.preventDefault();
          loadRates();
        }}
      >
        {#each fields as f (f.key)}
          <label class={["text-sm", f.key === "address" ? "sm:col-span-2" : ""]}>
            {f.label}
            <input
              type={f.type ?? "text"}
              bind:value={address[f.key]}
              aria-invalid={!!errors[f.key]}
              class="mt-1 w-full rounded border border-slate-300 px-2 py-2"
            />
            {#if errors[f.key]}<span class="text-xs text-red-600">{errors[f.key]}</span>{/if}
          </label>
        {/each}
        <div class="sm:col-span-2">
          <button type="submit" disabled={loading} class="rounded border border-slate-900 px-4 py-2 text-sm disabled:opacity-50">Cek ongkir</button>
        </div>
      </form>

      {#if rates.length}
        <fieldset class="space-y-2">
          <legend class="mb-1 text-sm font-medium">Pengiriman</legend>
          {#each rates as r (r.courier + r.service)}
            <label class="flex items-center gap-2 rounded border border-slate-200 p-2 text-sm">
              <input type="radio" name="rate" checked={rateKey === `${r.courier}|${r.service}`} onchange={() => pickRate(`${r.courier}|${r.service}`)} />
              <span>{r.courier} {r.service} · {r.estimatedDays} hari</span>
              <span class="ml-auto">{formatRupiah(r.price)}</span>
            </label>
          {/each}
        </fieldset>

        <div>
          <label class="text-sm font-medium" for="voucher">Voucher</label>
          <div class="mt-1 flex gap-2">
            <input id="voucher" bind:value={voucherInput} disabled={!rate} placeholder={rate ? "Kode voucher" : "Pilih pengiriman dulu"} class="w-48 rounded border border-slate-300 px-2 py-2 text-sm uppercase" />
            <button type="button" disabled={!rate || !voucherInput.trim()} onclick={applyVoucher} class="rounded border border-slate-900 px-4 py-2 text-sm disabled:opacity-50">Pakai</button>
          </div>
          {#if voucherError}<p class="mt-1 text-sm text-red-600">{voucherError}</p>{/if}
          {#if preview}<p class="mt-1 text-sm text-green-700">Voucher {preview.code} dipakai.</p>{/if}
        </div>
      {/if}
    </div>

    <aside class="h-fit space-y-2 rounded border border-slate-200 p-4 text-sm">
      <h2 class="font-medium">Ringkasan</h2>
      <div class="flex justify-between"><span>Subtotal</span><span>{formatRupiah(subtotal(lines))}</span></div>
      {#if itemDiscount}<div class="flex justify-between text-green-700"><span>Diskon barang</span><span>-{formatRupiah(itemDiscount)}</span></div>{/if}
      <div class="flex justify-between"><span>Ongkir</span><span>{rate ? formatRupiah(rate.price) : "-"}</span></div>
      {#if shippingDiscount}<div class="flex justify-between text-green-700"><span>Diskon ongkir</span><span>-{formatRupiah(shippingDiscount)}</span></div>{/if}
      <div class="flex justify-between border-t pt-2 font-semibold"><span>Total</span><span>{formatRupiah(total)}</span></div>
      <button type="button" disabled={!rate || loading} onclick={pay} class="mt-2 w-full rounded bg-slate-900 px-4 py-2 text-white disabled:cursor-not-allowed disabled:bg-slate-300">
        {loading ? "Memproses…" : "Bayar"}
      </button>
      {#if message}<p class="text-red-600" role="alert">{message}</p>{/if}
      {#if shortages.length}
        <ul class="list-disc pl-5 text-red-600">{#each shortages as s (s)}<li>{s}</li>{/each}</ul>
        <a href="/cart" class="underline">Kembali ke keranjang</a>
      {/if}
    </aside>
  </div>
{/if}
