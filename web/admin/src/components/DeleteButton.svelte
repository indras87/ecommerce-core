<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";

  let {
    endpoint,
    label = "Hapus",
    confirmText = "Hapus data ini?",
    messages = {},
    redirectTo,
  }: { endpoint: string; label?: string; confirmText?: string; messages?: Record<string, string>; redirectTo?: string } = $props();

  let loading = $state(false);
  let message = $state("");

  async function remove() {
    if (loading || !confirm(confirmText)) return;
    loading = true;
    message = "";
    try {
      await clientApi(endpoint, { method: "DELETE" });
      if (redirectTo) window.location.href = redirectTo;
      else window.location.reload();
      return;
    } catch (e) {
      message = e instanceof ApiError ? (messages[e.code] ?? e.message) : "Gagal menghapus. Coba lagi nanti.";
    }
    loading = false;
  }
</script>

<button type="button" disabled={loading} onclick={remove} class="text-red-600 underline disabled:opacity-50">{label}</button>
{#if message}<span class="ml-2 text-xs text-red-600" role="alert">{message}</span>{/if}
