<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { validReason } from "../lib/refundForm";
  import RefundForm from "./RefundForm.svelte";

  type Order = {
    id: number;
    status: string;
    shipmentStatus: string | null;
    refundableAmount: number;
    items: { id: number; name: string; size: string; color: string; quantity: number }[];
  };
  let { order, showSimulate = false }: { order: Order; showSimulate?: boolean } = $props();

  let loading = $state(false);
  let message = $state("");
  let refunding = $state(false);
  let cancelling = $state(false);
  let cancelReason = $state("");

  async function run(path: string, body?: unknown) {
    loading = true;
    message = "";
    try {
      await clientApi(`/api/admin/orders/${order.id}/${path}`, { method: "POST", body: body ?? {} });
      window.location.reload();
      return;
    } catch (e) {
      message = e instanceof ApiError ? e.message : "Gagal memproses. Coba lagi nanti.";
    }
    loading = false;
  }

  function cancelAndRefund(e: Event) {
    e.preventDefault();
    if (!validReason(cancelReason)) return (message = "Alasan harus 3 sampai 500 karakter");
    if (confirm("Batalkan order dan refund penuh? Tindakan ini tidak bisa dibatalkan.")) run("cancel-refund", { reason: cancelReason.trim() });
  }

  const canShip = $derived(order.status === "paid" && order.shipmentStatus === null);
  const canSimulate = $derived(showSimulate && order.shipmentStatus !== null && order.shipmentStatus !== "delivered");
  const canRefund = $derived(["paid", "shipped", "delivered"].includes(order.status) && order.refundableAmount > 0);
  const canCancel = $derived(order.status === "paid");
</script>

{#if canShip || canSimulate || canRefund || canCancel}
  <section class="space-y-3">
    <div class="flex flex-wrap gap-3">
      {#if canShip}<button type="button" disabled={loading} onclick={() => run("shipment")} class="rounded bg-slate-900 px-4 py-2 text-sm text-white disabled:opacity-50">Buat pengiriman</button>{/if}
      {#if canSimulate}<button type="button" disabled={loading} onclick={() => run("shipment/simulate-next")} class="rounded border border-slate-900 px-4 py-2 text-sm disabled:opacity-50">Simulasikan status berikutnya</button>{/if}
      {#if canRefund && !refunding}<button type="button" onclick={() => (refunding = true)} class="rounded border border-slate-900 px-4 py-2 text-sm">Refund</button>{/if}
      {#if canCancel && !cancelling}<button type="button" onclick={() => (cancelling = true)} class="rounded border border-red-600 px-4 py-2 text-sm text-red-600">Batalkan &amp; refund</button>{/if}
    </div>
    {#if message}<p class="text-sm text-red-600" role="alert">{message}</p>{/if}
    {#if refunding}<RefundForm orderId={order.id} refundableAmount={order.refundableAmount} items={order.items} onclose={() => (refunding = false)} />{/if}
    {#if cancelling}
      <form class="flex max-w-xl flex-wrap items-end gap-3 text-sm" onsubmit={cancelAndRefund}>
        <label class="flex-1">Alasan pembatalan<input bind:value={cancelReason} class="mt-1 block w-full rounded border border-slate-300 px-2 py-2" /></label>
        <button type="submit" disabled={loading} class="rounded bg-red-600 px-4 py-2 text-white disabled:opacity-50">Batalkan &amp; refund</button>
        <button type="button" onclick={() => (cancelling = false)} class="underline">Batal</button>
      </form>
    {/if}
  </section>
{/if}
