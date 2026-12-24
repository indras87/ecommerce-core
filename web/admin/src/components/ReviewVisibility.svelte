<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { confirmDialog } from "../lib/confirm";

  let { id, hidden, editedWhileHidden }: { id: number; hidden: boolean; editedWhileHidden: boolean } = $props();
  let loading = $state(false);
  let message = $state("");

  async function toggle() {
    if (loading) return;
    if (!hidden && !(await confirmDialog({ title: "Sembunyikan ulasan ini?", text: "Pembeli lain tidak melihatnya lagi. Anda bisa menampilkannya kembali kapan saja.", action: "Sembunyikan" }))) return;
    loading = true;
    message = "";
    try {
      await clientApi(`/api/admin/reviews/${id}/${hidden ? "show" : "hide"}`, { method: "POST" });
      window.location.reload();
      return;
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Gagal memproses. Coba lagi nanti.";
    }
    loading = false;
  }
</script>

<section class="kaca isi space-y-3.5">
  <div class="flex items-center justify-between gap-3">
    <h2 class="judul">Di halaman produk</h2>
    <span class={["badge", hidden ? "badge-bad" : "badge-ok"]}>{hidden ? "Disembunyikan" : "Tampil"}</span>
  </div>
  {#if editedWhileHidden}<p class="font-semibold">Pembeli sudah mengubah ulasan ini. Periksa isinya, lalu tampilkan bila sudah sesuai.</p>{/if}
  <p class="muted">Sembunyikan hanya bila isinya kasar atau membuka data pribadi. Ulasan yang tersembunyi tidak ikut dihitung di rata-rata bintang.</p>
  <button type="button" disabled={loading} onclick={toggle} class={[hidden ? "btn-terang" : "btn-kaca", "max-lg:w-full"]}>{hidden ? "Tampilkan lagi" : "Sembunyikan ulasan"}</button>
  {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
</section>
