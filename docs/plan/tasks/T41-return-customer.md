# T41: Retur: daftar, detail, batalkan, isi resi pengiriman balik

**Fase:** 12 | **Bergantung pada:** T40 | **Perkiraan:** 75 menit

## Tujuan
Pelanggan melihat retur miliknya, membatalkan pengajuan, dan mengisi nama kurir dan nomor resi pengiriman balik.

## File
- Buat: `backend/internal/returns/customer.go`
- Buat: `backend/internal/returns/customer_test.go`
- Ubah: `backend/internal/httpapi/returns_user.go`
- Ubah: `backend/internal/httpapi/returns_user_test.go`
- Ubah: `backend/internal/db/queries/returns.sql`

## Langkah
1. Query: `ListReturnsByUser :many` (+count), `GetReturnByIDAndUser`, `SetReturnStatus` (dengan timestamp status terkait lewat query terpisah per transisi: `MarkReturnCancelled`, `MarkReturnShippedBack`).
2. `GET /api/returns?limit&offset` → `{items,total}` (id, orderId, status, reason, createdAt). `GET /api/returns/{id}` → detail: `id, orderId, status, reason, description, photoUrls, adminNote, courier, trackingNumber, items[{orderItemId,name,size,color,quantity}], timestamps{requestedAt,approvedAt,rejectedAt,shippedBackAt,receivedAt,refundedAt,cancelledAt}`. Milik orang lain/tidak ada → 404.
3. `POST /api/returns/{id}/cancel` → hanya dari `requested` ke `cancelled` (selain itu 409 `invalid_return_state`); event `return_cancelled`. Transisi lewat `CanTransition` dengan pelaku `customer`.
4. `POST /api/returns/{id}/ship-back` body `{"courier":"JNE","trackingNumber":"JNE1234567890"}`: `courier` 2–50, `trackingNumber` 3–50 (huruf, angka, `-`), hanya dari `approved` ke `shipped_back`; event `return_shipped_back`.
5. Test: kepemilikan 404 di keempat endpoint; batalkan dari `approved` → 409; ship-back dari `requested` → 409; ship-back valid; validasi kurir/resi; dua `cancel` bersamaan → satu 200 dan satu 409; setelah dibatalkan, order bisa mengajukan retur baru.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/returns/... ./internal/httpapi/...` → lulus
- `TestReturnCancelOnlyFromRequested`, `TestShipBackOnlyFromApproved`, `TestReturnCustomerOwnership404` ada

## Selesai jika
- [ ] Empat endpoint retur pelanggan bekerja
- [ ] Transisi hanya lewat `CanTransition`
- [ ] Commit: `feat(returns): tambah daftar, detail, batal dan resi pengiriman balik`

## Jebakan umum
- Update status harus bersyarat (`WHERE status = $from`) dan dalam transaksi dengan lock baris retur.
- Kembalikan 404 sebelum 409 untuk retur orang lain.
