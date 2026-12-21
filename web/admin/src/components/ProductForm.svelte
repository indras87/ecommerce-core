<script lang="ts">
  import { ApiError, COLORS, SIZES, uploadToCloudinary, type Category, type ProductDetail } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { slugify } from "../lib/slug";
  import { applySamePrice, buildMatrix, validateProduct, type VariantRow } from "../lib/variantMatrix";

  let { categories, product }: { categories: Category[]; product?: ProductDetail } = $props();

  const original = product?.variants ?? [];
  let name = $state(product?.name ?? "");
  let shortDescription = $state(product?.shortDescription ?? "");
  let description = $state(product?.description ?? "");
  let categorySlug = $state(product?.categorySlug ?? "");
  let weightGrams = $state(product?.weightGrams ?? 200);
  let images = $state<Record<string, string>>({ ...(product?.images ?? {}) });
  let sizes = $state<string[]>([...new Set(original.map((v) => v.size))]);
  let colors = $state<string[]>([...new Set(original.map((v) => v.color))]);
  let rows = $state<VariantRow[]>(original.map((v) => ({ ...v })));
  let samePrice = $state(0);
  let uploading = $state<Record<string, boolean>>({});
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);

  const editing = !!product;
  const skuPrefix = () => slugify(name).toUpperCase().slice(0, 16) || "SKU";
  // Ukuran atau warna yang sudah dipakai varian tersimpan tidak bisa dilepas; hapus variannya dulu.
  const locked = (kind: "size" | "color", v: string) => rows.some((r) => r.id !== undefined && r[kind] === v);

  function toggle(kind: "size" | "color", v: string, on: boolean) {
    const list = kind === "size" ? sizes : colors;
    const next = on ? [...list, v] : list.filter((x) => x !== v);
    if (kind === "size") sizes = next;
    else colors = next;
    rows = buildMatrix(
      SIZES.filter((s) => sizes.includes(s)),
      COLORS.filter((c) => colors.includes(c)),
      rows,
      skuPrefix(),
    );
  }

  async function upload(color: string, e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (!file) return;
    uploading[color] = true;
    delete errors[`image:${color}`];
    try {
      images[color] = await uploadToCloudinary(file, {
        cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
        uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
      });
    } catch (err) {
      errors[`image:${color}`] = err instanceof Error ? err.message : "Gagal mengunggah gambar";
    }
    uploading[color] = false;
  }

  async function removeVariant(r: VariantRow) {
    if (r.id === undefined || !confirm(`Hapus varian ${r.sku}?`)) return;
    try {
      await clientApi(`/api/admin/variants/${r.id}`, { method: "DELETE" });
      rows = rows.filter((x) => x !== r);
      sizes = [...new Set(rows.map((x) => x.size))];
      colors = [...new Set(rows.map((x) => x.color))];
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Gagal menghapus varian.";
    }
  }

  const apiMessages: Record<string, [string, string]> = {
    sku_taken: ["variants", "SKU sudah dipakai varian lain."],
    variant_exists: ["variants", "Kombinasi ukuran dan warna sudah ada."],
    image_required: ["images", "Setiap warna yang dipakai varian harus punya gambar."],
  };

  async function save(e: Event) {
    e.preventDefault();
    if (loading || Object.values(uploading).some(Boolean)) return;
    const used = new Set(rows.map((r) => r.color));
    const data = {
      name: name.trim(),
      shortDescription: shortDescription.trim(),
      description: description.trim(),
      categorySlug,
      weightGrams,
      images: Object.fromEntries(Object.entries(images).filter(([c, u]) => used.has(c) && u)),
    };
    errors = validateProduct({ ...data, variants: rows });
    message = "";
    if (Object.keys(errors).length) return;
    loading = true;
    try {
      if (!product) {
        await clientApi("/api/admin/products", { body: { ...data, variants: rows.map(({ sku, size, color, price, stock }) => ({ sku, size, color, price, stock })) } });
      } else {
        await clientApi(`/api/admin/products/${product.id}`, { method: "PUT", body: data });
        for (const r of rows) {
          const old = original.find((o) => o.id === r.id);
          if (r.id !== undefined) {
            if (old && (old.sku !== r.sku || old.price !== r.price)) await clientApi(`/api/admin/variants/${r.id}`, { method: "PUT", body: { sku: r.sku, price: r.price } });
          } else {
            await clientApi(`/api/admin/products/${product.id}/variants`, { body: { sku: r.sku, size: r.size, color: r.color, price: r.price, stock: r.stock } });
          }
        }
      }
      window.location.href = "/products";
      return;
    } catch (err) {
      if (err instanceof ApiError && apiMessages[err.code]) {
        const [field, text] = apiMessages[err.code];
        errors[field] = text;
      } else {
        message = err instanceof ApiError ? err.message : "Gagal menyimpan. Coba lagi nanti.";
      }
      if (editing) message ||= "Sebagian perubahan mungkin sudah tersimpan; muat ulang halaman untuk melihat kondisi terbaru.";
    }
    loading = false;
  }

  const field = "mt-1 block w-full rounded border border-slate-300 px-2 py-2 text-sm";
  const fe = (k: string) => errors[k];
