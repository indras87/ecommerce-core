# T64: Admin: daftar produk

**Fase:** 16 | **Bergantung pada:** T63 | **Perkiraan:** 45 menit

## Tujuan
Daftar produk admin dengan pencarian, filter kategori, pagination, rentang harga, total stok, dan hapus.

## File
- Buat: `web/admin/src/pages/products/index.astro`
- Buat: `web/admin/src/components/DeleteButton.svelte`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `products/index.astro`: query `search`, `category`, `page` (limit 20); `GET /api/admin/products`; tabel: gambar kecil, nama, kategori, rentang harga (`formatPriceRange`), jumlah varian, total stok, aksi Ubah (`/products/{id}/edit`) dan Hapus. Produk tanpa varian diberi tanda "Belum ada varian — tidak tampil di toko". Tombol "Produk baru" ke `/products/new`.
3. `DeleteButton.svelte`: konfirmasi lalu `DELETE /api/admin/products/{id}`, muat ulang halaman. Komponen ini juga dipakai ulang untuk hapus lain (prop `endpoint`, `label`).

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses

## Selesai jika
- [ ] Daftar produk admin bekerja
- [ ] Produk tanpa varian terlihat jelas
- [ ] Commit: `feat(admin): tambah daftar produk`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
