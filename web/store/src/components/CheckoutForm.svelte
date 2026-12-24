<script lang="ts">
  import { onMount } from "svelte";
  import { ApiError, formatRupiah, sizedImage, type Address, type CheckoutResponse, type ShippingRate, type VoucherPreview } from "@core/shared";
  import { cart, clearCart, subtotal, type CartLine } from "../stores/cart";
  import { clientApi } from "../lib/api";
  import { colorLabel, variantLabel } from "../lib/labels";
  import { validateAddress, type AddressInput } from "../lib/address";

  const fields: { key: keyof AddressInput; label: string; type?: string; hint?: string }[] = [
    { key: "recipientName", label: "Nama penerima" },
    { key: "phone", label: "Telepon", type: "tel", hint: "08… atau 62…" },
    { key: "address", label: "Alamat" },
    { key: "district", label: "Kecamatan" },
    { key: "city", label: "Kota" },
    { key: "province", label: "Provinsi" },
    { key: "postalCode", label: "Kode pos" },
  ];

  let { addresses = [] }: { addresses?: Address[] } = $props();
  const toInput = ({ areaId: _, ...a }: Address): AddressInput => a;

  let ready = $state(false);
  let lines = $state<CartLine[]>([]);
  let address = $state<AddressInput>(addresses[0] ? toInput(addresses[0]) : { recipientName: "", phone: "", address: "", district: "", city: "", province: "", postalCode: "" });
  let errors = $state<Record<string, string>>({});
  let rates = $state<ShippingRate[]>([]);
  let rateKey = $state("");
  let voucherInput = $state("");
  let preview = $state<VoucherPreview | null>(null);
  let voucherError = $state("");
  let loading = $state(false);
  // Total dari server setelah harga berubah; dipakai sampai isian berubah.
  let newTotal = $state<number | null>(null);
  let message = $state("");
  let shortages = $state<string[]>([]);

  onMount(() =>
    cart.subscribe((v) => {
      lines = v;
      ready = true;
    }),
  );

  const items = $derived(lines.map((l) => ({ variantId: l.variantId, quantity: l.quantity })));
  // Primitif: perubahan harga saja tidak boleh membuang tarif dan voucher.
  const itemsKey = $derived(JSON.stringify(items));
  const rate = $derived(rates.find((r) => `${r.courier}|${r.service}` === rateKey));
  // Naik setiap kali alamat atau keranjang berubah dan setiap permintaan baru; jawaban server untuk nomor lama diabaikan.
  let request = 0;

  // Ubah alamat atau isi keranjang: tarif dan voucher lama tidak berlaku lagi.
  $effect(() => {
    JSON.stringify(address);
    itemsKey;
    newTotal = null;
    rates = [];
    rateKey = "";
    preview = null;
    request++;
  });

  const itemDiscount = $derived(preview?.itemDiscount ?? 0);
  const shippingDiscount = $derived(preview?.shippingDiscount ?? 0);
  // Hanya untuk tampilan; angka final dihitung server.
  const total = $derived(newTotal ?? subtotal(lines) - itemDiscount + (rate?.price ?? 0) - shippingDiscount);

  const errText = (e: unknown, fallback: string) => (e instanceof ApiError ? e.message : fallback);

  async function loadRates() {
    errors = validateAddress(address);
    message = "";
    if (Object.keys(errors).length) return;
    loading = true;
    const mine = ++request;
    try {
      const res = await clientApi<{ rates: ShippingRate[] }>("/api/shipping/rates", { body: { address: { ...address, areaId: "" }, items } });
      if (mine === request) rates = res.rates;
      if (mine !== request) message = "Alamat atau keranjang berubah. Cek ongkir lagi.";
      else if (rates.length === 0) message = "Tidak ada layanan pengiriman untuk alamat ini.";
    } catch (e) {
      message = errText(e, "Gagal mengambil ongkir. Coba lagi nanti.");
    }
    loading = false;
  }

  async function applyVoucher() {
    voucherError = "";
    newTotal = null;
    if (!rate || !voucherInput.trim()) return;
    const mine = ++request;
    const shippingCost = rate.price;
    try {
      const res = await clientApi<VoucherPreview>("/api/vouchers/check", { body: { code: voucherInput.trim(), items, shippingCost } });
      if (mine !== request) return;
      if (rate?.price !== shippingCost) return applyVoucher(); // kurir diganti selagi menunggu
      preview = res;
    } catch (e) {
      if (mine !== request) return;
      preview = null;
      voucherError = errText(e, "Gagal memeriksa voucher.");
    }
  }

  // Ganti tarif: potongan ongkir voucher bergantung pada ongkir, jadi hitung ulang.
  const pickRate = (key: string) => {
    newTotal = null;
    rateKey = key;
    if (preview) {
      voucherInput = preview.code;
      applyVoucher();
    }
  };

  // Harga di keranjang hanya untuk tampilan; gagal memperbarui tidak menghalangi pembayaran.
  async function refreshPrices() {
    try {
      const res = await clientApi<{ items: { variantId: number; price?: number }[] }>("/api/cart/validate", { body: { items } });
      const price = new Map(res.items.map((i) => [i.variantId, i.price]));
      cart.set(lines.map((l) => ({ ...l, price: price.get(l.variantId) ?? l.price })));
    } catch {
      /* total dari server sudah ditampilkan */
    }
  }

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
          expectedTotal: total,
        },
      });
      clearCart();
      window.location.href = res.payment.redirectUrl;
      return;
    } catch (e) {
      if (e instanceof ApiError && e.code === "price_changed") {
        newTotal = (e.details as { total: number }).total;
        message = `Harga berubah. Total baru ${formatRupiah(newTotal)}. Tekan Bayar lagi bila setuju.`;
        await refreshPrices();
      } else if (e instanceof ApiError && e.status === 409 && e.code === "out_of_stock") {
        const list = (e.details as { items?: { variantId: number; available: number }[] } | undefined)?.items ?? [];
        shortages = list.map((s) => {
          const l = lines.find((x) => x.variantId === s.variantId);
          return `${l ? `${l.name} (${l.size.toUpperCase()}, ${colorLabel(l.color)})` : `Varian ${s.variantId}`}: tersedia ${s.available}`;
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
  <div class="panel-soft flex min-h-75 flex-col items-start justify-center gap-4 md:min-h-90 md:px-14">
    <p class="font-display text-[1.75rem] leading-tight font-extrabold text-nila-900 md:text-[2.5rem]">Keranjang masih kosong</p>
    <p>Tambahkan produk dulu sebelum checkout.</p>
    <a href="/products" class="btn-primary mt-1">Lihat produk</a>
  </div>
{:else}
  <div class="grid items-start gap-8 lg:grid-cols-[1fr_27.5rem] lg:gap-15">
    <div class="space-y-12 md:space-y-16">
      <form
        class="grid gap-4 sm:grid-cols-2 sm:gap-5"
        novalidate
        onsubmit={(e) => {
          e.preventDefault();
          loadRates();
        }}
      >
        <h2 class="text-[1.625rem] font-extrabold sm:col-span-2 md:text-3xl">Alamat pengiriman</h2>
        {#if addresses.length}
          <label class="field-label sm:col-span-2">Pakai alamat sebelumnya
            <select class="field mt-1 w-full" onchange={(e) => { const a = addresses[Number(e.currentTarget.value)]; if (a) { address = toInput(a); errors = {}; } }}>
              {#each addresses as a, i (i)}<option value={i}>{a.recipientName}, {a.address}, {a.city}</option>{/each}
            </select>
          </label>
        {/if}
        {#each fields as f (f.key)}
          <div class={f.key === "address" ? "sm:col-span-2" : ""}>
            <label for={f.key} class="field-label">{f.label}</label>
            <input
              id={f.key}
              type={f.type ?? "text"}
              placeholder={f.hint}
              bind:value={address[f.key]}
              aria-invalid={!!errors[f.key]}
              aria-describedby={errors[f.key] ? `${f.key}-error` : undefined}
              class="field w-full"
            />
            {#if errors[f.key]}<p id="{f.key}-error" class="field-error">{errors[f.key]}</p>{/if}
          </div>
        {/each}
        <div class="sm:col-span-2">
          <button type="submit" disabled={loading} class="btn-ghost">Cek ongkir</button>
        </div>
      </form>

      {#if rates.length}
        <fieldset class="space-y-2.5">
          <legend class="float-left mb-4 w-full font-display text-[1.625rem] font-extrabold tracking-[-0.02em] text-nila-900 md:text-3xl">Pengiriman</legend>
          {#each rates as r (r.courier + r.service)}
            <label class={["flex min-h-15 cursor-pointer items-center gap-3.5 rounded-md border px-5 py-3 font-semibold text-nila-900 transition-colors", rateKey === `${r.courier}|${r.service}` ? "border-nila-900 bg-nila-50 outline outline-nila-900" : "border-edge hover:border-nila-900"]}>
              <input type="radio" name="rate" class="h-5 w-5 shrink-0 accent-nila-900" checked={rateKey === `${r.courier}|${r.service}`} onchange={() => pickRate(`${r.courier}|${r.service}`)} />
              <span>{r.courier} {r.service}, {r.estimatedDays} hari</span>
              <span class="ml-auto font-bold tabular-nums">{formatRupiah(r.price)}</span>
            </label>
          {/each}
        </fieldset>

        <div>
          <h2 class="mb-4 text-[1.625rem] font-extrabold md:text-3xl">Voucher</h2>
          <label class="field-label" for="voucher">Kode voucher</label>
          <div class="flex gap-3">
            <input id="voucher" bind:value={voucherInput} disabled={!rate} aria-invalid={!!voucherError} placeholder={rate ? "" : "Pilih pengiriman dulu"} class="field min-w-0 flex-1 uppercase placeholder:normal-case disabled:bg-nila-50 sm:max-w-80" />
            <button type="button" disabled={!rate || !voucherInput.trim()} onclick={applyVoucher} class="btn-ghost">Pakai</button>
          </div>
          <div class="mt-2 font-semibold" role="status">
            {#if voucherError}<p class="text-bad">{voucherError}</p>{/if}
            {#if preview}<p class="text-ok">Voucher {preview.code} dipakai.</p>{/if}
          </div>
        </div>
      {/if}
    </div>

    <aside class="on-dark panel-dark space-y-4 lg:sticky lg:top-30">
      <h2 class="text-[1.75rem] font-extrabold">Ringkasan</h2>
      <ul class="space-y-4">
        {#each lines as l (l.variantId)}
          <li class="flex items-center gap-3.5">
            <div class="h-17.5 w-14 shrink-0 bg-nila-600">{#if l.image}<img src={sizedImage(l.image, 112)} alt="" width="56" height="70" class="h-full w-full object-cover" />{/if}</div>
            <div class="min-w-0 flex-1">
              <p class="font-semibold">{l.name}</p>
              <p class="text-sm">{variantLabel(l)}, {l.quantity} barang</p>
            </div>
            <span class="font-semibold tabular-nums">{formatRupiah(l.price * l.quantity)}</span>
          </li>
        {/each}
      </ul>
      <dl class="space-y-3 border-t border-nila-600 pt-4 tabular-nums">
        <div class="flex justify-between"><dt>Subtotal</dt><dd class="font-semibold">{formatRupiah(subtotal(lines))}</dd></div>
        {#if itemDiscount}<div class="flex justify-between"><dt>Diskon barang</dt><dd class="font-semibold">-{formatRupiah(itemDiscount)}</dd></div>{/if}
        <div class="flex justify-between"><dt>Ongkir</dt><dd class="font-semibold">{rate ? formatRupiah(rate.price) : "-"}</dd></div>
        {#if shippingDiscount}<div class="flex justify-between"><dt>Diskon ongkir</dt><dd class="font-semibold">-{formatRupiah(shippingDiscount)}</dd></div>{/if}
        <div class="flex items-baseline justify-between border-t border-nila-600 pt-4"><dt class="text-lg font-semibold">Total</dt><dd class="price text-3xl">{formatRupiah(total)}</dd></div>
      </dl>
      <button type="button" disabled={!rate || loading} onclick={pay} class="btn-accent w-full">
        {loading ? "Memproses…" : "Bayar"}
      </button>
      <p class="text-sm">{rate ? "Anda akan diarahkan ke halaman pembayaran." : "Isi alamat dan pilih pengiriman untuk membayar."}</p>
      <p class="text-sm">Dengan membayar, Anda menyetujui <a href="/syarat" class="link underline">syarat</a> dan <a href="/kebijakan-privasi" class="link underline">kebijakan privasi</a> kami.</p>
      {#if message}
        <div class="alert-error" role="alert">
          <p class="font-semibold">{message}</p>
          {#if shortages.length}
            <ul class="mt-1 list-disc pl-5">{#each shortages as s (s)}<li>{s}</li>{/each}</ul>
            <a href="/cart" class="mt-2 inline-block font-semibold underline underline-offset-4">Buka keranjang</a>
          {/if}
        </div>
      {/if}
    </aside>
  </div>
{/if}
