# T23: Domain order: transisi status dan total

**Fase:** 6 | **Bergantung pada:** T22 | **Perkiraan:** 45 menit

## Tujuan
Membuat logika murni order: konstanta status, fungsi `CanTransition` sebagai satu-satunya tempat aturan transisi, perhitungan total, dan pencatat `order_events`.

## File
- Buat: `backend/internal/order/status.go`
- Buat: `backend/internal/order/totals.go`
- Buat: `backend/internal/order/events.go`
- Buat: `backend/internal/order/order_test.go`
- Ubah: -

## Langkah
1. `status.go`: `type Status string` dengan konstanta `PendingPayment`, `Paid`, `Shipped`, `Delivered`, `Cancelled`, `Refunded`. `func CanTransition(from, to Status) bool` memakai map transisi sesuai tabel di PLAN.md bagian 6 (`pending_payment→paid|cancelled`, `paid→shipped|refunded`, `shipped→delivered|refunded`, `delivered→refunded`). Fungsi `Transition(from, to) error` mengembalikan `ErrInvalidTransition` dengan pesan `transisi status order tidak valid: X → Y`.
2. `totals.go`: `type Totals struct{ Subtotal, ItemDiscount, ShippingCost, ShippingDiscount, Total int64 }` dan `func ComputeTotals(subtotal, itemDiscount, shippingCost, shippingDiscount int64) (Totals, error)`: `Total = subtotal - itemDiscount + shippingCost - shippingDiscount`; error jika ada nilai negatif, diskon melebihi pendapatnya, atau `Total <= 0`.
3. `events.go`: konstanta jenis event (lihat daftar di PLAN.md bagian 6) dan `func AddEvent(ctx, q *gen.Queries, orderID int64, typ string, data map[string]any) error` yang meng-`json.Marshal` data ke JSONB. Tambah query `InsertOrderEvent` di `internal/db/queries/orders.sql` dan jalankan `make sqlc`.
4. Test tabel untuk semua pasangan status (6×6): hanya pasangan yang diizinkan bernilai true; total dengan setiap kombinasi diskon; `Total <= 0` ditolak; diskon negatif ditolak.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test ./internal/order/...` → lulus
- `TestCanTransitionAllPairs`, `TestComputeTotals`, `TestComputeTotalsRejectsInvalid` ada

## Selesai jika
- [ ] Aturan transisi hanya ada di `CanTransition`
- [ ] Total memakai rumus subtotal − diskon barang + ongkir − diskon ongkir
- [ ] Commit: `feat(order): tambah aturan transisi status dan perhitungan total`

## Jebakan umum
- Jangan menulis `if status == ...` tersebar di handler; selalu panggil `Transition`.
- `cancelled` hanya bisa dari `pending_payment`; "batalkan & refund" menghasilkan `refunded`.
