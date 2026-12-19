# T21: Voucher: klaim, kuota konkuren, cek pelanggan

**Fase:** 5 | **Bergantung pada:** T20 | **Perkiraan:** 90 menit

## Tujuan
Menambah operasi database voucher (`Claim`, `Record`, `Release`, `Preview`) dengan penguncian kuota, dan endpoint cek voucher untuk pelanggan.

## File
- Buat: `backend/internal/db/queries/vouchers.sql`
- Buat: `backend/internal/voucher/service.go`
- Buat: `backend/internal/voucher/service_test.go`
- Buat: `backend/internal/httpapi/vouchers.go`
- Buat: `backend/internal/httpapi/vouchers_test.go`
- Ubah: `backend/internal/testutil/factory.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query: `GetVoucherByCode :one`, `GetVoucherByCodeForUpdate :one` (`... FOR UPDATE`), `CountActiveRedemptions :one` (`WHERE voucher_id=$1 AND released_at IS NULL`), `CountActiveRedemptionsByUser :one`, `InsertRedemption :one`, `ReleaseRedemptionByOrder :execrows` (`UPDATE ... SET released_at = now() WHERE order_id = $1 AND released_at IS NULL`).
2. `service.go`: `Preview(ctx, q, code, userID string, now time.Time, subtotal, shipping int64) (Result{Voucher, ItemDiscount, ShippingDiscount}, error)` tanpa lock, untuk pratinjau. `Claim(ctx, q, code, userID string, now time.Time, subtotal, shipping int64) (Result, error)` HARUS dipanggil dalam transaksi: ambil voucher `FOR UPDATE`, hitung pemakaian total dan per user, `Validate`, `Compute`. `Record(ctx, q, res Result, orderID int64, userID string) error` meng-insert `voucher_redemptions` (jumlah = potongan barang + ongkir); dipanggil setelah baris order dibuat dalam transaksi yang sama. `Release(ctx, q, orderID int64) (released bool, err error)`.
3. Tambah `testutil.MakeVoucher(t, pool, VoucherOpts{...})` dan `testutil.MakeOrderRow` (insert baris order minimal valid via SQL: status `pending_payment`, total > 0, alamat contoh) untuk test redemption.
4. `POST /api/vouchers/check` (user login) body `{"code":"hemat10","items":[{"variantId":1,"quantity":2}],"shippingCost":15000}` → 200 `{"code":"HEMAT10","type":"percentage","itemDiscount":19800,"shippingDiscount":0,"subtotal":198000}`. Subtotal dihitung server dari harga varian; `shippingCost` hanya untuk pratinjau (checkout menghitung ulang). Error voucher → `422` dengan kode dari T20. Varian tidak ada → 400 `variant_not_found`.
5. TEST KONKUREN `TestClaimUsageLimitConcurrent`: voucher `usage_limit=3`, 15 goroutine masing-masing membuat order sendiri lalu `db.WithTx` → `Claim` + `Record`; tepat 3 sukses, 12 `voucher_usage_limit`. `TestClaimPerUserLimit`; `TestReleaseRestoresQuota` (release lalu claim lagi sukses); `TestReleaseIdempotent` (dua kali release, kedua kembali `false`).

## Kode acuan
```sql
-- name: GetVoucherByCodeForUpdate :one
SELECT * FROM vouchers WHERE code = $1 FOR UPDATE;
```
Aturan urutan lock: lihat PLAN.md bagian 8. `Claim` adalah satu-satunya fungsi yang mengunci baris voucher.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/voucher/... ./internal/httpapi/...` → lulus
- `go test -p 1 -count=5 -run Concurrent ./internal/voucher/...` → lulus 5 kali

## Selesai jika
- [ ] Kuota voucher tidak pernah terlewati secara konkuren
- [ ] Endpoint cek voucher bekerja dengan 401 tanpa login
- [ ] Commit: `feat(voucher): tambah claim, release dan cek voucher pelanggan`

## Jebakan umum
- Tanpa `FOR UPDATE`, hitungan kuota dua transaksi bisa sama-sama lolos.
- Normalisasi kode ke huruf besar di satu tempat (`NormalizeCode`).
