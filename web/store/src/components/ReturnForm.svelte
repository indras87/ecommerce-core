<script lang="ts">
  import { ApiError, RETURN_REASONS, RETURN_REASON_LABELS } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { validateReturn } from "../lib/returnForm";
  import { variantLabel } from "../lib/labels";
  import Stepper from "./Stepper.svelte";
  import PhotoUploader from "./PhotoUploader.svelte";

  type Item = { id: number; name: string; size: string; color: string; quantity: number };
  let { orderId, items }: { orderId: number; items: Item[] } = $props();

  let picked = $state<Record<number, { on: boolean; qty: number }>>(Object.fromEntries(items.map((i) => [i.id, { on: false, qty: 1 }])));
  let reason = $state("");
  let description = $state("");
  let photoUrls = $state<string[]>([]);
  let uploading = $state(false);
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);

  async function submit(e: Event) {
    e.preventDefault();
    if (loading || uploading) return;
    const chosen = items.filter((i) => picked[i.id].on).map((i) => ({ orderItemId: i.id, quantity: picked[i.id].qty, max: i.quantity }));
    errors = validateReturn({ items: chosen, reason, description, photoUrls });
    message = "";
    if (Object.keys(errors).length) return;
    loading = true;
    try {
      const res = await clientApi<{ id: number }>(`/api/orders/${orderId}/returns`, {
        body: { items: chosen.map(({ orderItemId, quantity }) => ({ orderItemId, quantity })), reason, description: description.trim(), photoUrls },
      });
      window.location.href = `/returns/${res.id}`;
      return;
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Pengajuan gagal. Coba lagi nanti.";
    }
    loading = false;
  }
</script>

<form class="min-w-0 space-y-7" onsubmit={submit}>
  <fieldset>
    <legend class="mb-2.5 text-[1.0625rem] font-bold text-nila-900">Barang yang diretur</legend>
    <div class="space-y-2.5">
      {#each items as i (i.id)}
        <div class={["flex min-h-20 items-center gap-4 rounded-md border px-4 py-3 md:px-5", picked[i.id].on ? "border-nila-900 bg-nila-50 outline outline-nila-900" : "border-edge"]}>
          <input type="checkbox" id="item-{i.id}" bind:checked={picked[i.id].on} class="h-6 w-6 shrink-0 accent-nila-900" />
          <label for="item-{i.id}" class="min-w-0 flex-1 py-2">
            <span class="block text-[1.0625rem] font-semibold text-nila-900">{i.name}</span>
            <span class="text-mist">{variantLabel(i)}, <span class="whitespace-nowrap">dibeli {i.quantity}</span></span>
          </label>
          {#if picked[i.id].on}<Stepper value={picked[i.id].qty} max={i.quantity} label="jumlah {i.name}" onchange={(q) => (picked[i.id].qty = q)} />{/if}
        </div>
      {/each}
    </div>
    {#if errors.items}<p class="field-error">{errors.items}</p>{/if}
  </fieldset>

  <div>
    <label for="reason" class="field-label">Alasan</label>
    <select id="reason" bind:value={reason} aria-invalid={!!errors.reason} class="field block w-full">
      <option value="">Pilih alasan</option>
      {#each RETURN_REASONS as r (r)}<option value={r}>{RETURN_REASON_LABELS[r]}</option>{/each}
    </select>
    {#if errors.reason}<p class="field-error">{errors.reason}</p>{/if}
  </div>

  <div>
    <label for="description" class="field-label">Deskripsi</label>
    <textarea id="description" rows="4" bind:value={description} aria-invalid={!!errors.description} aria-describedby="description-hint" class="field block w-full"></textarea>
    <p id="description-hint" class="mt-1.5 text-sm text-mist">{description.trim().length}/1000 karakter, minimal 10</p>
    {#if errors.description}<p class="field-error">{errors.description}</p>{/if}
  </div>

  <div>
    <PhotoUploader bind:urls={photoUrls} bind:uploading />
    {#if errors.photoUrls}<p class="field-error">{errors.photoUrls}</p>{/if}
  </div>

  <button type="submit" disabled={loading || uploading} class="btn-accent">
    {loading ? "Mengirim…" : "Kirim pengajuan"}
  </button>
  {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
</form>
