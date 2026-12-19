# T40: Retur: pengajuan oleh pelanggan

**Fase:** 12 | **Bergantung pada:** T39 | **Perkiraan:** 90 menit

## Tujuan
Pelanggan mengajukan retur untuk order `delivered` dalam batas waktu, dengan validasi item, alasan, deskripsi dan foto.

## File
- Buat: `backend/internal/returns/returns.go`
- Buat: `backend/internal/returns/submit.go`
- Buat: `backend/internal/returns/submit_test.go`
- Buat: `backend/internal/httpapi/returns_user.go`
- Buat: `backend/internal/httpapi/returns_user_test.go`
- Buat: `backend/internal/db/queries/returns.sql`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/internal/testutil/factory.go`

## Langkah
1. Query di `returns.sql`: `InsertReturn :one`, `InsertReturnItem`, `SumReturnedQtyByOrderItem :many` (status selain `rejected`/`cancelled`), `GetReturnByID :one`, `ListReturnItems :many`.
2. `returns.go`: konstanta status (`requested`, `approved`, `shipped_back`, `received`, `refunded`, `rejected`, `cancelled`), alasan (`damaged`, `wrong_item`, `not_as_described`, `size_issue`, `other`), `type Service struct{ Pool; Clock; Mailer; ReturnWindowDays int; CloudinaryCloud string }`, dan fungsi murni `CanTransition(from, to, actor)` sesuai tabel di PLAN.md bagian 6.
3. `Submit(ctx, userID string, orderID int64, in SubmitInput) (ReturnID int64, error)`. Validasi: `items` minimal 1 dan `orderItemId` tidak ganda; `reason` valid; `description` 10–1000 karakter; `photoUrls` 0–3 dan tiap URL harus berawalan `https://res.cloudinary.com/<CloudinaryCloud>/` (kode `invalid_photo_url`, 422). Transaksi: kunci order (`FOR UPDATE`); order milik user dan ada, selain itu `ErrNotFound` (404); status harus `delivered` (`409 order_not_returnable`); `now <= delivered_at + window` (`409 return_window_closed`); tiap item milik order dan `quantity ≤ quantity_dibeli − Σ jumlah di retur non-rejected/non-cancelled` (`422 return_quantity_exceeds`); insert retur `requested` dan item. Pelanggaran partial unique index (`23505`) → `409 return_already_active`. Event `return_requested`. Setelah commit: email `ReturnRequested`.
4. `POST /api/orders/{id}/returns` (user login) → 201 `{"id":4,"orderId":12,"status":"requested"}`.
5. Tests: sukses; order milik orang lain → 404; order `paid` → 409; tepat di batas (delivered_at + 7 hari) diterima dan +1 detik ditolak (jam disuntik); pengajuan kedua saat yang pertama aktif → 409; setelah retur pertama `rejected` boleh mengajukan lagi; jumlah melebihi (termasuk akumulasi dua retur) → 422; foto dari domain lain → 422; 4 foto → 400; deskripsi 9 karakter → 400; dua request bersamaan → tepat satu 201.

## Kode acuan
Contoh body:
```json
{"items":[{"orderItemId":3,"quantity":1}],"reason":"damaged","description":"Jahitan lengan robek saat dibuka.","photoUrls":["https://res.cloudinary.com/demo/image/upload/v1/retur1.jpg"]}
```

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/returns/... ./internal/httpapi/...` → lulus
- `TestSubmitWindowBoundary`, `TestSubmitOneActivePerOrder`, `TestSubmitQuantityAccumulates`, `TestSubmitOwnership404` ada

## Selesai jika
- [ ] Endpoint pengajuan retur bekerja dengan semua batasan
- [ ] Satu retur aktif per order dijaga database
- [ ] Commit: `feat(returns): tambah pengajuan retur oleh pelanggan`

## Jebakan umum
- Hitung batas dari `delivered_at`, bukan `created_at`.
- Jam harus lewat `Clock` supaya batas waktu bisa dites.
