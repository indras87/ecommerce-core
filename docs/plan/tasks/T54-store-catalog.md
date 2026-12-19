# T54: Store: beranda dan daftar produk

**Fase:** 15 | **Bergantung pada:** T53 | **Perkiraan:** 75 menit

## Tujuan
Beranda dan halaman daftar produk dengan filter kategori, pencarian, sort, pagination, dan rentang harga.

## File
- Buat: `web/store/src/components/ProductCard.astro`
- Buat: `web/store/src/components/Pagination.astro`
- Buat: `web/store/src/components/ProductFilters.astro`
- Buat: `web/store/src/pages/products/index.astro`
- Ubah: `web/store/src/pages/index.astro`

## Langkah
1. `index.astro`: ambil `GET /api/products?limit=8&sort=newest` dan `GET /api/categories` di server; tampilkan hero, daftar kategori (link `/products?category=<slug>`), grid produk terbaru.
2. `ProductCard.astro`: gambar (gambar warna pertama dari `images`), nama, `shortDescription`, `formatPriceRange(minPrice, maxPrice)` (satu harga jika sama, "Rp X – Rp Y" jika beda), link ke `/products/{id}`.
3. `products/index.astro`: baca query `category`, `search`, `sort`, `page` (limit 12, `offset = (page-1)*12`); `ProductFilters.astro` berupa `<form method="get">` (select kategori, input cari, select sort: Terbaru, Terlama, Harga terendah, Harga tertinggi); `Pagination.astro` membangun link dengan mempertahankan query. Kondisi kosong: "Produk tidak ditemukan". Error API: tampilkan pesan, jangan crash.
4. Semua teks berbahasa Indonesia.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual (setelah `make up seed dev-api dev-store`): `/products?sort=price_asc` mengurutkan; produk dengan harga berbeda menampilkan rentang

## Selesai jika
- [ ] Beranda dan `/products` bekerja
- [ ] Rentang harga tampil benar
- [ ] Commit: `feat(store): tambah beranda dan daftar produk`

## Jebakan umum
- `offset` dihitung dari `page`; validasi `page` >= 1.
- Escape input pencarian lewat `URLSearchParams`, jangan menyusun query string manual.
