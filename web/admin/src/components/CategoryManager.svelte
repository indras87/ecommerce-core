<script lang="ts">
  import { ApiError, parseSizeGuide, type Category, type Page } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { confirmDialog } from "../lib/confirm";
  import { slugify } from "../lib/slug";

  let { initial }: { initial: Category[] } = $props();

  let categories = $state<Category[]>(initial);
  let name = $state("");
  let guide = $state("");
  let editGuide = $state("");
  let slug = $state("");
  let slugEdited = $state(false);
  let editId = $state<number | null>(null);
  let editName = $state("");
  let editSlug = $state("");
  let message = $state("");
  let loading = $state(false);

  const messages: Record<string, string> = {
    slug_taken: "Slug sudah dipakai kategori lain.",
    validation_error: "Periksa isian. Panduan ukuran: baris judul lalu 1–30 baris, 2–8 kolom sama banyak.",
    category_in_use: "Kategori masih dipakai produk, pindahkan produknya dulu.",
  };

  async function run(fn: () => Promise<unknown>): Promise<boolean> {
    loading = true;
    message = "";
    try {
      await fn();
      categories = (await clientApi<Page<Category>>("/api/categories")).items;
      return true;
    } catch (e) {
      message = e instanceof ApiError ? (messages[e.code] ?? e.message) : "Gagal memproses. Coba lagi nanti.";
      return false;
    } finally {
      loading = false;
    }
  }

  async function add(e: Event) {
    e.preventDefault();
    if (await run(() => clientApi("/api/admin/categories", { body: { name: name.trim(), slug, sizeGuide: guide } }))) {
      name = slug = guide = "";
      slugEdited = false;
    }
  }

  const startEdit = (c: Category) => {
    editId = c.id;
    editName = c.name;
    editSlug = c.slug;
    editGuide = c.sizeGuide ?? "";
  };

  async function save(c: Category) {
    if (await run(() => clientApi(`/api/admin/categories/${c.id}`, { method: "PUT", body: { name: editName.trim(), slug: editSlug, sizeGuide: editGuide } }))) editId = null;
  }

  const remove = async (c: Category) =>
    (await confirmDialog({ title: `Hapus kategori ${c.name}?`, text: "Kategori yang masih punya produk tidak bisa dihapus." })) &&
    run(() => clientApi(`/api/admin/categories/${c.id}`, { method: "DELETE" }));
</script>

{#snippet guideField(value: string, set: (v: string) => void)}
  <label class="field-label">Panduan ukuran (opsional)
    <textarea rows="5" maxlength="2000" {value} oninput={(e) => set(e.currentTarget.value)} placeholder={"Ukuran;Dada;Panjang\nM;100;68"} class="field"></textarea>
    <span class="bantuan">Salin dari Excel: satu baris per ukuran, baris pertama judul.</span>
  </label>
  {@const preview = parseSizeGuide(value)}
  {#if preview}<p class="muted text-sm">{preview.rows.length} ukuran, kolom: {preview.head.join(", ")}</p>{/if}
{/snippet}

<div class="grid items-start gap-3 lg:grid-cols-[minmax(0,1fr)_22rem] lg:gap-5">
  <form class="kaca isi space-y-4 lg:order-2" onsubmit={add}>
    <h2 class="judul">Tambah kategori</h2>
    <label class="field-label">Nama
      <input bind:value={name} oninput={() => { if (!slugEdited) slug = slugify(name); }} required class="field" />
    </label>
    <label class="field-label">Slug
      <input bind:value={slug} oninput={() => (slugEdited = true)} required class="field" />
      <span class="bantuan">Terisi sendiri dari nama dan bisa diubah.</span>
    </label>
    {@render guideField(guide, (v) => (guide = v))}
    <button type="submit" disabled={loading} class="btn-accent w-full">Tambah</button>
  </form>

  <section class="panel isi">
    <h2 class="judul mb-3 md:mb-4">Semua kategori</h2>
    {#if message}<p class="alert-error mb-3" role="alert">{message}</p>{/if}
    {#if categories.length === 0}
      <p class="muted">Belum ada kategori.</p>
    {:else}
      <table class="table-clean">
        <thead><tr><th>Nama</th><th>Slug</th><th><span class="sr-only">Tindakan</span></th></tr></thead>
        <tbody>
          {#each categories as c (c.id)}
            <tr>
              {#if editId === c.id}
                <td class="penuh"><input bind:value={editName} aria-label="Nama" class="field w-full" /></td>
                <td class="penuh"><input bind:value={editSlug} aria-label="Slug" class="field w-full" /></td>
                <td class="penuh">
                  <div class="flex justify-end gap-4">
                    <button type="button" disabled={loading} onclick={() => save(c)} class="btn-ubah">Simpan</button>
                    <button type="button" onclick={() => (editId = null)} class="btn-ubah text-mist">Batal</button>
                  </div>
                </td>
                <td class="penuh">{@render guideField(editGuide, (v) => (editGuide = v))}</td>
              {:else}
                <td class="kiri font-semibold">{c.name}</td>
                <td class="kiri text-mist max-md:text-sm">{c.slug}</td>
                <td class="kanan row-span-2">
                  <div class="flex justify-end gap-4">
                    <button type="button" onclick={() => startEdit(c)} class="btn-ubah">Ubah <span class="sr-only">{c.name}</span></button>
                    <button type="button" disabled={loading} onclick={() => remove(c)} class="btn-hapus">Hapus <span class="sr-only">{c.name}</span></button>
                  </div>
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </section>
</div>
