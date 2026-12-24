<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";

  let { variantId }: { variantId: number } = $props();

  let delta = $state<number | null>(null);
  let note = $state("");
  let loading = $state(false);
  let message = $state("");

  async function submit(e: Event) {
    e.preventDefault();
    if (loading) return;
    if (delta === null || !Number.isInteger(delta) || delta === 0) return (message = "Perubahan harus bilangan bulat bukan nol");
    const n = note.trim();
    if ([...n].length < 3 || [...n].length > 255) return (message = "Catatan harus 3 sampai 255 karakter");
    loading = true;
    message = "";
    try {
      await clientApi(`/api/admin/inventory/variants/${variantId}/adjust`, { body: { delta, note: n } });
      window.location.reload();
      return;
    } catch (err) {
      message = err instanceof ApiError ? (err.code === "insufficient_stock" ? "Stok tidak boleh negatif" : err.message) : "Gagal menyesuaikan stok.";
    }
    loading = false;
  }
</script>

<form class="panel isi" onsubmit={submit}>
  <h2 class="judul">Sesuaikan stok</h2>
  <div class="mt-4 flex flex-col gap-3.5 md:flex-row md:items-end">
    <label class="field-label md:w-36">Perubahan (+/−)<input type="number" step="1" bind:value={delta} class="field" /></label>
    <label class="field-label flex-1">Catatan<input bind:value={note} class="field" /></label>
    <button type="submit" disabled={loading} class="btn-primary">Sesuaikan stok</button>
  </div>
  {#if message}<p class="field-error mt-3 text-sm" role="alert">{message}</p>{/if}
</form>