</script>

<form class="max-w-4xl space-y-8" onsubmit={save}>
  <section class="grid gap-4 sm:grid-cols-2">
    <label class="text-sm sm:col-span-2">Nama<input bind:value={name} class={field} />{#if fe("name")}<span class="text-xs text-red-600">{fe("name")}</span>{/if}</label>
    <label class="text-sm">Deskripsi singkat (maks 60)<input bind:value={shortDescription} class={field} />{#if fe("shortDescription")}<span class="text-xs text-red-600">{fe("shortDescription")}</span>{/if}</label>
    <label class="text-sm">Kategori
      <select bind:value={categorySlug} class={field}>
        <option value="">Pilih kategori</option>
        {#each categories as c (c.id)}<option value={c.slug}>{c.name}</option>{/each}
      </select>
      {#if fe("categorySlug")}<span class="text-xs text-red-600">{fe("categorySlug")}</span>{/if}
    </label>
    <label class="text-sm sm:col-span-2">Deskripsi<textarea rows="5" bind:value={description} class={field}></textarea>{#if fe("description")}<span class="text-xs text-red-600">{fe("description")}</span>{/if}</label>
    <label class="text-sm">Berat (gram)<input type="number" min="1" max="100000" bind:value={weightGrams} class={field} />{#if fe("weightGrams")}<span class="text-xs text-red-600">{fe("weightGrams")}</span>{/if}</label>
  </section>

  <section class="space-y-3">
    <h2 class="font-medium">Ukuran dan warna</h2>
    <div class="flex flex-wrap gap-3 text-sm">
      {#each SIZES as s (s)}
        <label class="flex items-center gap-1"><input type="checkbox" checked={sizes.includes(s)} disabled={locked("size", s)} onchange={(e) => toggle("size", s, e.currentTarget.checked)} />{s.toUpperCase()}</label>
      {/each}
    </div>
    <div class="flex flex-wrap gap-3 text-sm">
      {#each COLORS as c (c)}
        <label class="flex items-center gap-1 capitalize"><input type="checkbox" checked={colors.includes(c)} disabled={locked("color", c)} onchange={(e) => toggle("color", c, e.currentTarget.checked)} />{c}</label>
      {/each}
    </div>
    {#if editing}<p class="text-xs text-slate-500">Ukuran atau warna yang dipakai varian tersimpan terkunci. Hapus variannya dulu untuk melepasnya.</p>{/if}
  </section>

  {#if colors.length}
    <section class="space-y-3">
      <h2 class="font-medium">Gambar per warna</h2>
      {#if fe("images")}<p class="text-xs text-red-600">{fe("images")}</p>{/if}
      <div class="flex flex-wrap gap-4">
        {#each COLORS.filter((c) => colors.includes(c)) as c (c)}
          <div class="w-36 text-sm">
            <p class="mb-1 capitalize">{c}</p>
            {#if images[c]}<img src={images[c]} alt="Gambar {c}" width="144" height="144" class="h-36 w-36 rounded object-cover" />{:else}<div class="h-36 w-36 rounded bg-slate-100"></div>{/if}
            <input type="file" accept="image/*" disabled={uploading[c]} onchange={(e) => upload(c, e)} class="mt-1 block w-full text-xs" />
            {#if uploading[c]}<p class="text-xs text-slate-500" role="status">Mengunggah…</p>{/if}
            {#if fe(`image:${c}`)}<p class="text-xs text-red-600">{fe(`image:${c}`)}</p>{/if}
          </div>
        {/each}
      </div>
    </section>
  {/if}

  <section class="space-y-3">
    <h2 class="font-medium">Varian</h2>
    {#if fe("variants")}<p class="text-xs text-red-600">{fe("variants")}</p>{/if}
    {#if rows.length === 0}
      <p class="text-sm text-slate-500">Pilih ukuran dan warna untuk membuat matriks varian.</p>
    {:else}
      <div class="flex flex-wrap items-end gap-2 text-sm">
        <label>Harga sama untuk semua<input type="number" min="1" bind:value={samePrice} class="mt-1 block w-40 rounded border border-slate-300 px-2 py-1" /></label>
        <button type="button" onclick={() => (rows = applySamePrice(rows, samePrice))} class="rounded border border-slate-900 px-3 py-1">Isi harga yang sama untuk semua varian</button>
      </div>
      <table class="w-full text-left text-sm">
        <thead class="border-b text-slate-500"><tr><th class="py-1">Varian</th><th>SKU</th><th>Harga</th><th>Stok</th><th></th></tr></thead>
        <tbody>
          {#each rows as r (r.size + "/" + r.color)}
            {@const k = `variant:${r.size}:${r.color}:`}
            <tr class="border-b align-top">
              <td class="py-1 capitalize">{r.size.toUpperCase()} · {r.color}</td>
              <td><input bind:value={r.sku} aria-label="SKU {r.size} {r.color}" class="w-44 rounded border border-slate-300 px-2 py-1 font-mono" />{#if fe(k + "sku")}<p class="text-xs text-red-600">{fe(k + "sku")}</p>{/if}</td>
              <td><input type="number" min="1" bind:value={r.price} aria-label="Harga {r.size} {r.color}" class="w-32 rounded border border-slate-300 px-2 py-1" />{#if fe(k + "price")}<p class="text-xs text-red-600">{fe(k + "price")}</p>{/if}</td>
              <td>
                {#if r.id !== undefined}
                  <span>{r.stock}</span> <span class="text-xs text-slate-500">(ubah di halaman Stok)</span>
                {:else}
                  <input type="number" min="0" bind:value={r.stock} aria-label="Stok {r.size} {r.color}" class="w-24 rounded border border-slate-300 px-2 py-1" />{#if fe(k + "stock")}<p class="text-xs text-red-600">{fe(k + "stock")}</p>{/if}
                {/if}
              </td>
              <td class="text-right">{#if r.id !== undefined}<button type="button" onclick={() => removeVariant(r)} class="text-red-600 underline">Hapus</button>{/if}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </section>

  <div>
    <button type="submit" disabled={loading || Object.values(uploading).some(Boolean)} class="rounded bg-slate-900 px-5 py-2 text-sm text-white disabled:cursor-not-allowed disabled:bg-slate-300">
      {loading ? "Menyimpan…" : editing ? "Simpan perubahan" : "Buat produk"}
    </button>
    <a href="/products" class="ml-3 text-sm underline">Batal</a>
    {#if message}<p class="mt-2 text-sm text-red-600" role="alert">{message}</p>{/if}
  </div>
</form>
