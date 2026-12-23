<script lang="ts">
  import { MAX_PRODUCT_PHOTOS, uploadToCloudinary } from "@core/shared";
  import { movePhoto } from "../lib/variantMatrix";

  let { photos = $bindable([]), uploading = $bindable(false), error = "" }: { photos?: string[]; uploading?: boolean; error?: string } = $props();
  let progress = $state("");
  let messages = $state<string[]>([]);

  async function upload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const picked = [...(input.files ?? [])];
    input.value = "";
    const files = picked.slice(0, MAX_PRODUCT_PHOTOS - photos.length);
    if (picked.length === 0) return;
    messages = picked.length > files.length ? [`${picked.length - files.length} foto tidak diunggah karena batasnya ${MAX_PRODUCT_PHOTOS}.`] : [];
    uploading = true;
    for (const [i, file] of files.entries()) {
      progress = `Mengunggah ${i + 1} dari ${files.length}…`;
      try {
        const url = await uploadToCloudinary(file, {
          cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
          uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
        });
        photos = [...photos, url];
      } catch (err) {
        messages = [...messages, `${file.name}: ${err instanceof Error ? err.message : "Gagal mengunggah gambar"}`];
      }
    }
    progress = "";
    uploading = false;
  }
</script>

<section class="panel space-y-4 p-6">
  <div class="flex flex-wrap items-baseline justify-between gap-2">
    <h2 class="text-lg font-bold">Galeri foto</h2>
    <p class="text-sm text-mist">{photos.length} dari {MAX_PRODUCT_PHOTOS} foto</p>
  </div>
  <p class="text-sm text-mist">Foto tambahan di halaman detail produk, tampil setelah foto utama per warna. Bisa pilih beberapa file sekaligus, maksimal 5 MB per foto.</p>

  {#if photos.length}
    <ol class="flex flex-wrap gap-4">
      {#each photos as url, i (url)}
        <li class="w-32 text-sm">
          <img src={url} alt="Foto galeri {i + 1}" width="128" height="160" loading="lazy" class="h-40 w-32 rounded bg-nila-50 object-cover" />
          <div class="mt-1 flex items-center justify-between">
            <button type="button" class="tap px-2 py-1 text-lg disabled:opacity-30" aria-label="Geser foto {i + 1} ke kiri" disabled={i === 0} onclick={() => (photos = movePhoto(photos, i, -1))}>←</button>
            <button type="button" class="tap link text-bad" aria-label="Hapus foto {i + 1}" onclick={() => (photos = photos.filter((u) => u !== url))}>Hapus</button>
            <button type="button" class="tap px-2 py-1 text-lg disabled:opacity-30" aria-label="Geser foto {i + 1} ke kanan" disabled={i === photos.length - 1} onclick={() => (photos = movePhoto(photos, i, 1))}>→</button>
          </div>
        </li>
      {/each}
    </ol>
  {/if}

  {#if photos.length < MAX_PRODUCT_PHOTOS}
    <label class="block text-sm font-medium">Tambah foto
      <input type="file" accept="image/*" multiple disabled={uploading} onchange={upload} class="mt-1 block w-full text-xs font-normal" />
    </label>
  {/if}
  {#if progress}<p class="text-sm text-mist" role="status">{progress}</p>{/if}
  {#each [error, ...messages].filter(Boolean) as m (m)}<p class="field-error" role="alert">{m}</p>{/each}
</section>
