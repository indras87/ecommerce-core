# T56: Store: detail produk dengan pilihan varian

**Fase:** 15 | **Bergantung pada:** T55 | **Perkiraan:** 75 menit

## Tujuan
Halaman detail produk dengan pemilih ukuran dan warna, harga dan stok varian terpilih, dan varian habis dinonaktifkan.

## File
- Buat: `web/store/src/pages/products/[id].astro`
- Buat: `web/store/src/components/VariantPicker.svelte`
- Buat: `web/store/src/lib/variants.ts`
- Buat: `web/store/src/lib/variants.test.ts`
- Ubah: -

## Langkah
1. `lib/variants.ts` (murni): `sizesOf(variants)`, `colorsOf(variants)`, `findVariant(variants, size, color)`, `isSoldOut(variant)`, `priceLabel(variants, selected?)` (tanpa pilihan: rentang harga; ada pilihan: harga varian). Tulis `variants.test.ts` untuk fungsi-fungsi ini termasuk kombinasi yang tidak ada.
2. `[id].astro`: ambil `GET /api/products/{id}` di server; 404 → `Astro.response.status = 404` dengan pesan "Produk tidak ditemukan". Tampilkan gambar (berganti sesuai warna terpilih dari `images[color]`), nama, deskripsi, lalu `VariantPicker` dengan prop `product` (`client:load`).
3. `VariantPicker.svelte` (runes): tombol ukuran dan warna; kombinasi yang tidak ada atau stok 0 dinonaktifkan dan diberi label "Habis"; setelah dipilih tampilkan harga dan "Stok: N" (peringatan "Tinggal N" jika <= 5); input jumlah (1 sampai `min(stok, 20)`); tombol "Tambah ke keranjang" memanggil `addToCart` dengan data varian (nama produk, sku, ukuran, warna, gambar, harga) dan menampilkan konfirmasi singkat.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store test` → lulus
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: produk seed berharga beda → pilih XL menampilkan harga lebih tinggi; varian stok 0 tidak bisa dipilih

## Selesai jika
- [ ] Detail produk bekerja dengan harga dan stok per varian
- [ ] Varian habis dinonaktifkan
- [ ] Commit: `feat(store): tambah detail produk dengan pemilih varian`

## Jebakan umum
- Jangan menghitung harga dari satu varian lalu memakainya untuk semua; selalu dari varian terpilih.
- Pastikan `images[color]` bisa hilang; sediakan gambar cadangan.
