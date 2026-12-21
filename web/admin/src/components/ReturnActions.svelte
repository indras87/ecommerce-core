<script lang="ts">
  import { ApiError, formatRupiah } from "@core/shared";
  import { clientApi } from "../lib/api";

  type Item = { id: number; name: string; size: string; color: string; quantity: number };
  let {
    returnRequest,
    suggestedRefund,
    refundable,
  }: { returnRequest: { id: number; status: string; items: Item[] }; suggestedRefund: number; refundable: number } = $props();

  let note = $state("");
  let restock = $state<Record<number, boolean>>(Object.fromEntries(returnRequest.items.map((i) => [i.id, true])));
  let amount = $state(Math.min(suggestedRefund, refundable));
  let reason = $state("");
  let loading = $state(false);
  let message = $state("");

  async function run(path: string, body: unknown) {
    loading = true;
    message = "";
    try {
      await clientApi(`/api/admin/returns/${returnRequest.id}/${path}`, { method: "POST", body });
      window.location.reload();
      return;
    } catch (e) {
      message = e instanceof ApiError ? e.message : "Gagal memproses. Coba lagi nanti.";
    }
    loading = false;
  }

  const approve = () => run("approve", { note: note.trim() });

  function reject() {
    if ([...note.trim()].length < 3) return (message = "Catatan penolakan wajib, minimal 3 karakter");
    run("reject", { note: note.trim() });
  }

  const receive = (e: Event) => {
    e.preventDefault();
    run("receive", { items: returnRequest.items.map((i) => ({ returnItemId: i.id, restock: !!restock[i.id] })) });
  };

  function refund(e: Event) {
    e.preventDefault();
    if (!Number.isInteger(amount) || amount < 1 || amount > refundable) return (message = `Jumlah refund harus 1 sampai ${refundable}`);
    const r = reason.trim();
    if (r && ([...r].length < 3 || [...r].length > 500)) return (message = "Alasan harus 3 sampai 500 karakter");
    run("refund", { amount, ...(r ? { reason: r } : {}) });
  }
</script>

{#if returnRequest.status === "requested"}
  <section class="max-w-xl space-y-2 text-sm">
    <label class="block">Catatan (wajib untuk menolak)<input bind:value={note} class="mt-1 block w-full rounded border border-slate-300 px-2 py-2" /></label>
    <div class="flex gap-3">
      <button type="button" disabled={loading} onclick={approve} class="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50">Setujui</button>
      <button type="button" disabled={loading} onclick={reject} class="rounded border border-red-600 px-4 py-2 text-red-600 disabled:opacity-50">Tolak</button>
    </div>
  </section>
{:else if returnRequest.status === "shipped_back"}
  <form class="max-w-xl space-y-2 text-sm" onsubmit={receive}>
    <p class="font-medium">Tandai diterima: centang barang yang dikembalikan ke stok</p>
    {#each returnRequest.items as i (i.id)}
      <label class="flex items-center gap-2"><input type="checkbox" bind:checked={restock[i.id]} />{i.name} · {i.size.toUpperCase()} · {i.color} × {i.quantity}</label>
    {/each}
    <button type="submit" disabled={loading} class="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50">Tandai diterima</button>
  </form>
{:else if returnRequest.status === "received"}
  <form class="max-w-xl space-y-2 text-sm" onsubmit={refund}>
    <p class="font-medium">Refund (saran {formatRupiah(suggestedRefund)}, maksimal {formatRupiah(refundable)})</p>
    <label class="block">Jumlah (Rp)<input type="number" bind:value={amount} class="mt-1 block w-48 rounded border border-slate-300 px-2 py-2" /></label>
    <label class="block">Alasan (opsional)<input bind:value={reason} class="mt-1 block w-full rounded border border-slate-300 px-2 py-2" /></label>
    <button type="submit" disabled={loading} class="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50">Buat refund</button>
  </form>
{/if}
{#if message}<p class="mt-2 text-sm text-red-600" role="alert">{message}</p>{/if}
