<script lang="ts">
  import { ApiError, type VoucherAdmin } from "@core/shared";
  import { clientApi } from "../lib/api";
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
    if (Object.keys(errors).length) return;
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
  }

  const field = "mt-1 block w-full rounded border border-line px-2 py-2 text-sm";
</script>

<form class="panel grid max-w-2xl gap-4 p-6 sm:grid-cols-2" onsubmit={save}>
  <label class="field-label">Kode
    <input bind:value={code} disabled={!!voucher} class="{field} font-mono uppercase disabled:bg-nila-50" />
    {#if errors.code}<span class="field-error">{errors.code}</span>{/if}
  </label>
  <label class="field-label">Tipe
    <select bind:value={type} class={field}>
      <option value="percentage">Persen</option>
      <option value="fixed">Nominal</option>
      <option value="free_shipping">Gratis ongkir</option>
    </select>
  </label>
  {#if type !== "free_shipping"}
    <label class="field-label">{type === "percentage" ? "Nilai (%)" : "Nilai (Rp)"}
      <input type="number" bind:value={value} class={field} />
      {#if errors.value}<span class="field-error">{errors.value}</span>{/if}
    </label>
  {/if}
  {#if type !== "fixed"}
    <label class="field-label">Potongan maksimal (Rp, kosong = tanpa batas)
      <input type="number" bind:value={maxDiscount} class={field} />
      {#if errors.maxDiscount}<span class="field-error">{errors.maxDiscount}</span>{/if}
    </label>
  {/if}
  <label class="field-label">Minimum belanja (Rp)
    <input type="number" bind:value={minSubtotal} class={field} />
    {#if errors.minSubtotal}<span class="field-error">{errors.minSubtotal}</span>{/if}
  </label>
  <label class="field-label">Mulai<input type="datetime-local" bind:value={startsAt} class={field} /></label>
  <label class="field-label">Berakhir<input type="datetime-local" bind:value={endsAt} class={field} />{#if errors.endsAt}<span class="field-error">{errors.endsAt}</span>{/if}</label>
  <label class="field-label">Batas pemakaian total (kosong = tanpa batas)
    <input type="number" bind:value={usageLimit} class={field} />
    {#if errors.usageLimit}<span class="field-error">{errors.usageLimit}</span>{/if}
  </label>
  <label class="field-label">Batas per pengguna (kosong = tanpa batas)
    <input type="number" bind:value={perUserLimit} class={field} />
    {#if errors.perUserLimit}<span class="field-error">{errors.perUserLimit}</span>{/if}
  </label>
  <label class="flex items-center gap-2 text-sm sm:col-span-2"><input type="checkbox" bind:checked={isActive} />Aktif</label>
  <div class="sm:col-span-2">
    <button type="submit" disabled={loading} class="btn-primary">{loading ? "Menyimpan…" : voucher ? "Simpan perubahan" : "Buat voucher"}</button>
    <a href="/vouchers" class="ml-3 text-sm link">Batal</a>
    {#if message}<p class="mt-2 text-sm text-bad" role="alert">{message}</p>{/if}
  </div>
</form>
