# T24: Pembatalan order tepat sekali (stok dan voucher kembali)

**Fase:** 6 | **Bergantung pada:** T23 | **Perkiraan:** 75 menit

## Tujuan
Membuat `order.Service.CancelUnpaid` yang membatalkan order belum dibayar, mengembalikan stok dan voucher tepat sekali, aman dipanggil bersamaan.

## File
- Buat: `backend/internal/order/service.go`
- Buat: `backend/internal/order/cancel.go`
- Buat: `backend/internal/order/cancel_test.go`
- Buat: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/internal/testutil/factory.go`

## Langkah
1. Query: `GetOrderForUpdate :one` (`SELECT * FROM orders WHERE id=$1 FOR UPDATE`), `ListOrderItems :many`, `SetOrderStatus :exec`, `SetPaymentStatusByOrder :exec`.
2. `service.go`: `type Service struct{ Pool *pgxpool.Pool; Clock func() time.Time; PaymentTTL time.Duration }` dan `func NewService(pool *pgxpool.Pool, clock func() time.Time, paymentTTL time.Duration) *Service` (`clock` nil → `time.Now`).
3. `cancel.go`: `func (s *Service) CancelUnpaid(ctx, orderID int64, paymentStatus string, reason string) (cancelled bool, err error)`. Pisahkan isinya ke helper `cancelInTx(ctx, q *gen.Queries, order gen.Order, paymentStatus, reason string) (bool, error)` yang dipakai ulang oleh webhook dan job. `CancelUnpaid` membungkusnya dalam satu `db.WithTx`: (1) `GetOrderForUpdate`; (2) jika status bukan `pending_payment` → return `false, nil` (no-op, idempotent); (3) `Transition(pending_payment → cancelled)` dan update status; (4) set `payments.status` ke `paymentStatus` (`failed`/`expired`) jika masih `pending`; (5) untuk tiap `order_items` dengan `variant_id` tidak NULL: kumpulkan `Change{Delta:+qty, Reason: ReasonOrderReleased, OrderID}` lalu `inventory.ApplyAll`; (6) `voucher.Release`; (7) `AddEvent("order_cancelled", {reason})` dan event stok. Return `true`.
4. Tambah `testutil.MakeOrderWithItems(t, pool, OrderOpts{Status, UserID, Items []ItemOpts, VoucherCode})` yang meng-insert order, item, payment `pending` dan (opsional) redemption, serta mengurangi stok varian seolah checkout (supaya test pengembalian stok realistis).
5. Tests: (a) cancel → status `cancelled`, stok kembali, redemption `released_at` terisi, payment `expired`; (b) panggil dua kali berurutan → stok bertambah hanya sekali; (c) KONKUREN `TestCancelConcurrentOnce`: 10 goroutine memanggil `CancelUnpaid` untuk order yang sama → tepat satu `true`, stok kembali tepat sekali; (d) order `paid` → `false` dan stok tidak berubah; (e) varian sudah dihapus (`variant_id` NULL) → tidak error.

## Kode acuan
Urutan lock (wajib): order → varian (id naik) → (voucher hanya saat checkout). Lihat PLAN.md bagian 8.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/order/...` → lulus
- `TestCancelConcurrentOnce`, `TestCancelIdempotent`, `TestCancelSkipsPaid` ada

## Selesai jika
- [ ] Stok dan voucher kembali tepat sekali
- [ ] Tidak ada import `dummy` (jalankan `make check-deps`)
- [ ] Commit: `feat(order): tambah pembatalan order idempotent`

## Jebakan umum
- Cek status SETELAH `FOR UPDATE`, bukan sebelum.
- Jangan mengirim email dari dalam transaksi.
