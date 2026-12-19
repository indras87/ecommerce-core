# T22: Voucher: CRUD admin

**Fase:** 5 | **Bergantung pada:** T21 | **Perkiraan:** 75 menit

## Tujuan
Lima endpoint admin untuk mengelola voucher beserta jumlah pemakaian.

## File
- Buat: `backend/internal/httpapi/vouchers_admin.go`
- Buat: `backend/internal/httpapi/vouchers_admin_test.go`
- Ubah: `backend/internal/db/queries/vouchers.sql`
- Ubah: `backend/internal/voucher/service.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query: `ListVouchers :many` (dengan `used_count` = jumlah redemption aktif), `GetVoucherByID`, `CreateVoucher`, `UpdateVoucher`, `DeleteVoucher :execrows`, `CountRedemptionsByVoucher`.
2. Validasi input: `code` 3–32 karakter `^[A-Za-z0-9_-]+$` (disimpan huruf besar); `type` salah satu dari tiga; percentage → `value` 1–100; fixed → `value` 1–100000000; free_shipping → `value` harus 0; `maxDiscount` opsional >0 dan hanya untuk percentage/free_shipping; `minSubtotal` >= 0; `startsAt < endsAt`; `usageLimit`/`perUserLimit` opsional >= 1.
3. `GET /api/admin/vouchers?limit&offset` → `{items,total}` dengan `usedCount`; `GET /api/admin/vouchers/{id}`; `POST /api/admin/vouchers` → 201; `PUT /api/admin/vouchers/{id}` (kode tidak bisa diubah); `DELETE /api/admin/vouchers/{id}` → 204, atau `409 voucher_in_use` jika sudah pernah dipakai (sarankan menonaktifkan).
4. Test: buat tiap tipe; kode ganda (case-insensitive) → 409 `code_taken`; validasi di atas; `usedCount` bertambah setelah redemption; hapus voucher terpakai 409; 401/403.

## Kode acuan
Contoh body POST:
```json
{"code":"hemat10","type":"percentage","value":10,"maxDiscount":50000,"minSubtotal":0,"startsAt":"2025-01-01T00:00:00Z","endsAt":"2026-01-01T00:00:00Z","usageLimit":null,"perUserLimit":1,"isActive":true}
```

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestVoucherAdminValidation`, `TestVoucherDeleteInUse` ada

## Selesai jika
- [ ] Lima endpoint voucher admin bekerja
- [ ] Hanya admin yang bisa mengaksesnya
- [ ] Commit: `feat(voucher): tambah CRUD voucher admin`

## Jebakan umum
- `null` pada `usageLimit` berarti tanpa batas; di Go pakai `*int64`.
- Waktu dikirim ISO-8601 UTC.
