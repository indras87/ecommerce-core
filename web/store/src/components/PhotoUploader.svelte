<script lang="ts">
  import { uploadText, uploadToCloudinary } from "@core/shared";
  import { MAX_PHOTOS } from "../lib/returnForm";

  let { urls = $bindable([]), uploading = $bindable(false) }: { urls?: string[]; uploading?: boolean } = $props();
  type Pending = { name: string; preview: string; percent: number; url: string };
  let pending = $state<Pending[]>([]);
  let finished = $state(0);
  let error = $state("");
  const ready = $derived(pending.filter((p) => p.url).length);

  async function onPick(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const files = [...(input.files ?? [])].slice(0, MAX_PHOTOS - urls.length);
    input.value = "";
    if (files.length === 0) return;
    error = "";
    finished = 0;
    uploading = true;
    pending = files.map((f) => ({ name: f.name, preview: URL.createObjectURL(f), percent: 0, url: "" }));
    const upload = async (file: File, p: Pending) => {
      try {
        p.url = await uploadToCloudinary(file, {
          cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
          uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
          apiHost: import.meta.env.PUBLIC_CLOUDINARY_API_HOST,
          onProgress: (percent) => (p.percent = percent),
        });
      } catch (err) {
        error = err instanceof Error ? err.message : "Gagal mengunggah gambar";
        pending = pending.filter((x) => x !== p);
      }
      URL.revokeObjectURL(p.preview);
    };
    const batch = [...pending];
    await Promise.all(files.map((f, i) => upload(f, batch[i]))); // bersamaan, urutannya tetap
    finished = pending.length;
    urls = [...urls, ...pending.map((p) => p.url)];
    pending = [];
    uploading = false;
  }
</script>

<div>
  <p class="field-label">Foto, maksimal {MAX_PHOTOS}</p>
  <div class="flex flex-wrap gap-3">
    {#each urls as url, i (url)}
      <div class="relative h-28 w-28">
        <img src={url} alt="Foto {i + 1}" width="112" height="112" class="h-full w-full rounded-md object-cover" />
        <button type="button" aria-label="Hapus foto {i + 1}" class="absolute top-1 right-1 flex h-8 w-8 items-center justify-center rounded-full bg-nila-900 text-lg text-white hover:bg-nila-700" onclick={() => { urls = urls.filter((u) => u !== url); finished = 0; }}>×</button>
      </div>
    {/each}
    {#each pending as p (p.preview)}
      <div class="relative h-28 w-28 overflow-hidden rounded-md bg-nila-100">
        <img src={p.preview} alt="" width="112" height="112" class={["h-full w-full object-cover transition-opacity", !p.url && "opacity-50"]} />
        <div class="absolute inset-x-0 bottom-0 bg-white px-2 pt-1 pb-2">
          <p class={["text-sm font-semibold tabular-nums", p.url ? "text-ok" : "text-nila-900"]}>{p.url ? "Selesai" : uploadText(p.percent)}</p>
          <progress class="bar-unggah" max="100" value={p.url ? 100 : p.percent} aria-label="Unggahan {p.name}"></progress>
        </div>
      </div>
    {/each}
    {#if urls.length + pending.length < MAX_PHOTOS}
      <label class={["flex h-28 w-28 items-center justify-center rounded-md border border-dashed border-edge px-3 text-center font-semibold text-nila-900 transition-colors has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-nila-600", uploading ? "opacity-50" : "cursor-pointer hover:border-nila-900 hover:bg-nila-100"]}>
        Tambah foto
        <input type="file" accept="image/*" multiple disabled={uploading} onchange={onPick} class="sr-only" />
      </label>
    {/if}
  </div>
  <p class={["mt-1.5 font-medium", uploading ? "text-mist" : "text-ok"]} role="status">
    {#if uploading}Mengunggah, {ready} dari {pending.length} foto selesai…{:else if finished}✓ {finished} foto selesai diunggah{/if}
  </p>
  {#if error}<p class="field-error" role="alert">{error}</p>{/if}
</div>
