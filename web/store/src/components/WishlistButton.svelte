<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";

  let { productId, saved: initial = false, signedIn = false }: { productId: number; saved?: boolean; signedIn?: boolean } = $props();
  let saved = $state(initial);
  let busy = $state(false);
  let error = $state("");

  async function toggle() {
    if (busy) return;
    if (!signedIn) {
      window.location.href = `/sign-in?redirect_url=${encodeURIComponent(`/products/${productId}`)}`;
      return;
    }
    busy = true;
    error = "";
    const next = !saved;
    saved = next;
    try {
      await clientApi(`/api/wishlist/${productId}`, { method: next ? "PUT" : "DELETE" });
    } catch (e) {
      saved = !next;
      error = e instanceof ApiError ? e.message : "Gagal menyimpan. Coba lagi nanti.";
    }
    busy = false;
  }
</script>

<button type="button" aria-pressed={saved} onclick={toggle} class="btn-ghost inline-flex items-center gap-2">
  <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true" class={saved ? "fill-bad text-bad" : "fill-none text-nila-900"} stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M12 20S4 14.5 4 9a4.2 4.2 0 0 1 8-1.7A4.2 4.2 0 0 1 20 9c0 5.5-8 11-8 11z" /></svg>
  {saved ? "Tersimpan di wishlist" : "Simpan ke wishlist"}
</button>
{#if error}<p class="alert-error mt-2" role="alert">{error}</p>{/if}
