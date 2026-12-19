# T65: Admin: form produk dengan matriks varian dan upload gambar

**Fase:** 16 | **Bergantung pada:** T64 | **Perkiraan:** 90 menit

## Tujuan
Form tambah dan ubah produk: data dasar, gambar per warna (Cloudinary), matriks varian ukuran × warna (SKU, harga, stok awal) dengan tombol "isi harga yang sama untuk semua varian".

## File
- Buat: `web/admin/src/pages/products/new.astro`
- Buat: `web/admin/src/pages/products/[id]/edit.astro`
- Buat: `web/admin/src/components/ProductForm.svelte`
- Buat: `web/admin/src/lib/variantMatrix.ts`
- Buat: `web/admin/src/lib/variantMatrix.test.ts`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `lib/variantMatrix.ts` (murni): `buildMatrix(sizes, colors, existing, skuPrefix)` menghasilkan satu baris per kombinasi (mempertahankan baris yang sudah ada dan mengisi SKU default `PREFIX-SIZE-COLOR` huruf besar); `applySamePrice(rows, price)`; `validateProduct(input)` dengan aturan backend (nama 1–120, `shortDescription` 1–60, deskripsi 1–5000, berat 1–100000 gram, tiap warna terpakai punya gambar, harga 1–100000000, stok 0–100000, SKU `^[A-Za-z0-9._-]+$`). Tulis `variantMatrix.test.ts`.
3. `ProductForm.svelte` (`client:load`): bagian data dasar (kategori dari `GET /api/categories`); pilih ukuran dan warna (checkbox dari `SIZES`/`COLORS`); unggah gambar per warna terpilih (`uploadToCloudinary`); tabel matriks varian (SKU, harga, stok) dengan tombol "Isi harga yang sama untuk semua varian" (input harga + tombol). Mode tambah: `POST /api/admin/products` dengan semua varian. Mode ubah: `PUT /api/admin/products/{id}` untuk data dasar dan gambar; varian yang sudah ada hanya bisa diubah SKU/harga (`PUT /api/admin/variants/{id}`), stok diubah di halaman Stok, varian baru lewat `POST /api/admin/products/{id}/variants`, dan hapus varian lewat `DELETE /api/admin/variants/{id}`.
4. Halaman `new.astro` dan `[id]/edit.astro` (ambil detail dari `GET /api/admin/products/{id}`) memuat form. Tangani error API (`sku_taken`, `variant_exists`, `image_required`) dengan pesan Indonesia di dekat field terkait.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin test && pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses
- Manual: buat produk 2 ukuran × 2 warna dengan harga berbeda → muncul di store dengan rentang harga

## Selesai jika
- [ ] Form produk lengkap dengan matriks dan tombol harga sama
- [ ] Aturan validasi sama dengan backend
- [ ] Commit: `feat(admin): tambah form produk dengan matriks varian`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
- Jangan menaruh API secret Cloudinary di frontend; hanya `upload_preset` unsigned.
