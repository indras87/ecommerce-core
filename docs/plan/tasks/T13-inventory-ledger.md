# T13: Inti stok: Apply dengan catatan pergerakan

**Fase:** 3 | **Bergantung pada:** T12 | **Perkiraan:** 75 menit

## Tujuan
Membuat fungsi tunggal untuk mengubah stok varian dengan aman dan selalu mencatat `inventory_movements`; semua tempat lain wajib lewat sini.

## File
- Buat: `backend/internal/db/queries/inventory.sql`
- Buat: `backend/internal/inventory/inventory.go`
- Buat: `backend/internal/inventory/inventory_test.go`
- Ubah: `backend/internal/testutil/factory.go`

## Langkah
1. Query: `ApplyStockDelta :one` = `UPDATE product_variants SET stock = stock + @delta, updated_at = now() WHERE id = @id AND stock + @delta >= 0 RETURNING stock`; `VariantExists :one`; `InsertMovement :exec` (kolom: variant_id, delta, reason, order_id, return_request_id, admin_user_id, note, stock_after).
2. `inventory.go`: `type Change struct{ VariantID, Delta int64 (int32 jika sqlc memberi int32), Reason string; OrderID, ReturnRequestID *int64; AdminUserID, Note string }`; konstanta alasan: `ReasonInitial`, `ReasonAdjustment`, `ReasonOrderReserved`, `ReasonOrderReleased`, `ReasonRefundRestock`, `ReasonReturnRestock`.
3. `func Apply(ctx, q *gen.Queries, c Change) (newStock int32, err error)`: jalankan `ApplyStockDelta`; jika tidak ada baris → cek `VariantExists`: tidak ada → `ErrVariantNotFound`, ada → `ErrInsufficientStock`. Jika sukses → `InsertMovement` dengan `stock_after`. `Delta == 0` → error.
4. `func ApplyAll(ctx, q, changes []Change) error`: urutkan salinan `changes` menurut `VariantID` naik (aturan urutan lock, lihat PLAN.md bagian 8) lalu panggil `Apply` satu per satu; berhenti di error pertama. Fungsi ini harus dipanggil di dalam `db.WithTx` oleh pemanggil.
5. Tambah `testutil.MakeVariant(t, pool, VariantOpts{ProductID, SKU, Size, Color, Price, Stock})` (otomatis membuat kategori dan produk jika `ProductID == 0`) dan `MakeProduct`.
6. Test: stok 5, delta -3 → 2 dan satu movement; delta -3 lagi → `ErrInsufficientStock` dan stok tetap 2; varian tidak ada → `ErrVariantNotFound`; `ApplyAll` mengurutkan (cek urutan baris movement naik id); TEST KONKUREN `TestApplyConcurrentLastStock`: stok 1, 20 goroutine masing-masing `db.WithTx` + `Apply(-1)` → tepat 1 sukses, 19 `ErrInsufficientStock`, stok akhir 0, tepat 1 movement.

## Kode acuan
```go
var (
	ErrInsufficientStock = errors.New("inventory: insufficient stock")
	ErrVariantNotFound   = errors.New("inventory: variant not found")
)
```
Pola SQL atomik: `UPDATE ... WHERE id=$1 AND stock + $2 >= 0` (jangan `SELECT` lalu `UPDATE`).

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/inventory/...` → lulus
- `TestApplyConcurrentLastStock` ada dan lulus berulang: `go test -p 1 -count=5 -run Concurrent ./internal/inventory/...`

## Selesai jika
- [ ] Stok tidak pernah negatif, bahkan di bawah konkurensi
- [ ] Setiap perubahan tercatat di `inventory_movements`
- [ ] Commit: `feat(inventory): tambah Apply stok atomik dengan catatan pergerakan`

## Jebakan umum
- Jangan membaca stok lalu menulisnya kembali di Go; kondisi balapan.
- `stock_after` diambil dari `RETURNING`, bukan dihitung ulang.
