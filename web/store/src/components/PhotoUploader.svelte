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
  <p class="field-label">Foto, maksimal {MAX_PHOTOS}</p>
  <div class="flex flex-wrap gap-3">
    {#each urls as url, i (url)}
      <div class="relative h-28 w-28">
        <img src={url} alt="Foto retur {i + 1}" width="112" height="112" class="h-full w-full rounded-md object-cover" />
        <button type="button" aria-label="Hapus foto {i + 1}" class="absolute top-1 right-1 flex h-8 w-8 items-center justify-center rounded-full bg-nila-900 text-lg text-white hover:bg-nila-700" onclick={() => (urls = urls.filter((u) => u !== url))}>×</button>
      </div>
    {/each}
    {#if urls.length < MAX_PHOTOS}
      <label class={["flex h-28 w-28 items-center justify-center rounded-md border border-dashed border-edge px-3 text-center font-semibold text-nila-900 transition-colors has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-nila-600", uploading ? "opacity-50" : "cursor-pointer hover:border-nila-900 hover:bg-nila-100"]}>
        Tambah foto
        <input type="file" accept="image/*" multiple disabled={uploading} onchange={onPick} class="sr-only" />
      </label>
    {/if}
  </div>
  {#if uploading}<p class="mt-1.5 text-mist" role="status">Mengunggah…</p>{/if}
  {#if error}<p class="field-error" role="alert">{error}</p>{/if}
</div>
