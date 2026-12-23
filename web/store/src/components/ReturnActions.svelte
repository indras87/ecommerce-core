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
  <form class="space-y-5 bg-kunyit-400 p-6 md:p-8" onsubmit={shipBack}>
    <h2 class="text-[1.625rem] font-extrabold md:text-[2rem]">Kirim barang dan isi nomor resi</h2>
    <div class="grid gap-4 md:grid-cols-2 md:gap-5">
      <label class="field-label mb-0">Kurir<input bind:value={courier} placeholder="Nama kurir" class="field mt-1.5 block w-full" /></label>
      <label class="field-label mb-0">Nomor resi<input bind:value={trackingNumber} placeholder="Huruf, angka, atau tanda hubung" class="field mt-1.5 block w-full" /></label>
    </div>
    <button type="submit" disabled={loading} class="btn-primary [--sapuan:#fff]">Kirim resi</button>
  </form>
{/if}
{#if message}<p class="alert-error mt-3" role="alert">{message}</p>{/if}
