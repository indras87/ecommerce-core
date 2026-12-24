<script lang="ts">
  import { ApiError, type VoucherAdmin } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { revealError } from "../lib/revealError";
  import { isoToLocal, localToIso, validateVoucher } from "../lib/voucherForm";

  let { voucher }: { voucher?: VoucherAdmin } = $props();

  let code = $state(voucher?.code ?? "");
  let type = $state<VoucherAdmin["type"]>(voucher?.type ?? "percentage");
  let value = $state(voucher?.value ?? 10);
  let maxDiscount = $state<number | null>(voucher?.maxDiscount ?? null);
  let minSubtotal = $state(voucher?.minSubtotal ?? 0);
  let startsAt = $state(voucher ? isoToLocal(voucher.startsAt) : "");
  let endsAt = $state(voucher ? isoToLocal(voucher.endsAt) : "");
  let usageLimit = $state<number | null>(voucher?.usageLimit ?? null);
  let perUserLimit = $state<number | null>(voucher?.perUserLimit ?? null);
  let isActive = $state(voucher?.isActive ?? true);
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);

  // Input angka kosong menghasilkan null atau NaN; keduanya jadi "tanpa batas".
  const opt = (n: number | null) => (n === null || Number.isNaN(n) ? null : n);

  async function save(e: Event) {
    e.preventDefault();
    if (loading) return;
    const body = {
      type,
      value: type === "free_shipping" ? 0 : value,
      maxDiscount: type === "fixed" ? null : opt(maxDiscount),
      minSubtotal,
      startsAt: localToIso(startsAt),
      endsAt: localToIso(endsAt),
      usageLimit: opt(usageLimit),
      perUserLimit: opt(perUserLimit),
      isActive,
    };
    errors = validateVoucher({ ...body, code: voucher ? undefined : code });
    message = "";
    if (Object.keys(errors).length) return revealError();
    loading = true;
    try {
      if (voucher) await clientApi(`/api/admin/vouchers/${voucher.id}`, { method: "PUT", body });
      else await clientApi("/api/admin/vouchers", { body: { code: code.trim(), ...body } });
      window.location.href = "/vouchers";
      return;
    } catch (err) {
      if (err instanceof ApiError && err.code === "code_taken") errors.code = "Kode voucher sudah dipakai";
      else message = err instanceof ApiError ? err.message : "Gagal menyimpan. Coba lagi nanti.";
    }
    loading = false;
    revealError();
  }
</script>

<form id="form-voucher" class="kolom" onsubmit={save}>
  <div class="kolom-utama">
    <section class="panel isi">
      <h2 class="judul">Potongan</h2>
      <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
        <label class="field-label">Kode
          <input bind:value={code} disabled={!!voucher} class="field uppercase disabled:bg-nila-100" />
          {#if voucher}<span class="bantuan">Kode tidak bisa diubah setelah dibuat.</span>{/if}
          {#if errors.code}<span class="field-error block">{errors.code}</span>{/if}
        </label>
        <label class="field-label">Tipe
          <select bind:value={type} class="field">
            <option value="percentage">Persen</option>
            <option value="fixed">Nominal</option>
            <option value="free_shipping">Gratis ongkir</option>
          </select>
        </label>
        {#if type !== "free_shipping"}
          <label class="field-label">{type === "percentage" ? "Nilai (%)" : "Nilai (Rp)"}
            <input type="number" bind:value={value} class="field" />
            {#if errors.value}<span class="field-error block">{errors.value}</span>{/if}
          </label>
        {/if}
        {#if type !== "fixed"}
          <label class="field-label">Potongan maksimal (Rp)
            <input type="number" bind:value={maxDiscount} class="field" />
            <span class="bantuan">Kosongkan bila tanpa batas.</span>
            {#if errors.maxDiscount}<span class="field-error block">{errors.maxDiscount}</span>{/if}
          </label>
        {/if}
        <label class="field-label">Minimum belanja (Rp)
          <input type="number" bind:value={minSubtotal} class="field" />
          {#if errors.minSubtotal}<span class="field-error block">{errors.minSubtotal}</span>{/if}
        </label>
      </div>
    </section>

    <section class="panel isi">
      <h2 class="judul">Periode dan batas</h2>
      <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
        <label class="field-label">Mulai<input type="datetime-local" bind:value={startsAt} class="field" /></label>
        <label class="field-label">Berakhir<input type="datetime-local" bind:value={endsAt} class="field" />{#if errors.endsAt}<span class="field-error block">{errors.endsAt}</span>{/if}</label>
        <label class="field-label">Batas pemakaian total
          <input type="number" bind:value={usageLimit} class="field" />
          <span class="bantuan">Kosongkan bila tanpa batas.</span>
          {#if errors.usageLimit}<span class="field-error block">{errors.usageLimit}</span>{/if}
        </label>
        <label class="field-label">Batas per pengguna
          <input type="number" bind:value={perUserLimit} class="field" />
          <span class="bantuan">Kosongkan bila tanpa batas.</span>
          {#if errors.perUserLimit}<span class="field-error block">{errors.perUserLimit}</span>{/if}
        </label>
      </div>
    </section>
    {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
  </div>

  <section class="kaca isi kolom-riwayat">
    <h2 class="judul">Status</h2>
    <label class="mt-2 flex min-h-11 items-center gap-3 font-semibold"><input type="checkbox" bind:checked={isActive} class="sakelar" />Aktif</label>
    <p class="muted mt-1.5">Voucher aktif bisa dipakai pembeli selama periodenya berjalan.</p>
    {#if voucher}
      <div class="mt-4 border-t border-white/20 pt-3.5">
        <p class="font-semibold">{voucher.usageLimit ? `${voucher.usedCount} dari ${voucher.usageLimit} terpakai` : `${voucher.usedCount} kali dipakai`}</p>
        {#if voucher.usageLimit}<div class="mt-2.5 h-2 overflow-hidden rounded-full bg-white/20"><div class="h-full rounded-full bg-kunyit-400" style="width:{Math.min(100, (voucher.usedCount / voucher.usageLimit) * 100)}%"></div></div>{/if}
      </div>
    {/if}
  </section>

  <button type="submit" disabled={loading} class="btn-accent w-full lg:hidden">{loading ? "Menyimpan…" : voucher ? "Simpan perubahan" : "Buat voucher"}</button>
</form>
