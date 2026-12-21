<script lang="ts">
  import { ApiError, type Category, type Page } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { slugify } from "../lib/slug";

  let { initial }: { initial: Category[] } = $props();

  let categories = $state<Category[]>(initial);
  let name = $state("");
  let slug = $state("");
  let slugEdited = $state(false);
  let editId = $state<number | null>(null);
  let editName = $state("");
  let editSlug = $state("");
  let message = $state("");
  let loading = $state(false);

  const messages: Record<string, string> = {
    slug_taken: "Slug sudah dipakai kategori lain.",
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
    if (await run(() => clientApi("/api/admin/categories", { body: { name: name.trim(), slug } }))) {
      name = slug = "";
      slugEdited = false;
    }
  }

  const startEdit = (c: Category) => {
    editId = c.id;
    editName = c.name;
    editSlug = c.slug;
  };

  async function save(c: Category) {
    if (await run(() => clientApi(`/api/admin/categories/${c.id}`, { method: "PUT", body: { name: editName.trim(), slug: editSlug } }))) editId = null;
  }

  const remove = (c: Category) => confirm(`Hapus kategori "${c.name}"?`) && run(() => clientApi(`/api/admin/categories/${c.id}`, { method: "DELETE" }));
</script>

<div class="max-w-2xl space-y-6">
  <form class="flex flex-wrap items-end gap-3 rounded border border-slate-200 bg-white p-4" onsubmit={add}>
    <label class="text-sm">Nama
      <input bind:value={name} oninput={() => { if (!slugEdited) slug = slugify(name); }} required class="mt-1 block w-48 rounded border border-slate-300 px-2 py-2" />
    </label>
    <label class="text-sm">Slug
      <input bind:value={slug} oninput={() => (slugEdited = true)} required class="mt-1 block w-48 rounded border border-slate-300 px-2 py-2 font-mono" />
    </label>
    <button type="submit" disabled={loading} class="rounded bg-slate-900 px-4 py-2 text-sm text-white disabled:opacity-50">Tambah</button>
  </form>

  {#if message}<p class="text-sm text-red-600" role="alert">{message}</p>{/if}

  {#if categories.length === 0}
    <p class="text-sm text-slate-500">Belum ada kategori.</p>
  {:else}
    <table class="w-full rounded border border-slate-200 bg-white text-left text-sm">
      <thead class="border-b text-slate-500"><tr><th class="p-2">Nama</th><th>Slug</th><th></th></tr></thead>
      <tbody>
        {#each categories as c (c.id)}
          <tr class="border-b last:border-0">
            {#if editId === c.id}
              <td class="p-2"><input bind:value={editName} aria-label="Nama" class="w-full rounded border border-slate-300 px-2 py-1" /></td>
              <td><input bind:value={editSlug} aria-label="Slug" class="w-full rounded border border-slate-300 px-2 py-1 font-mono" /></td>
              <td class="space-x-2 whitespace-nowrap p-2 text-right">
                <button type="button" disabled={loading} onclick={() => save(c)} class="underline">Simpan</button>
                <button type="button" onclick={() => (editId = null)} class="underline">Batal</button>
              </td>
            {:else}
              <td class="p-2">{c.name}</td>
              <td class="font-mono">{c.slug}</td>
              <td class="space-x-2 whitespace-nowrap p-2 text-right">
                <button type="button" onclick={() => startEdit(c)} class="underline">Ubah</button>
                <button type="button" disabled={loading} onclick={() => remove(c)} class="text-red-600 underline">Hapus</button>
              </td>
            {/if}
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
