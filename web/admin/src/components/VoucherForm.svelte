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

  const field = "mt-1 block w-full rounded border border-slate-300 px-2 py-2 text-sm";
</script>

<form class="grid max-w-2xl gap-4 sm:grid-cols-2" onsubmit={save}>
  <label class="text-sm">Kode
    <input bind:value={code} disabled={!!voucher} class="{field} font-mono uppercase disabled:bg-slate-100" />
    {#if errors.code}<span class="text-xs text-red-600">{errors.code}</span>{/if}
  </label>
  <label class="text-sm">Tipe
    <select bind:value={type} class={field}>
      <option value="percentage">Persen</option>
      <option value="fixed">Nominal</option>
      <option value="free_shipping">Gratis ongkir</option>
    </select>
  </label>
  {#if type !== "free_shipping"}
    <label class="text-sm">{type === "percentage" ? "Nilai (%)" : "Nilai (Rp)"}
      <input type="number" bind:value={value} class={field} />
      {#if errors.value}<span class="text-xs text-red-600">{errors.value}</span>{/if}
    </label>
  {/if}
  {#if type !== "fixed"}
    <label class="text-sm">Potongan maksimal (Rp, kosong = tanpa batas)
      <input type="number" bind:value={maxDiscount} class={field} />
      {#if errors.maxDiscount}<span class="text-xs text-red-600">{errors.maxDiscount}</span>{/if}
    </label>
  {/if}
  <label class="text-sm">Minimum belanja (Rp)
    <input type="number" bind:value={minSubtotal} class={field} />
    {#if errors.minSubtotal}<span class="text-xs text-red-600">{errors.minSubtotal}</span>{/if}
  </label>
  <label class="text-sm">Mulai<input type="datetime-local" bind:value={startsAt} class={field} /></label>
  <label class="text-sm">Berakhir<input type="datetime-local" bind:value={endsAt} class={field} />{#if errors.endsAt}<span class="text-xs text-red-600">{errors.endsAt}</span>{/if}</label>
  <label class="text-sm">Batas pemakaian total (kosong = tanpa batas)
    <input type="number" bind:value={usageLimit} class={field} />
    {#if errors.usageLimit}<span class="text-xs text-red-600">{errors.usageLimit}</span>{/if}
  </label>
  <label class="text-sm">Batas per pengguna (kosong = tanpa batas)
    <input type="number" bind:value={perUserLimit} class={field} />
    {#if errors.perUserLimit}<span class="text-xs text-red-600">{errors.perUserLimit}</span>{/if}
  </label>
  <label class="flex items-center gap-2 text-sm sm:col-span-2"><input type="checkbox" bind:checked={isActive} />Aktif</label>
  <div class="sm:col-span-2">
    <button type="submit" disabled={loading} class="rounded bg-slate-900 px-5 py-2 text-sm text-white disabled:opacity-50">{loading ? "Menyimpan…" : voucher ? "Simpan perubahan" : "Buat voucher"}</button>
    <a href="/vouchers" class="ml-3 text-sm underline">Batal</a>
    {#if message}<p class="mt-2 text-sm text-red-600" role="alert">{message}</p>{/if}
  </div>
</form>
