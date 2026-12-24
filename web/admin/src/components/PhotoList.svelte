<script lang="ts">
  import { MAX_PRODUCT_PHOTOS, sizedImage, UploadNetworkError, uploadText, uploadToCloudinary } from "@core/shared";
  import { movePhoto } from "../lib/variantMatrix";

  let { photos = $bindable([]), uploading = $bindable(false), error = "" }: { photos?: string[]; uploading?: boolean; error?: string } = $props();
  type Pending = { name: string; preview: string; percent: number; status: "waiting" | "sending" | "done" };
  let pending = $state<Pending[]>([]);
  let finished = $state(0);
  let messages = $state<string[]>([]);

  async function upload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const picked = [...(input.files ?? [])];
    input.value = "";
    const files = picked.slice(0, MAX_PRODUCT_PHOTOS - photos.length);
    if (picked.length === 0) return;
    messages = picked.length > files.length ? [`${picked.length - files.length} foto tidak diunggah karena batasnya ${MAX_PRODUCT_PHOTOS}.`] : [];
    finished = 0;
    uploading = true;
    pending = files.map((f) => ({ name: f.name, preview: URL.createObjectURL(f), percent: 0, status: "waiting" }));
    const added: string[] = [];
    for (const [i, p] of [...pending].entries()) {
      p.status = "sending";
      try {
        const url = await uploadToCloudinary(files[i], {
          cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
          uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
          apiHost: import.meta.env.PUBLIC_CLOUDINARY_API_HOST,
          onProgress: (percent) => (p.percent = percent),
        });
        added.push(url);
        p.status = "done";
      } catch (err) {
        messages = [...messages, `${p.name}: ${err instanceof Error ? err.message : "Gagal mengunggah gambar"}`];
        pending = pending.filter((x) => x !== p);
        if (err instanceof UploadNetworkError) {
          const left = files.length - i - 1;
          if (left) messages = [...messages, `${left} foto lain belum diunggah. Pilih lagi setelah koneksi pulih.`];
          break;
        }
      }
    }
    photos = [...photos, ...added];
    finished = added.length;
    for (const p of pending) URL.revokeObjectURL(p.preview);
    pending = [];
    uploading = false;
  }
</script>

<section class="panel isi">
  <div class="flex items-baseline justify-between gap-3">
    <h2 class="judul">Galeri foto</h2>
    <p class="text-sm whitespace-nowrap text-mist">{photos.length} dari {MAX_PRODUCT_PHOTOS} foto</p>
  </div>
  <p class="mt-1 text-mist">Tampil di halaman detail setelah foto utama. Maksimal 5 MB per foto.</p>

  <ol class="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-[repeat(auto-fill,8.25rem)]">
    {#each photos as url, i (url)}
      <li>
        <img src={sizedImage(url, 330)} alt="Foto galeri {i + 1}" width="132" height="165" loading="lazy" class="aspect-4/5 w-full rounded-[0.875rem] bg-nila-100 object-cover" />
        <div class="flex items-center justify-between">
          <button type="button" class="geser" aria-label="Geser foto {i + 1} ke kiri" disabled={i === 0} onclick={() => (photos = movePhoto(photos, i, -1))}><svg viewBox="0 0 24 24" width="20" height="20" class="garis" aria-hidden="true"><path d="m14 6-6 6 6 6" /></svg></button>
          <button type="button" class="btn-hapus text-sm" aria-label="Hapus foto {i + 1}" onclick={() => (photos = photos.filter((u) => u !== url))}>Hapus</button>
          <button type="button" class="geser" aria-label="Geser foto {i + 1} ke kanan" disabled={i === photos.length - 1} onclick={() => (photos = movePhoto(photos, i, 1))}><svg viewBox="0 0 24 24" width="20" height="20" class="garis" aria-hidden="true"><path d="m10 6 6 6-6 6" /></svg></button>
        </div>
      </li>
    {/each}
    {#each pending as p (p.preview)}
      <li>
        <img src={p.preview} alt="" width="132" height="165" class={["aspect-4/5 w-full rounded-[0.875rem] bg-nila-100 object-cover transition-opacity", p.status !== "done" && "opacity-50"]} />
        <p class={["mt-2 mb-1.5 text-sm font-semibold tabular-nums", p.status === "done" ? "text-ok" : p.status === "waiting" && "text-mist"]}>{p.status === "done" ? "Selesai" : p.status === "waiting" ? "Menunggu" : uploadText(p.percent)}</p>
        <progress class="bar-unggah" max="100" value={p.status === "done" ? 100 : p.percent} aria-label="Unggahan {p.name}"></progress>
      </li>
    {/each}
    {#if photos.length + pending.length < MAX_PRODUCT_PHOTOS}
      <li>
        <label class="flex aspect-4/5 w-full flex-col items-center justify-center gap-2 rounded-[0.875rem] border border-dashed border-edge text-center text-sm font-semibold text-nila-700 transition-colors focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-nila-600 hover:border-nila-600 hover:bg-nila-50 has-disabled:opacity-60">
          <svg viewBox="0 0 24 24" width="24" height="24" class="garis" aria-hidden="true"><path d="M12 16V4M7 9l5-5 5 5M4 16v4h16v-4" /></svg>
          Tambah foto
          <input type="file" accept="image/*" multiple disabled={uploading} onchange={upload} class="sr-only" />
        </label>
      </li>
    {/if}
  </ol>
  <p class={["text-sm font-semibold", uploading ? "text-mist" : "text-ok", (uploading || finished) && "mt-3"]} role="status">
    {#if uploading}Mengunggah, {pending.filter((p) => p.status === "done").length} dari {pending.length} foto selesai…{:else if finished}✓ {finished} foto selesai diunggah{/if}
  </p>
  {#each [error, ...messages].filter(Boolean) as m (m)}<p class="field-error text-sm" role="alert">{m}</p>{/each}
</section>
