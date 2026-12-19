# T04: Migrasi voucher, order, pembayaran, pengiriman

**Fase:** 1 | **Bergantung pada:** T03 | **Perkiraan:** 60 menit

## Tujuan
Menambah migrasi untuk `vouchers`, `orders`, `order_items`, `voucher_redemptions`, `payments`, `shipments`, `order_events`.

## File
- Buat: `backend/internal/db/migrations/00002_commerce.sql`
- Ubah: -

## Langkah
1. Salin DDL `vouchers`, `orders`, `order_items`, `voucher_redemptions`, `payments`, `shipments`, `order_events` dari PLAN.md bagian 5 ke `00002_commerce.sql` dengan urutan yang menghormati foreign key (vouchers → orders → order_items → voucher_redemptions → payments → shipments → order_events). Tambah `-- +goose Down` yang membalik urutan.
2. Tambahkan juga FK `inventory_movements.order_id` lewat `ALTER TABLE` di file ini dan tabel `webhook_events` (semuanya sudah ada di DDL PLAN.md bagian 5.2).
3. Jalankan migrasi naik, turun, naik lagi.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- Perintah goose seperti di task T03 → up/down/up sukses
- `psql ... -c '\d orders'` → memuat check `total > 0` dan check status
- `psql ... -c '\d voucher_redemptions'` → unik `order_id`

## Selesai jika
- [ ] Semua tabel bagian ini ada
- [ ] Check constraint status order, tipe voucher dan nilai uang aktif
- [ ] Commit: `feat(db): tambah migrasi voucher, order, pembayaran dan pengiriman`

## Jebakan umum
- `order_items.variant_id` memakai `ON DELETE SET NULL`; kolom snapshot (nama, sku, ukuran, warna, harga) tidak boleh NULL.
- Jangan lupa index pada FK yang sering di-query: `orders(user_id, created_at DESC)`, `order_events(order_id, created_at)`, `payments(status, expires_at)`.
