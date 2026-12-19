# T05: Migrasi refund dan retur

**Fase:** 1 | **Bergantung pada:** T04 | **Perkiraan:** 40 menit

## Tujuan
Menambah migrasi `return_requests`, `return_request_items`, `refunds`, `refund_items` beserta partial unique index satu retur aktif per order.

## File
- Buat: `backend/internal/db/migrations/00003_refund_return.sql`
- Ubah: -

## Langkah
1. Salin DDL `return_requests`, `return_request_items`, `refunds`, `refund_items` dari PLAN.md bagian 5 ke file migrasi. `return_requests` dibuat SEBELUM `refunds` karena `refunds.return_request_id` mereferensikannya.
2. Pastikan ada `CREATE UNIQUE INDEX return_requests_one_active_per_order ON return_requests(order_id) WHERE status IN ('requested','approved','shipped_back','received');`.
3. Sertakan `ALTER TABLE inventory_movements ADD CONSTRAINT inventory_movements_return_fk ...` (kolom `return_request_id` sudah ada sejak migrasi 1). Tulis `-- +goose Down` dengan urutan terbalik (hapus constraint itu dulu), lalu uji naik-turun-naik.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- goose up/down/up → sukses
- Uji index manual: `psql` insert dua `return_requests` aktif pada order yang sama → baris kedua gagal dengan `unique_violation` (bungkus dalam transaksi lalu `ROLLBACK`)

## Selesai jika
- [ ] Empat tabel ada dan FK `inventory_movements.return_request_id` terpasang
- [ ] Partial unique index bekerja
- [ ] Commit: `feat(db): tambah migrasi refund dan retur`

## Jebakan umum
- Status `refunded`, `rejected` dan `cancelled` TIDAK masuk daftar status aktif di partial index.
- `refunds.amount` wajib `> 0`.
