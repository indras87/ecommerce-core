<script lang="ts">
  import { ApiError, formatRupiah, variantLabel } from "@core/shared";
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
  <section class="panel isi space-y-4">
    <h2 class="judul">Tinjau pengajuan</h2>
    <label class="field-label">Catatan (wajib untuk menolak)<input bind:value={note} class="field" /></label>
    <div class="flex gap-2.5">
      <button type="button" disabled={loading} onclick={approve} class="btn-primary max-lg:flex-1">Setujui</button>
      <button type="button" disabled={loading} onclick={reject} class="btn-danger max-lg:flex-1">Tolak</button>
    </div>
    {@render pesan()}
  </section>
{:else if returnRequest.status === "shipped_back"}
  <form class="panel isi space-y-4" onsubmit={receive}>
    <div>
      <h2 class="judul">Terima barang</h2>
      <p class="muted text-sm">Centang barang yang dikembalikan ke stok.</p>
    </div>
    <div>
      {#each returnRequest.items as i (i.id)}
        <label class="flex min-h-11 items-center gap-3"><input type="checkbox" bind:checked={restock[i.id]} class="centang" />{i.name}, {variantLabel(i)}, {i.quantity} barang</label>
      {/each}
    </div>
    <button type="submit" disabled={loading} class="btn-primary max-lg:w-full">Tandai diterima</button>
    {@render pesan()}
  </form>
{:else if returnRequest.status === "received"}
  <form class="panel isi space-y-4" onsubmit={refund}>
    <div>
      <h2 class="judul">Kembalikan dana</h2>
      <p class="muted text-sm">Saran {formatRupiah(suggestedRefund)}, maksimal {formatRupiah(refundable)}</p>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <label class="field-label">Jumlah (Rp)<input type="number" bind:value={amount} class="field" /></label>
      <label class="field-label">Alasan (opsional)<input bind:value={reason} class="field" /></label>
    </div>
    <button type="submit" disabled={loading} class="btn-primary max-lg:w-full">Buat refund</button>
    {@render pesan()}
  </form>
{:else if returnRequest.status === "approved"}
  <section class="panel isi">
    <h2 class="judul">Menunggu barang</h2>
    <p class="muted mt-2">Pelanggan sudah diminta mengirim barang dan mengisi nomor resi. Tombol terima muncul setelah barang dikirim.</p>
  </section>
{/if}

{#snippet pesan()}
  {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
{/snippet}
