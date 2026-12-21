<script lang="ts">
  import { ApiError, formatRupiah } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { validateRefund, type RefundOrder } from "../lib/refundForm";

  type Item = { id: number; name: string; size: string; color: string; quantity: number };
  let { orderId, refundableAmount, items, onclose }: { orderId: number; refundableAmount: number; items: Item[]; onclose: () => void } = $props();

  const order: RefundOrder = { refundableAmount, items };
  let amount = $state(refundableAmount);
  let reason = $state("");
  let restock = $state<Record<number, number>>(Object.fromEntries(items.map((i) => [i.id, 0])));
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);

  async function submit(e: Event) {
    e.preventDefault();
    if (loading) return;
    const restockItems = items.filter((i) => restock[i.id] > 0).map((i) => ({ orderItemId: i.id, quantity: restock[i.id] }));
    errors = validateRefund({ amount, reason, restock: restockItems }, order);
    message = "";
    if (Object.keys(errors).length) return;
    loading = true;
    try {
      await clientApi(`/api/admin/orders/${orderId}/refunds`, { body: { amount, reason: reason.trim(), restockItems } });
      window.location.reload();
      return;
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Refund gagal. Coba lagi nanti.";
    }
    loading = false;
  }
</script>

<form class="max-w-xl space-y-3 rounded border border-slate-200 bg-white p-4 text-sm" onsubmit={submit}>
  <h3 class="font-medium">Refund (maksimal {formatRupiah(refundableAmount)})</h3>
  <label class="block">Jumlah (Rp)<input type="number" bind:value={amount} class="mt-1 block w-48 rounded border border-slate-300 px-2 py-2" />{#if errors.amount}<span class="text-xs text-red-600">{errors.amount}</span>{/if}</label>
  <label class="block">Alasan<input bind:value={reason} class="mt-1 block w-full rounded border border-slate-300 px-2 py-2" />{#if errors.reason}<span class="text-xs text-red-600">{errors.reason}</span>{/if}</label>
  <fieldset class="space-y-1">
    <legend class="mb-1">Restock barang (jumlah yang dikembalikan ke stok)</legend>
    {#each items as i (i.id)}
      <div class="flex items-center gap-2">
        <input type="number" min="0" max={i.quantity} bind:value={restock[i.id]} aria-label="Restock {i.name}" class="w-16 rounded border border-slate-300 px-2 py-1" />
        <span>{i.name} · {i.size.toUpperCase()} · {i.color} (dibeli {i.quantity})</span>
        {#if errors[`restock:${i.id}`]}<span class="text-xs text-red-600">{errors[`restock:${i.id}`]}</span>{/if}
      </div>
    {/each}
  </fieldset>
  <div class="flex items-center gap-3">
    <button type="submit" disabled={loading} class="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50">{loading ? "Memproses…" : "Buat refund"}</button>
    <button type="button" onclick={onclose} class="underline">Batal</button>
  </div>
  {#if message}<p class="text-red-600" role="alert">{message}</p>{/if}
</form>
