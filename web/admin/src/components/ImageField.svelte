<script lang="ts">
  import { uploadToCloudinary } from "@core/shared";

  let { label, url = $bindable(""), uploading = $bindable(false), error = "" }: { label: string; url?: string; uploading?: boolean; error?: string } = $props();
  const id = $props.id();
  let uploadError = $state("");

  async function upload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (!file) return;
    uploading = true;
    uploadError = "";
    try {
      url = await uploadToCloudinary(file, {
        cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
        uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
      });
    } catch (err) {
      uploadError = err instanceof Error ? err.message : "Gagal mengunggah gambar";
    }
    uploading = false;
  }
</script>

<fieldset class="rounded-md border border-line p-4">
  <legend class="px-1 text-sm font-medium">{label}</legend>
  <div class="flex flex-wrap gap-4">
    {#if url}<img src={url} alt="Pratinjau {label.toLowerCase()}" class="h-32 w-32 rounded bg-nila-50 object-cover" />{:else}<div class="flex h-32 w-32 items-center justify-center rounded bg-nila-50 text-xs text-mist">Belum ada</div>{/if}
    <div class="min-w-56 flex-1 space-y-3 text-sm">
      <label class="block" for="{id}-file">Unggah dari komputer (maks 5 MB)
        <input id="{id}-file" type="file" accept="image/*" disabled={uploading} onchange={upload} class="mt-1 block w-full text-xs" />
      </label>
      <label class="block" for="{id}-url">atau tempel URL
        <input id="{id}-url" type="url" bind:value={url} placeholder="https://" class="field mt-1 block w-full" />
      </label>
      {#if uploading}<p class="text-xs text-mist" role="status">Mengunggah…</p>{/if}
      {#if uploadError || error}<p class="field-error" role="alert">{uploadError || error}</p>{/if}
    </div>
  </div>
</fieldset>
