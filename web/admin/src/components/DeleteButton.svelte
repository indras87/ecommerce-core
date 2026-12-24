<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { confirmDialog } from "../lib/confirm";

  let {
    endpoint,
    label = "Hapus",
    title = "Hapus data ini?",
    confirmText = "",
    messages = {},
    redirectTo,
  }: { endpoint: string; label?: string; title?: string; confirmText?: string; messages?: Record<string, string>; redirectTo?: string } = $props();

  let loading = $state(false);
  let message = $state("");

  async function remove() {
    if (loading || !(await confirmDialog({ title, text: confirmText, action: label }))) return;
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

<button type="button" disabled={loading} onclick={remove} class="btn-hapus">{label}</button>
{#if message}<span class="field-error max-w-64 self-center whitespace-normal" role="alert">{message}</span>{/if}
