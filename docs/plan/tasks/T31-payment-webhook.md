# T31: Webhook pembayaran (idempotent)

**Fase:** 9 | **Bergantung pada:** T30 | **Perkiraan:** 90 menit

## Tujuan
Menerapkan notifikasi pembayaran ke order: `paid`, `failed`, `expired`, dengan penolakan status mundur, cek jumlah, dan email konfirmasi.

## File
- Buat: `backend/internal/order/payment_apply.go`
- Buat: `backend/internal/order/payment_apply_test.go`
- Buat: `backend/internal/httpapi/webhooks_payment.go`
- Buat: `backend/internal/httpapi/webhooks_payment_test.go`
- Ubah: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/internal/order/service.go`

## Langkah
1. Query: `GetPaymentByReference :one` (provider, reference), `GetPaymentForUpdate :one`, `UpdatePaymentPaid :exec` (status, `paid_at`, `raw_payload`), `UpdatePaymentStatus :exec`.
2. `payment_apply.go`: `func (s *Service) ApplyPayment(ctx, provider string, n payment.Notification) (Outcome, error)` dengan `Outcome` ∈ {`Applied`, `Ignored`}. Dalam `db.WithTx`: cari payment → jika tidak ada `ErrPaymentNotFound` (handler membalas 404); kunci ORDER dulu (`GetOrderForUpdate`) baru payment (`GetPaymentForUpdate`); jika `n.Amount != payment.Amount` → `ErrAmountMismatch`. Aturan: `payment.Rank(n.Status) <= payment.Rank(current)` → `Ignored` (duplikat/mundur). `paid` + order `pending_payment` → order `paid`, payment `paid` + `paid_at`, event `payment_paid`, simpan payload mentah; `paid` + order sudah `cancelled` → payment tetap dicatat `paid`, event `payment_after_cancel`, `slog.Error` (butuh penanganan manual, lihat PLAN.md bagian 8) dan `Ignored`. `failed`/`expired` + order `pending_payment` → panggil logika `CancelUnpaid` yang sama (`cancelInTx` dari T24, dipanggil dalam transaksi yang sama), event `payment_failed`/`payment_expired`.
3. Setelah commit, jika outcome `Applied` dan status `paid`: kirim email `OrderPaid` ke `orders.customer_email` (best-effort). Tambahkan `Mailer` ke `order.Service`.
4. Handler `httpapi/webhooks_payment.go`: `POST /webhooks/payments/{providerName}` didaftarkan sebagai `"/webhooks/payments/" + deps.Payment.Name()` (tanpa menyebut `dummy`). Alur: `deps.Payment.ParseNotification(r)` → `ErrInvalidSignature` → 401; sukses → `ApplyPayment`; `Applied`/`Ignored` → 200 `{"status":"ok"}`; `ErrPaymentNotFound` → 404; `ErrAmountMismatch` → 400. `Kind == refund` ditangani di T39 (sementara abaikan dengan 200).
5. Test (`payment.Fake` untuk parser, atau dummy via interface di test httpapi): tanda tangan salah 401; `paid` → order `paid`, email terkirim satu kali; notifikasi `paid` dua kali → order tetap sama, email SATU kali, tetap 200; `paid` lalu `pending` → diabaikan; `failed` → order `cancelled`, stok dan voucher kembali; `expired` sama; jumlah salah → 400 dan order tidak berubah; referensi tak dikenal 404; KONKUREN `TestWebhookPaidAndFailedRace`: 10 goroutine mengirim campuran `paid`/`failed` untuk satu order → akhirnya konsisten (jika `paid` menang order `paid` dan stok tidak kembali; jika `failed` menang order `cancelled` dan stok kembali tepat sekali).

## Kode acuan
Urutan lock: order → payment. Lihat PLAN.md bagian 8.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/order/... ./internal/httpapi/...` → lulus
- `TestWebhookDuplicatePaid`, `TestWebhookRegressIgnored`, `TestWebhookPaidAndFailedRace` ada
- `make check-deps` → exit 0

## Selesai jika
- [ ] Webhook idempotent dan aman terhadap balapan
- [ ] Email konfirmasi terkirim tepat sekali
- [ ] Commit: `feat(payment): tambah webhook pembayaran idempotent`

## Jebakan umum
- Balas 200 untuk duplikat; jika tidak provider akan mengirim ulang tanpa henti.
- Jangan memercayai `status` di body tanpa verifikasi tanda tangan.
- Webhook wajib mencocokkan `amount` dengan `payments.amount` dan memakai `payment.Rank` agar status tidak mundur.
