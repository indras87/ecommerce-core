# T66: Admin: halaman stok dan penyesuaian

**Fase:** 16 | **Bergantung pada:** T65 | **Perkiraan:** 75 menit

## Tujuan
Halaman stok: daftar varian, filter stok menipis, penyesuaian dengan catatan, dan riwayat pergerakan.

## File
- Buat: `web/admin/src/pages/stock/index.astro`
- Buat: `web/admin/src/pages/stock/[variantId].astro`
- Buat: `web/admin/src/components/StockAdjust.svelte`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `stock/index.astro`: query `search`, `low` (`1` → memakai `GET /api/admin/inventory/low-stock`, selain itu `GET /api/admin/inventory/variants`), `page`; tabel SKU, produk, ukuran, warna, harga, stok (merah jika `<= threshold`), link "Detail".
3. `stock/[variantId].astro`: info varian, `StockAdjust` (`client:load`), dan tabel riwayat dari `GET /api/admin/inventory/movements?variantId=` (waktu, perubahan +/−, alasan berlabel Indonesia, stok setelah, catatan, order/retur terkait dengan link).
4. `StockAdjust.svelte`: input perubahan (bilangan bulat bukan nol, bisa negatif) dan catatan (3–255 karakter) → `POST /api/admin/inventory/variants/{id}/adjust`; tangani `insufficient_stock` ("Stok tidak boleh negatif"); muat ulang halaman setelah sukses.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses
- Manual: kurangi stok varian dan lihat riwayat bertambah

## Selesai jika
- [ ] Daftar, penyesuaian, dan riwayat stok bekerja
- [ ] Stok menipis ditandai
- [ ] Commit: `feat(admin): tambah halaman stok dan penyesuaian`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
