<script lang="ts">
  import { ApiError, RETURN_REASONS, RETURN_REASON_LABELS } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { validateReturn } from "../lib/returnForm";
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

<form class="max-w-xl space-y-5" onsubmit={submit}>
  <fieldset class="space-y-2">
    <legend class="mb-1 text-sm font-medium">Barang yang diretur</legend>
    {#each items as i (i.id)}
      <div class="flex items-center gap-3 rounded border border-slate-200 p-2 text-sm">
        <input type="checkbox" id="item-{i.id}" bind:checked={picked[i.id].on} />
        <label for="item-{i.id}" class="flex-1">{i.name} · {i.size.toUpperCase()} · {i.color} (dibeli {i.quantity})</label>
        <input type="number" min="1" max={i.quantity} bind:value={picked[i.id].qty} disabled={!picked[i.id].on} aria-label="Jumlah {i.name}" class="w-16 rounded border border-slate-300 px-2 py-1" />
      </div>
    {/each}
    {#if errors.items}<p class="text-xs text-red-600">{errors.items}</p>{/if}
  </fieldset>

  <div>
    <label for="reason" class="text-sm font-medium">Alasan</label>
    <select id="reason" bind:value={reason} class="mt-1 block w-full rounded border border-slate-300 px-2 py-2 text-sm">
      <option value="">Pilih alasan</option>
      {#each RETURN_REASONS as r (r)}<option value={r}>{RETURN_REASON_LABELS[r]}</option>{/each}
    </select>
    {#if errors.reason}<p class="text-xs text-red-600">{errors.reason}</p>{/if}
  </div>

  <div>
    <label for="description" class="text-sm font-medium">Deskripsi</label>
    <textarea id="description" rows="4" bind:value={description} class="mt-1 block w-full rounded border border-slate-300 px-2 py-2 text-sm"></textarea>
    <p class="text-xs text-slate-500">{description.trim().length}/1000 karakter (minimal 10)</p>
    {#if errors.description}<p class="text-xs text-red-600">{errors.description}</p>{/if}
  </div>

  <PhotoUploader bind:urls={photoUrls} bind:uploading />
  {#if errors.photoUrls}<p class="text-xs text-red-600">{errors.photoUrls}</p>{/if}

  <button type="submit" disabled={loading || uploading} class="rounded bg-slate-900 px-5 py-2 text-sm text-white disabled:cursor-not-allowed disabled:bg-slate-300">
    {loading ? "Mengirim…" : "Kirim pengajuan"}
  </button>
  {#if message}<p class="text-sm text-red-600" role="alert">{message}</p>{/if}
</form>
