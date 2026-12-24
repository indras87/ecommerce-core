<script lang="ts">
  import { ApiError, COLORS, colorLabel, formatRupiah, fromWibInput, salePrice, toWibInput, SIZES, sizedImage, uploadToCloudinary, type Category, type ProductDetail } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { confirmDialog } from "../lib/confirm";
  import { revealError } from "../lib/revealError";
  import { slugify } from "../lib/slug";
  import PhotoList from "./PhotoList.svelte";
  import UploadBar from "./UploadBar.svelte";
  import { applySamePrice, buildMatrix, validateProduct, type VariantRow } from "../lib/variantMatrix";

  let { categories, product }: { categories: Category[]; product?: ProductDetail } = $props();

  const original = (product?.variants ?? []).map((v) => ({ ...v }));
  let name = $state(product?.name ?? "");
  let shortDescription = $state(product?.shortDescription ?? "");
  let description = $state(product?.description ?? "");
  let categorySlug = $state(product?.categorySlug ?? "");
  let weightGrams = $state(product?.weightGrams ?? 200);
  let images = $state<Record<string, string>>({ ...(product?.images ?? {}) });
  let sizes = $state<string[]>([...new Set(original.map((v) => v.size))]);
  let colors = $state<string[]>([...new Set(original.map((v) => v.color))]);
  let rows = $state<VariantRow[]>(original.map((v) => ({ ...v })));
  let photos = $state<string[]>([...(product?.photos ?? [])]);
  let photosUploading = $state(false);
  let samePrice = $state(0);
  // Promo hanya dikirim bila bagian ini disentuh; persen kosong = hapus promo.
  let salePercent = $state<number | null>(product?.sale?.percent ?? null);
  let saleStart = $state(product?.sale ? toWibInput(product.sale.startsAt) : "");
  let saleEnd = $state(product?.sale ? toWibInput(product.sale.endsAt) : "");
  let saleTouched = $state(false);
  /** Persen unggahan tiap warna; kuncinya hanya ada selama mengunggah. */
  let progress = $state<Record<string, number>>({});
  let uploaded = $state<Record<string, boolean>>({});
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);

  const busy = $derived(photosUploading || Object.keys(progress).length > 0);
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
    progress[color] = 0;
    uploaded[color] = false;
    delete errors[`image:${color}`];
    try {
      images[color] = await uploadToCloudinary(file, {
        cloudName: import.meta.env.PUBLIC_CLOUDINARY_CLOUD_NAME,
        uploadPreset: import.meta.env.PUBLIC_CLOUDINARY_UPLOAD_PRESET,
        apiHost: import.meta.env.PUBLIC_CLOUDINARY_API_HOST,
        onProgress: (p) => (progress[color] = p),
      });
      uploaded[color] = true;
    } catch (err) {
      errors[`image:${color}`] = err instanceof Error ? err.message : "Gagal mengunggah gambar";
    }
    delete progress[color];
  }

  async function removeVariant(r: VariantRow) {
    if (r.id === undefined || !(await confirmDialog({ title: "Hapus varian ini?", text: `${r.sku} tidak bisa dibeli lagi.` }))) return;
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
    if (loading) return;
    if (busy) {
      message = "Tunggu sampai unggahan foto selesai.";
      return revealError();
    }
    const used = new Set(rows.map((r) => r.color));
    const data = {
      name: name.trim(),
      shortDescription: shortDescription.trim(),
      description: description.trim(),
      categorySlug,
      weightGrams,
      images: Object.fromEntries(Object.entries(images).filter(([c, u]) => used.has(c) && u)),
      photos: $state.snapshot(photos),
      ...(saleTouched ? { sale: salePercent ? { percent: salePercent, startsAt: fromWibInput(saleStart), endsAt: fromWibInput(saleEnd) } : null } : {}),
    };
    errors = validateProduct({ ...data, variants: rows });
    if (saleTouched && salePercent && !(salePercent >= 1 && salePercent <= 90 && saleStart && saleEnd > saleStart)) errors.sale = "Isi persen 1–90, mulai, dan selesai sesudah mulai.";
    message = "";
    if (Object.keys(errors).length) return revealError();
    loading = true;
    try {
      if (!product) {
        await clientApi("/api/admin/products", { body: { ...data, variants: rows.map(({ sku, size, color, price, stock }) => ({ sku, size, color, price, stock })) } });
      } else {
        await clientApi(`/api/admin/products/${product.id}`, { method: "PUT", body: data });
        for (const r of rows) {
          const old = original.find((o) => o.id === r.id);
          if (r.id !== undefined) {
            if (!old || (old.sku === r.sku && old.price === r.price)) continue;
            await clientApi(`/api/admin/variants/${r.id}`, { method: "PUT", body: { sku: r.sku, price: r.price } });
            Object.assign(old, { sku: r.sku, price: r.price });
          } else {
            // Dicatat sebagai tersimpan, supaya simpan ulang setelah gagal di tengah tidak mengirimnya dua kali.
            const saved = await clientApi<ProductDetail["variants"][number]>(`/api/admin/products/${product.id}/variants`, { body: { sku: r.sku, size: r.size, color: r.color, price: r.price, stock: r.stock } });
            r.id = saved.id;
            original.push({ ...saved });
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
    revealError();
  }
  const fe = (k: string) => errors[k];
  const SWATCH: Record<string, string> = {
    blue: "#2f5fb3", green: "#3b7d4f", red: "#c0392b", yellow: "#f2c230", purple: "#7a4fa3", orange: "#e07b2a",
    pink: "#e58fa9", brown: "#7a5236", gray: "#8a8d93", black: "#1c1c1e", white: "#fefefe",
  };
</script>

<form id="form-produk" class="kolom" onsubmit={save}>
  <section class="panel isi">
    <h2 class="judul">Informasi produk</h2>
    <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
      <label class="field-label md:col-span-2">Nama<input bind:value={name} class="field" />{#if fe("name")}<span class="field-error block">{fe("name")}</span>{/if}</label>
      <label class="field-label">Deskripsi singkat (maks 60)<input bind:value={shortDescription} class="field" />{#if fe("shortDescription")}<span class="field-error block">{fe("shortDescription")}</span>{/if}</label>
      <label class="field-label">Kategori
        <select bind:value={categorySlug} class="field">
          <option value="">Pilih kategori</option>
          {#each categories as c (c.id)}<option value={c.slug}>{c.name}</option>{/each}
        </select>
        {#if fe("categorySlug")}<span class="field-error block">{fe("categorySlug")}</span>{/if}
      </label>
      <label class="field-label md:col-span-2">Deskripsi<textarea rows="4" bind:value={description} class="field"></textarea>{#if fe("description")}<span class="field-error block">{fe("description")}</span>{/if}</label>
      <label class="field-label">Berat (gram)<input type="number" min="1" max="100000" bind:value={weightGrams} class="field" />{#if fe("weightGrams")}<span class="field-error block">{fe("weightGrams")}</span>{/if}</label>
    </div>
  </section>

  <section class="panel isi" oninput={() => (saleTouched = true)}>
    <h2 class="judul">Promo</h2>
    <div class="mt-4 grid gap-4 md:grid-cols-3">
      <label class="field-label">Potongan (persen)<input type="number" min="1" max="90" bind:value={salePercent} placeholder="Kosong = tanpa promo" class="field" /></label>
      <label class="field-label">Mulai (WIB)<input type="datetime-local" bind:value={saleStart} class="field" /></label>
      <label class="field-label">Selesai (WIB)<input type="datetime-local" bind:value={saleEnd} class="field" /></label>
    </div>
    {#if salePercent && rows.length}<p class="mt-2 text-sm text-mist">Contoh: {formatRupiah(rows[0].price)} menjadi {formatRupiah(salePrice(rows[0].price, salePercent))}.</p>{/if}
    {#if fe("sale")}<p class="field-error">{fe("sale")}</p>{/if}
  </section>

  <section class="kaca isi">
    <h2 class="judul">Ukuran dan warna</h2>
    <fieldset class="mt-3.5">
      <legend class="text-sm font-semibold">Ukuran</legend>
      <div class="mt-2.5 flex flex-wrap gap-2">
        {#each SIZES as s (s)}
          <label class="pil pilihan"><input type="checkbox" class="sr-only" checked={sizes.includes(s)} disabled={locked("size", s)} onchange={(e) => toggle("size", s, e.currentTarget.checked)} />{s.toUpperCase()}</label>
        {/each}
      </div>
    </fieldset>
    <fieldset class="mt-5">
      <legend class="text-sm font-semibold">Warna</legend>
      <div class="mt-2.5 flex flex-wrap gap-2">
        {#each COLORS as c (c)}
          <label class="pil pilihan"><input type="checkbox" class="sr-only" checked={colors.includes(c)} disabled={locked("color", c)} onchange={(e) => toggle("color", c, e.currentTarget.checked)} /><span class="size-4 rounded-full border border-edge" style="background:{SWATCH[c]}"></span>{colorLabel(c)}</label>
        {/each}
      </div>
    </fieldset>
    {#if editing}<p class="muted mt-4 text-sm">Ukuran atau warna yang dipakai varian tersimpan terkunci. Hapus variannya dulu untuk melepasnya.</p>{/if}
  </section>

  <PhotoList bind:photos bind:uploading={photosUploading} error={fe("photos")} />

  {#if colors.length}
    <section class="panel isi">
      <h2 class="judul">Foto utama per warna</h2>
      <p class="mt-1 text-mist">Dipakai di daftar produk, keranjang, dan pesanan.</p>
      {#if fe("images")}<p class="field-error text-sm" role="alert">{fe("images")}</p>{/if}
      <div class="mt-4 grid grid-cols-2 gap-4">
        {#each COLORS.filter((c) => colors.includes(c)) as c (c)}
          <div>
            <p class="mb-2 text-sm font-semibold">{colorLabel(c)}</p>
            {#if images[c]}<img src={sizedImage(images[c], 400)} alt="Foto {colorLabel(c)}" width="168" height="168" class="aspect-square w-full rounded-[0.875rem] bg-nila-100 object-cover" />{:else}<div class="aspect-square w-full rounded-[0.875rem] bg-nila-100"></div>{/if}
            <label class="btn-ghost mt-2.5 min-h-11 w-full px-3 text-sm focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-nila-600 has-disabled:opacity-60">{c in progress ? "Mengunggah…" : images[c] ? "Ganti foto" : "Unggah foto"} <span class="sr-only">{colorLabel(c)}</span>
              <input type="file" accept="image/*" disabled={c in progress} onchange={(e) => upload(c, e)} class="sr-only" />
            </label>
            <UploadBar percent={progress[c]} done={uploaded[c]} label="foto {colorLabel(c)}" />
            {#if fe(`image:${c}`)}<p class="field-error">{fe(`image:${c}`)}</p>{/if}
          </div>
        {/each}
      </div>
    </section>
  {/if}

  <section class="panel isi col-span-full">
    <h2 class="judul">Varian</h2>
    {#if fe("variants")}<p class="field-error text-sm" role="alert">{fe("variants")}</p>{/if}
    {#if rows.length === 0}
      <p class="mt-2 text-mist">Pilih ukuran dan warna untuk membuat daftar varian.</p>
    {:else}
      <div class="mt-4 mb-4 flex flex-wrap items-end gap-3">
        <!-- Hanya kolom bantu: nilai awal 0 harus lolos, kalau tidak browser menahan tombol simpan. -->
        <label class="field-label max-md:w-full">Harga sama untuk semua<input type="number" min="0" bind:value={samePrice} class="field md:w-50" /></label>
        <button type="button" onclick={() => (rows = applySamePrice(rows, samePrice))} class="btn-ghost max-md:w-full">Isi ke semua varian</button>
      </div>
      <table class="table-clean">
        <thead><tr><th>Varian</th><th>SKU</th><th>Harga</th><th class="text-right">Stok</th><th><span class="sr-only">Tindakan</span></th></tr></thead>
        <tbody>
          {#each rows as r (r.size + "/" + r.color)}
            {@const k = `variant:${r.size}:${r.color}:`}
            {@const nama = `${r.size.toUpperCase()}, ${colorLabel(r.color)}`}
            <tr>
              <td class="kiri font-semibold whitespace-nowrap">{nama}</td>
              <td class="penuh md:w-1/2"><input bind:value={r.sku} aria-label="SKU {nama}" class="field w-full" />{#if fe(k + "sku")}<p class="field-error text-left">{fe(k + "sku")}</p>{/if}</td>
              <td class="kiri"><input type="number" min="1" bind:value={r.price} aria-label="Harga {nama}" class="field w-full md:w-36" />{#if fe(k + "price")}<p class="field-error">{fe(k + "price")}</p>{/if}</td>
              <td class="kanan text-right tabular-nums">
                {#if r.id !== undefined}
                  <span class="md:hidden">Stok </span>{r.stock}
                {:else}
                  <input type="number" min="0" bind:value={r.stock} aria-label="Stok {nama}" class="field w-24" />{#if fe(k + "stock")}<p class="field-error">{fe(k + "stock")}</p>{/if}
                {/if}
              </td>
              <td class="kanan text-right">{#if r.id !== undefined}<button type="button" onclick={() => removeVariant(r)} class="btn-hapus">Hapus <span class="sr-only">{nama}</span></button>{/if}</td>
            </tr>
          {/each}
        </tbody>
      </table>
      {#if editing}<p class="mt-3 text-sm text-mist">Stok varian tersimpan diubah di halaman Stok.</p>{/if}
    {/if}
  </section>

  {#if message}<p class="alert-error col-span-full" role="alert">{message}</p>{/if}
  <button type="submit" disabled={loading || busy} class="btn-accent col-span-full w-full lg:hidden">{loading ? "Menyimpan…" : editing ? "Simpan perubahan" : "Buat produk"}</button>
</form>
