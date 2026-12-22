<script lang="ts">
  import { ApiError, type ReturnStatus } from "@core/shared";
  import { clientApi } from "../lib/api";

  let { id, status }: { id: number; status: ReturnStatus } = $props();

  let courier = $state("");
  let trackingNumber = $state("");
  let loading = $state(false);
  let message = $state("");

  async function run(path: string, body?: unknown) {
    loading = true;
    message = "";
    try {
      await clientApi(`/api/returns/${id}/${path}`, { method: "POST", body: body ?? {} });
      window.location.reload();
      return;
    } catch (e) {
      message = e instanceof ApiError ? e.message : "Gagal memproses. Coba lagi nanti.";
    }
    loading = false;
  }

  const cancel = () => confirm("Batalkan pengajuan retur ini?") && run("cancel");

  function shipBack(e: Event) {
    e.preventDefault();
    const c = courier.trim();
    const t = trackingNumber.trim();
    if (c.length < 2 || c.length > 50) return (message = "Kurir harus 2 sampai 50 karakter");
    if (!/^[A-Za-z0-9-]{3,50}$/.test(t)) return (message = "Nomor resi 3 sampai 50 karakter: huruf, angka, atau tanda hubung");
    run("ship-back", { courier: c, trackingNumber: t });
  }
</script>

{#if status === "requested"}
  <button type="button" disabled={loading} onclick={cancel} class="btn-danger">Batalkan pengajuan</button>
{:else if status === "approved"}
  <form class="flex flex-wrap items-end gap-3" onsubmit={shipBack}>
    <label class="field-label">Kurir<input bind:value={courier} class="field mt-1 block w-40 font-normal" /></label>
    <label class="field-label">Nomor resi<input bind:value={trackingNumber} class="field mt-1 block w-48 font-normal" /></label>
    <button type="submit" disabled={loading} class="btn-primary">Kirim resi</button>
  </form>
{/if}
{#if message}<p class="mt-2 text-sm text-bad" role="alert">{message}</p>{/if}
