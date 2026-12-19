# T68: Admin: daftar dan detail order dengan timeline

**Fase:** 16 | **Bergantung pada:** T67 | **Perkiraan:** 75 menit

## Tujuan
Daftar order (filter status, cari) dan detail order dengan item, alamat, rincian, pembayaran, pengiriman, refund, retur dan timeline.

## File
- Buat: `web/admin/src/pages/orders/index.astro`
- Buat: `web/admin/src/pages/orders/[id].astro`
- Buat: `web/admin/src/components/OrderTimeline.astro`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `orders/index.astro`: query `status`, `q`, `page`; `GET /api/admin/orders`; filter status berupa tab/select; tabel id, email, status, total, tanggal.
3. `orders/[id].astro`: `GET /api/admin/orders/{id}`; bagian: ringkasan (pelanggan, status, total), item, alamat, rincian uang (subtotal, diskon + kode voucher, ongkir, diskon ongkir, total, refund, `refundableAmount`), pembayaran (provider, referensi, status), pengiriman (kurir, resi, status), daftar refund, daftar retur (link ke `/returns/{id}`), `OrderTimeline`. Slot untuk tindakan admin diisi di T69 (sisipkan komponen `<OrderActions client:load ... />` di sana).

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses

## Selesai jika
- [ ] Daftar dan detail order admin bekerja
- [ ] Timeline tampil
- [ ] Commit: `feat(admin): tambah daftar dan detail order`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
