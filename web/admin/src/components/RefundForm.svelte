<script lang="ts">
  import { ApiError, formatRupiah, variantLabel } from "@core/shared";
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

<form class="panel isi space-y-4" onsubmit={submit}>
  <div>
    <h2 class="judul">Refund</h2>
    <p class="muted text-sm">Maksimal {formatRupiah(refundableAmount)}</p>
  </div>
  <label class="field-label">Jumlah (Rp)<input type="number" bind:value={amount} class="field" />{#if errors.amount}<span class="field-error block">{errors.amount}</span>{/if}</label>
  <label class="field-label">Alasan<input bind:value={reason} class="field" />{#if errors.reason}<span class="field-error block">{errors.reason}</span>{/if}</label>
  <fieldset>
    <legend class="text-sm font-semibold">Kembalikan ke stok</legend>
    {#each items as i (i.id)}
      <div class="mt-2.5 flex items-center gap-3.5">
        <input type="number" min="0" max={i.quantity} bind:value={restock[i.id]} aria-label="Jumlah {i.name} yang dikembalikan ke stok" class="field w-18 text-center" />
        <span class="min-w-0">{i.name}, {variantLabel(i)}<span class="block text-sm text-mist">Dibeli {i.quantity}</span>
          {#if errors[`restock:${i.id}`]}<span class="field-error block">{errors[`restock:${i.id}`]}</span>{/if}
        </span>
      </div>
    {/each}
  </fieldset>
  <div class="flex flex-wrap gap-2.5">
    <button type="submit" disabled={loading} class="btn-primary">{loading ? "Memproses…" : "Buat refund"}</button>
    <button type="button" onclick={onclose} class="btn-ghost">Batal</button>
  </div>
  {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
</form>
