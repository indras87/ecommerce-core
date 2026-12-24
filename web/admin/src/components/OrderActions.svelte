<script lang="ts">
  import { ApiError, formatRupiah } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { confirmDialog } from "../lib/confirm";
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

  async function cancelAndRefund(e: Event) {
    e.preventDefault();
    if (!validReason(cancelReason)) return (message = "Alasan harus 3 sampai 500 karakter");
    const ok = await confirmDialog({ title: `Batalkan order #${order.id}?`, text: `Dana ${formatRupiah(order.refundableAmount)} dikembalikan penuh. Tindakan ini tidak bisa dibatalkan.`, action: "Batalkan order" });
    if (ok) run("cancel-refund", { reason: cancelReason.trim() });
  }

  const canShip = $derived(order.status === "paid" && order.shipmentStatus === null);
  const canSimulate = $derived(showSimulate && order.shipmentStatus !== null && order.shipmentStatus !== "delivered");
  const canRefund = $derived(["paid", "shipped", "delivered"].includes(order.status) && order.refundableAmount > 0);
  const canCancel = $derived(order.status === "paid");
</script>

{#if canShip || canSimulate || canRefund || canCancel}
  <section class="space-y-3 lg:space-y-5">
    <div class="flex flex-wrap gap-2.5">
      {#if canShip}<button type="button" disabled={loading} onclick={() => run("shipment")} class="btn-accent max-lg:w-full">Buat pengiriman</button>{/if}
      {#if canSimulate}<button type="button" disabled={loading} onclick={() => run("shipment/simulate-next")} class="btn-kaca max-lg:w-full">Simulasikan status berikutnya</button>{/if}
      {#if canRefund && !refunding}<button type="button" onclick={() => (refunding = true)} class="btn-terang max-lg:flex-1">Refund</button>{/if}
      {#if canCancel && !cancelling}<button type="button" onclick={() => (cancelling = true)} class="btn-kaca max-lg:flex-1">Batalkan &amp; refund</button>{/if}
    </div>
    {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
    {#if refunding}<RefundForm orderId={order.id} refundableAmount={order.refundableAmount} items={order.items} onclose={() => (refunding = false)} />{/if}
    {#if cancelling}
      <form class="panel isi space-y-4" onsubmit={cancelAndRefund}>
        <h2 class="judul">Batalkan order</h2>
        <label class="field-label">Alasan pembatalan<input bind:value={cancelReason} class="field" /></label>
        <div class="flex flex-wrap gap-2.5">
          <button type="submit" disabled={loading} class="btn-danger">Batalkan &amp; refund</button>
          <button type="button" onclick={() => (cancelling = false)} class="btn-ghost">Tutup</button>
        </div>
      </form>
    {/if}
  </section>
{/if}
