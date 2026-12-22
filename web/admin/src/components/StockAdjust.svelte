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

<form class="flex flex-wrap items-end gap-3 panel p-4" onsubmit={submit}>
  <label class="field-label">Perubahan (+/−)<input type="number" step="1" bind:value={delta} class="mt-1 block w-28 field" /></label>
  <label class="min-w-64 flex-1 text-sm">Catatan<input bind:value={note} class="mt-1 block w-full field" /></label>
  <button type="submit" disabled={loading} class="btn-primary">Sesuaikan stok</button>
  {#if message}<p class="w-full text-sm text-bad" role="alert">{message}</p>{/if}
</form>
