# T32: Job pembatalan order kedaluwarsa

**Fase:** 9 | **Bergantung pada:** T31 | **Perkiraan:** 60 menit

## Tujuan
Job latar (goroutine + ticker 1 menit) yang membatalkan order `pending_payment` yang pembayarannya lewat `expires_at`.

## File
- Buat: `backend/internal/jobs/expire.go`
- Buat: `backend/internal/jobs/expire_test.go`
- Ubah: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. Query `ListExpiredPendingOrders :many`: `SELECT o.id FROM orders o JOIN payments p ON p.order_id = o.id WHERE o.status = 'pending_payment' AND p.status = 'pending' AND p.expires_at < $1 ORDER BY p.expires_at LIMIT 50 FOR UPDATE OF o SKIP LOCKED`.
2. `expire.go`: `type Expirer struct{ Pool; Orders *order.Service; Clock func() time.Time }`; `RunOnce(ctx) (int, error)`: dalam satu transaksi kecil ambil id lewat query di atas, lalu untuk tiap id panggil `cancelInTx`-setara (atau, lebih sederhana, commit pemilihan lalu panggil `Orders.CancelUnpaid(ctx, id, "expired", "payment_expired")` yang sudah idempotent). Hitung yang benar-benar dibatalkan. `Start(ctx, interval)` menjalankan `RunOnce` tiap `interval` sampai `ctx` batal, log error tanpa berhenti.
3. Di `main.go`: `go expirer.Start(ctx, time.Minute)` memakai context yang dibatalkan saat shutdown.
4. Test dengan `Clock` yang disuntik: order kedaluwarsa dibatalkan, stok dan voucher kembali; order belum kedaluwarsa tetap; order `paid` tidak disentuh; KONKUREN `TestExpireVsWebhookRace`: satu order kedaluwarsa, goroutine A menjalankan `RunOnce` bersamaan dengan goroutine B memanggil `ApplyPayment(failed)` → stok kembali tepat sekali; dua `RunOnce` paralel → total terbatalkan = jumlah order (tidak ganda).

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/jobs/...` → lulus
- `TestExpireVsWebhookRace`, `TestExpireTwoRunnersNoDouble` ada

## Selesai jika
- [ ] Job membatalkan order kedaluwarsa dan mengembalikan stok/voucher tepat sekali
- [ ] Job berhenti rapi saat shutdown
- [ ] Commit: `feat(jobs): tambah job pembatalan order kedaluwarsa`

## Jebakan umum
- `SKIP LOCKED` hanya efektif di dalam transaksi yang menahan lock sampai selesai; tetap andalkan idempotensi `CancelUnpaid` sebagai pengaman kedua.
- Jangan memakai `time.Now()` langsung di job; selalu lewat `Clock`.
