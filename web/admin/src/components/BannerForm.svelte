<script lang="ts">
  import { ApiError, BANNER_SLOTS, type Banner, type BannerField } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { revealError } from "../lib/revealError";
  import { emptyBanner, normalizeBanner, validateBanner, type BannerInput } from "../lib/bannerForm";
  import ImageField from "./ImageField.svelte";

  type Option = { id: number; name: string };
  let { banner, initialSlot = "", products }: { banner?: Banner; initialSlot?: string; products: Option[] } = $props();

  function initial(): BannerInput {
    if (!banner) return emptyBanner(initialSlot);
    const { id: _, product, ...rest } = banner;
    return { ...rest, productId: product?.id ?? null };
  }
  let b = $state<BannerInput>(initial());
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);
  let uploading = $state({ imageUrl: false, image2Url: false });

  const spec = $derived(BANNER_SLOTS.find((s) => s.slot === b.slot));
  const has = (k: BannerField) => !!spec && k in spec.fields;
  const texts = ["heading", "label", "title", "body", "imageAlt"] as const;
  const links = ["buttonLabel", "linkUrl", "button2Label", "link2Url"] as const;

  async function save(e: Event) {
    e.preventDefault();
    if (loading || uploading.imageUrl || uploading.image2Url) return;
    const body = normalizeBanner($state.snapshot(b));
    errors = validateBanner(body);
    message = "";
    if (Object.keys(errors).length) return revealError();
    loading = true;
    try {
      if (banner) await clientApi(`/api/admin/banners/${banner.id}`, { method: "PUT", body });
      else await clientApi("/api/admin/banners", { body });
      window.location.href = "/banners";
      return;
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Gagal menyimpan. Coba lagi nanti.";
    }
    loading = false;
    revealError();
  }
</script>

{#snippet text(k: (typeof texts)[number] | (typeof links)[number])}
  {#if spec && has(k)}
    <label class={["field-label", k === "body" || k === "heading" || k === "title" ? "md:col-span-2" : ""]}>
      <span>{spec.fields[k]}{#if spec.required.includes(k)}<span class="text-bad" aria-hidden="true"> *</span>{/if}</span>
      <input bind:value={b[k]} aria-invalid={!!errors[k]} placeholder={k.startsWith("link") ? "/products" : undefined} class="field" />
      {#if errors[k]}<span class="field-error block">{errors[k]}</span>{/if}
    </label>
  {/if}
{/snippet}

<form id="form-banner" class="kolom" novalidate onsubmit={save}>
  <div class="kolom-utama">
    <section class="panel isi">
      <h2 class="judul">Letak</h2>
      <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
        <label class="field-label">Letak
          <select bind:value={b.slot} aria-invalid={!!errors.slot} class="field">
            <option value="">Pilih letak</option>
            {#each BANNER_SLOTS as s (s.slot)}<option value={s.slot}>{s.name}</option>{/each}
          </select>
          {#if errors.slot}<span class="field-error block">{errors.slot}</span>{/if}
        </label>
        <label class="field-label">Urutan
          <input type="number" min="0" max="9999" bind:value={b.sortOrder} aria-invalid={!!errors.sortOrder} class="field" />
          <span class="bantuan">Angka kecil tampil lebih dulu.</span>
          {#if errors.sortOrder}<span class="field-error block">{errors.sortOrder}</span>{/if}
        </label>
      </div>
      {#if spec}<p class="mt-3.5 text-sm text-mist">{spec.place}. Store menampilkan {spec.show} banner aktif teratas.</p>{/if}
      <label class="mt-2 flex min-h-11 items-center gap-3"><input type="checkbox" bind:checked={b.isActive} class="centang" />Aktif</label>
    </section>

    {#if spec}
      <section class="panel isi">
        <h2 class="judul">Isi</h2>
        <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
          {#each texts as k (k)}{@render text(k)}{/each}
          {#if b.slot === "voucher" || b.slot === "discount" || b.slot === "announcement"}
            <p class="text-sm text-mist md:col-span-2">Banner hanya teks promosi. Samakan kode, nilai, dan syaratnya dengan <a href="/vouchers" class="link">voucher aktif</a>.</p>
          {/if}
        </div>
      </section>

      {#if has("productId") || has("linkUrl")}
        <section class="panel isi">
          <h2 class="judul">Tujuan</h2>
          <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
            {#if has("productId")}
              <label class="field-label md:col-span-2">{spec.fields.productId}
                <select bind:value={b.productId} class="field">
                  <option value={null}>Tanpa produk</option>
                  {#each products as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
                </select>
                <span class="bantuan">Bila dipilih, tautan mengarah ke produk ini dan harganya selalu mengikuti data produk.</span>
              </label>
            {/if}
            {#each links as k (k)}{@render text(k)}{/each}
          </div>
        </section>
      {/if}
    {/if}
    {#if message}<p class="alert-error" role="alert">{message}</p>{/if}
  </div>

  {#if spec && has("imageUrl")}
    <div class="kolom-samping max-xl:order-last">
      <ImageField label={spec.fields.imageUrl ?? ""} bind:url={b.imageUrl} bind:uploading={uploading.imageUrl} error={errors.imageUrl} />
      {#if has("image2Url")}<ImageField label={spec.fields.image2Url ?? ""} bind:url={b.image2Url} bind:uploading={uploading.image2Url} error={errors.image2Url} />{/if}
    </div>
  {/if}

  <button type="submit" disabled={loading || uploading.imageUrl || uploading.image2Url} class="btn-accent order-last w-full lg:hidden">{loading ? "Menyimpan…" : banner ? "Simpan perubahan" : "Buat banner"}</button>
</form>
