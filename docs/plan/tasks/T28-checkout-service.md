# T28: Checkout: transaksi stok, voucher, order dan pembayaran

**Fase:** 8 | **Bergantung pada:** T27 | **Perkiraan:** 90 menit

## Tujuan
Membuat `order.Service.Checkout` yang dalam satu transaksi menghitung ulang harga, memotong stok, mengunci voucher, membuat order dan baris pembayaran `pending`.

## File
- Buat: `backend/internal/order/checkout.go`
- Buat: `backend/internal/order/checkout_test.go`
- Ubah: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/internal/order/service.go`
- Ubah: `backend/internal/testutil/factory.go`

## Langkah
1. Query: `LockVariantsForCheckout :many` (`WHERE v.id = ANY($1) ORDER BY v.id FOR UPDATE` + join produk untuk nama, bobot, gambar), `InsertOrder :one`, `InsertOrderItem :one`, `InsertPayment :one` (`status='pending'`, `redirect_url` NULL dulu).
2. Struct input `CheckoutInput{UserID, Email, Name string; Items []Item{VariantID int64; Quantity int}; Address shipping.Address; Courier, Service, VoucherCode string; ReturnURL string}`. Validasi: 1–50 item, `quantity` 1–20, `variantId` tidak boleh ganda (400 `duplicate_variant`), `Email` tidak kosong (400 `email_required`), `Address.Validate()`.
3. Sebelum transaksi: hitung berat dari varian (query tanpa lock), panggil `shipping.Provider.Rates` lalu cari tarif dengan `Courier` dan `Service` yang cocok; tidak ada → 400 `shipping_rate_not_found`. Ongkir = harga tarif dari provider (bukan dari client).
4. Dalam `db.WithTx`: (1) `LockVariantsForCheckout` (urut id naik); varian hilang → 400 `variant_not_found`; (2) kumpulkan semua varian yang `stock < qty`; jika ada → batalkan seluruh transaksi dan kembalikan `*OutOfStockError{Items []OutOfStockItem{VariantID, Requested, Available}}`; (3) `subtotal = Σ price×qty` dari harga terkunci; (4) jika ada kode voucher → `voucher.Claim` (kunci baris voucher + validasi + hitung potongan; DILAKUKAN SETELAH stok, lihat aturan lock); (5) `ComputeTotals`; (6) `InsertOrder` status `pending_payment`, `InsertOrderItem` per item (snapshot nama, SKU, ukuran, warna, gambar, harga satuan), `voucher.Record` (jika ada voucher), `InsertPayment` (`reference = "PAY-" + 16 hex acak`, `expires_at = Clock()+PaymentTTL`); (7) `inventory.ApplyAll` dengan delta negatif, alasan `order_reserved`; (8) `AddEvent("order_created")`. Return `CheckoutResult{OrderID, PaymentID, Reference, Total, ExpiresAt}`.
5. Tes wajib: harga item = harga varian (ubah harga di database, bukan di request); total untuk tiap tipe voucher; stok terpotong dan movement `order_reserved` ada; kekurangan stok menghasilkan `OutOfStockError` dengan daftar lengkap dan tidak ada order/stok berubah (rollback); varian ganda 400; KONKUREN `TestCheckoutConcurrentLastStock`: stok 1, 10 goroutine checkout 1 unit dari user berbeda → tepat 1 sukses, 9 `OutOfStockError`, stok 0; KONKUREN `TestCheckoutConcurrentVoucherQuota`: voucher `usage_limit=2`, stok banyak, 10 goroutine → tepat 2 sukses, 8 `voucher_usage_limit`, dan stok terpotong hanya untuk 2 order (yang gagal rollback penuh).

## Kode acuan
Aturan: provider pembayaran TIDAK dipanggil di dalam transaksi ini. Pemanggilan dan kompensasi ada di T29.
```go
type OutOfStockError struct{ Items []OutOfStockItem }
func (e *OutOfStockError) Error() string { return "stok tidak mencukupi" }
```

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/order/...` → lulus
- `go test -p 1 -count=5 -run Concurrent ./internal/order/...` → lulus 5 kali

## Selesai jika
- [ ] Harga, stok, voucher dan ongkir dihitung ulang di server
- [ ] Stok tidak pernah negatif dan kuota voucher tidak terlewati di bawah konkurensi
- [ ] Commit: `feat(order): tambah transaksi checkout`

## Jebakan umum
- Kunci varian dalam urutan id naik; urutan lain bisa deadlock.
- Jika satu voucher gagal setelah stok terpotong, SELURUH transaksi harus rollback; jangan menangkap error lalu lanjut.
