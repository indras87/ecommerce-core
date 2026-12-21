<script lang="ts">
  import { uploadToCloudinary } from "@core/shared";
  import { MAX_PHOTOS } from "../lib/returnForm";

  let { urls = $bindable([]), uploading = $bindable(false) }: { urls?: string[]; uploading?: boolean } = $props();
  let error = $state("");

  async function onPick(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const files = [...(input.files ?? [])].slice(0, MAX_PHOTOS - urls.length);
    input.value = "";
    if (files.length === 0) return;
    error = "";
    uploading = true;
    for (const file of files) {
      try {
        const url = await uploadToCloudinary(file, {
          cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
          uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
        });
        urls = [...urls, url];
      } catch (err) {
        error = err instanceof Error ? err.message : "Gagal mengunggah gambar";
      }
    }
    uploading = false;
  }
</script>

<div>
  <p class="mb-1 text-sm font-medium">Foto (maksimal {MAX_PHOTOS})</p>
  <div class="flex flex-wrap gap-2">
    {#each urls as url, i (url)}
      <div class="relative h-20 w-20">
        <img src={url} alt="Foto retur {i + 1}" class="h-full w-full rounded object-cover" />
        <button type="button" aria-label="Hapus foto {i + 1}" class="absolute -right-1 -top-1 h-5 w-5 rounded-full bg-slate-900 text-xs text-white" onclick={() => (urls = urls.filter((u) => u !== url))}>×</button>
      </div>
    {/each}
  </div>
  {#if urls.length < MAX_PHOTOS}
    <input type="file" accept="image/*" multiple disabled={uploading} onchange={onPick} class="mt-2 block text-sm" />
  {/if}
  {#if uploading}<p class="mt-1 text-sm text-slate-500" role="status">Mengunggah…</p>{/if}
  {#if error}<p class="mt-1 text-sm text-red-600" role="alert">{error}</p>{/if}
</div>
