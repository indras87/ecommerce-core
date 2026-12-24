<script lang="ts">
  import { ApiError, MAX_REVIEW_BODY } from "@core/shared";
  import { clientApi } from "../lib/api";

  let { id, reply }: { id: number; reply: string } = $props();
  let text = $state(reply);
  let loading = $state(false);
  let message = $state("");
  const changed = $derived(text.trim() !== reply);

  async function save(e: Event) {
    e.preventDefault();
    if (loading || !changed) return;
    loading = true;
    message = "";
    try {
      await clientApi(`/api/admin/reviews/${id}/reply`, { method: "PUT", body: { reply: text.trim() } });
      window.location.reload();
      return;
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Gagal menyimpan balasan. Coba lagi nanti.";
    }
    loading = false;
  }
</script>

<form class="panel isi space-y-4" onsubmit={save}>
  <h2 class="judul">Balasan toko</h2>
  <label class="field-label">Balasan
    <textarea rows="4" maxlength={MAX_REVIEW_BODY} bind:value={text} class="field"></textarea>
    <span class="bantuan">Tampil di bawah ulasan ini di halaman produk.{reply ? " Kosongkan untuk menghapusnya." : ""}</span>
  </label>
  <button type="submit" disabled={loading || !changed} class="btn-primary max-lg:w-full">{loading ? "Menyimpan…" : reply && !text.trim() ? "Hapus balasan" : reply ? "Simpan balasan" : "Kirim balasan"}</button>
  {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
</form>
