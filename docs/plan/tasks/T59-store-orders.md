# T59: Store: riwayat dan detail order

**Fase:** 15 | **Bergantung pada:** T58 | **Perkiraan:** 75 menit

## Tujuan
Daftar order pelanggan dan detail order dengan timeline, resi, diskon, refund, retur, dan tombol "Ajukan retur".

## File
- Buat: `web/store/src/pages/orders/index.astro`
- Buat: `web/store/src/pages/orders/[id]/index.astro`
- Buat: `web/store/src/components/OrderTimeline.astro`
- Buat: `web/store/src/lib/labels.ts`
- Ubah: -

## Langkah
1. `lib/labels.ts`: peta label Indonesia untuk status order (`pending_payment` "Menunggu pembayaran", `paid` "Dibayar", `shipped` "Dikirim", `delivered` "Diterima", `cancelled` "Dibatalkan", `refunded` "Dikembalikan dana"), status pembayaran, status refund, status retur, dan jenis event timeline.
2. `orders/index.astro`: `requireUser`; ambil `GET /api/orders?limit=10&offset=...`; tabel id, tanggal, status, total, link detail; pagination.
3. `orders/[id]/index.astro`: ambil `GET /api/orders/{id}`; 404 → halaman tidak ditemukan. Tampilkan item (snapshot), alamat, rincian (subtotal, diskon barang + kode voucher, ongkir, diskon ongkir, total, total refund), resi (kurir, layanan, nomor), refund, ringkasan retur dengan link ke `/returns/{id}`, dan `OrderTimeline` (event urut naik dengan label dan waktu lokal Indonesia). Jika `status == pending_payment` dan `payment.redirectUrl` ada → tombol "Lanjutkan pembayaran". Jika `returnEligible` → tombol "Ajukan retur" ke `/orders/{id}/return` dengan teks batas waktu (`returnDeadline`).

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: order selesai bayar tampil dengan timeline `order_created` → `payment_paid`

## Selesai jika
- [ ] Riwayat dan detail order tampil lengkap
- [ ] Tombol retur hanya muncul jika `returnEligible`
- [ ] Commit: `feat(store): tambah riwayat dan detail order`

## Jebakan umum
- Waktu dari API berformat UTC; format dengan `toLocaleString('id-ID', {timeZone:'Asia/Jakarta'})`.
- Pesan kosong "Belum ada pesanan" untuk daftar kosong.
