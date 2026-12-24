<script lang="ts">
  import { sizedImage, uploadToCloudinary } from "@core/shared";
  import UploadBar from "./UploadBar.svelte";

  let { label, url = $bindable(""), uploading = $bindable(false), error = "" }: { label: string; url?: string; uploading?: boolean; error?: string } = $props();
  const id = $props.id();
  let uploadError = $state("");
  let percent = $state<number>();
  let done = $state(false);

  async function upload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (!file) return;
    uploading = true;
    percent = 0;
    done = false;
    uploadError = "";
    try {
      url = await uploadToCloudinary(file, {
        cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
        uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
        apiHost: import.meta.env.PUBLIC_CLOUDINARY_API_HOST,
        onProgress: (p) => (percent = p),
      });
      done = true;
    } catch (err) {
      uploadError = err instanceof Error ? err.message : "Gagal mengunggah gambar";
    }
    percent = undefined;
    uploading = false;
  }
</script>

<fieldset class="kaca isi">
  <legend class="sr-only">{label}</legend>
  <p class="judul" aria-hidden="true">{label}</p>
  <div class="mt-3.5 flex items-center gap-4">
    {#if url}<img src={sizedImage(url, 240)} alt="Pratinjau {label.toLowerCase()}" class="h-37 w-30 shrink-0 rounded-[0.875rem] object-cover" />{:else}<div class="flex h-37 w-30 shrink-0 items-center justify-center rounded-[0.875rem] border border-dashed border-white/60 text-sm">Belum ada</div>{/if}
    <div class="min-w-0 flex-1">
      <label class="btn-terang w-full focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-kunyit-400 has-disabled:opacity-60" for="{id}-file">{uploading ? "Mengunggah…" : url ? "Ganti foto" : "Unggah foto"}
        <input id="{id}-file" type="file" accept="image/*" disabled={uploading} onchange={upload} class="sr-only" />
      </label>
      <UploadBar {percent} {done} label={label.toLowerCase()} />
      <p class="bantuan">Maksimal 5 MB, atau tempel URL.</p>
    </div>
  </div>
  <input type="url" bind:value={url} placeholder="https://" aria-label="URL {label.toLowerCase()}" class="field mt-3.5 block w-full" />
  {#if uploadError || error}<p class="field-error" role="alert">{uploadError || error}</p>{/if}
</fieldset>
