# T38: Refund: service dengan dua transaksi, restock, batas jumlah

**Fase:** 11 | **Bergantung pada:** T37 | **Perkiraan:** 90 menit

## Tujuan
Membuat `refund.Service` (refund sebagian/penuh, restock opsional, dukungan `return_request_id`, finalisasi async) yang aman terhadap permintaan bersamaan.

## File
- Buat: `backend/internal/refund/refund.go`
- Buat: `backend/internal/refund/refund_test.go`
- Buat: `backend/internal/db/queries/refunds.sql`
- Ubah: `backend/internal/testutil/factory.go`

## Langkah
1. Query: `SumRefunds :one` (total `succeeded` dan `pending` terpisah), `InsertRefund :one`, `InsertRefundItem`, `GetRefundForUpdate`, `SetRefundResult :exec`, `GetPendingRestockByOrderItem :many` (jumlah `refund_items` dari refund `pending`), `AddRestockedQty :exec` (`UPDATE order_items SET restocked_qty = restocked_qty + $2 WHERE id=$1`), `SetOrderRefunded :exec`, `SetPaymentRefundStatus :exec`, `GetRefundByProviderRef`, `GetReturnForUpdate`, `MarkReturnRefunded` (status `refunded` + `refunded_at`). Tambah `testutil.MakeReturn(t, pool, orderID, status)` untuk test.
2. `Create(ctx, in CreateInput) (Refund, error)`; `CreateInput{OrderID int64; Amount int64; Reason string; Restock []RestockItem{OrderItemID int64; Quantity int}; ReturnRequestID *int64; AdminUserID string}`. Validasi: `Reason` 3–500 karakter, `Amount >= 1`.
3. Transaksi 1 (`db.WithTx`): kunci order (`FOR UPDATE`); status harus `paid`, `shipped` atau `delivered` (`ErrInvalidOrderState` → 409); `sisa = total − succeeded − pending`; `Amount > sisa` → `ErrExceedsRemaining` (422 `refund_exceeds_remaining`); untuk tiap `Restock`: item milik order, `Quantity` ≤ `quantity − restocked_qty − pendingRestock` (`ErrRestockExceeds` 422); jika `ReturnRequestID != nil`: retur milik order, status `received`, dan `Restock` HARUS kosong (restock sudah dilakukan saat barang diterima, lihat T43) → kalau tidak `ErrRestockWithReturn`. Insert `refunds` (`pending`) dan `refund_items`; event `refund_created`. Commit.
4. Panggilan provider (di luar transaksi): `prov.Refund(ctx, RefundRequest{Reference: payment.reference, ProviderRef, RefundKey: "refund-"+id, Amount, Reason})`. Error → anggap `failed` (kontrak interface: error berarti pasti tidak diterima).
5. Transaksi 2: kunci order, `GetRefundForUpdate`; jika refund sudah bukan `pending` → return apa adanya (idempotent). Set status hasil provider + `provider_reference`. Jika `succeeded` → `applySucceeded`: `orders.refunded_amount += amount`; `payments.status` = `refunded` jika `refunded_amount == total` selain itu `partially_refunded`; jika `refunded_amount == total` → `Transition(order → refunded)`; untuk tiap `refund_items`: `inventory.ApplyAll(+qty, ReasonRefundRestock, OrderID)` dan `AddRestockedQty`; jika `ReturnRequestID` → retur `refunded` (+`refunded_at`) dan event `return_refunded`; event `refund_succeeded`. Jika `failed` → event `refund_failed`, tidak ada efek lain. Jika `pending` → tidak ada perubahan lain. Kirim email `RefundSucceeded` (dan `ReturnRefunded` bila dari retur) setelah commit.
6. `Finalize(ctx, refundID int64, status string) error` untuk notifikasi async: transaksi 2 yang sama, idempotent.
7. Test: refund sebagian 40% lalu 60% → order `refunded`, payment `refunded`; refund 40% dan 70% BERSAMAAN (goroutine) → tepat satu sukses, satu `ErrExceedsRemaining`; restock melebihi → error; restock hanya terjadi saat `succeeded` (provider `pending` → stok tidak berubah, `Finalize(succeeded)` → stok naik, `Finalize` kedua → tidak naik lagi); provider error → refund `failed`, `refunded_amount` tetap, sisa kembali bisa direfund; order `pending_payment`/`cancelled` → `ErrInvalidOrderState`; refund dari retur dengan `Restock` terisi ditolak; retur → `refunded` hanya setelah refund `succeeded`; stok tidak naik dua kali untuk satu `order_item` (`restocked_qty` ≤ `quantity`, dijaga juga oleh check constraint).

## Kode acuan
Urutan lock: order → varian (id naik). Batas sisa: `total − refunded_amount(succeeded) − Σ refund pending`.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/refund/...` → lulus
- `go test -p 1 -count=5 -run Concurrent ./internal/refund/...` → lulus
- `TestRefundConcurrentExceedsRemaining`, `TestRestockOnlyOnSucceeded`, `TestFinalizeIdempotent` ada

## Selesai jika
- [ ] Batas refund dan restock tidak bisa dilampaui secara konkuren
- [ ] Refund ganda atau hilang tidak mungkin saat provider gagal
- [ ] Commit: `feat(refund): tambah service refund dengan restock dan batas jumlah`

## Jebakan umum
- Jumlah `pending` ikut mengurangi sisa; kalau tidak, dua refund bersamaan bisa melebihi total.
- Jangan memanggil provider sambil memegang lock order.
