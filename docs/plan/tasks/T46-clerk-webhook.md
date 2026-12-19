# T46: Webhook Clerk: user.created kirim email selamat datang

**Fase:** 13 | **Bergantung pada:** T45, T30 | **Perkiraan:** 60 menit

## Tujuan
Menerima webhook Clerk, memverifikasi tanda tangan Svix, dan mengirim email selamat datang tepat sekali per event.

## File
- Buat: `backend/internal/httpapi/webhooks_clerk.go`
- Buat: `backend/internal/httpapi/webhooks_clerk_test.go`
- Buat: `backend/internal/db/queries/webhooks.sql`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. `go get github.com/svix/svix-webhooks/go`.
2. Query `InsertWebhookEvent :execrows` (`INSERT INTO webhook_events(provider, event_id) VALUES('clerk',$1) ON CONFLICT DO NOTHING`) dan `DeleteWebhookEvent`.
3. `POST /webhooks/clerk`: baca body mentah (`io.ReadAll`, batas 1 MB); `wh.Verify(payload, r.Header)` memakai `svix.NewWebhook(cfg.ClerkWebhookSecret)` (dibuat sekali di `main.go`); gagal → 400 `invalid_signature`. Parse `{"type":"user.created","data":{"first_name":"Budi","email_addresses":[{"email_address":"budi@example.com"}],"primary_email_address_id":"idn_1"}}`. `event_id` = header `svix-id`. `InsertWebhookEvent` mengembalikan 0 baris → sudah diproses → 200 tanpa kirim email. Tipe selain `user.created` → 200 diabaikan. Kirim `mail.Welcome`; jika kirim gagal → `DeleteWebhookEvent` lalu 500 supaya Svix mencoba lagi.
4. Test: tanda tangan benar (buat dengan `wh.Sign(msgID, timestamp, payload)` dan set header `svix-id`, `svix-timestamp`, `svix-signature`) → 200 + satu email; kirim dua kali dengan `svix-id` sama → satu email; tanda tangan salah → 400; tipe lain → 200 tanpa email; pengiriman email gagal → 500 dan event bisa dicoba ulang.

## Kode acuan
Sumber: https://pkg.go.dev/github.com/svix/svix-webhooks/go (fungsi `NewWebhook(secret string) (*Webhook, error)`, `(*Webhook).Verify(payload []byte, headers http.Header) error`, `(*Webhook).Sign(msgId string, timestamp time.Time, payload []byte) (string, error)`).
```go
wh, err := svix.NewWebhook(secret)
// di handler:
payload, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
if err := wh.Verify(payload, r.Header); err != nil { /* 400 */ }
```

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestClerkWebhookSignature`, `TestClerkWebhookIdempotent`, `TestClerkWebhookRetryOnMailFailure` ada

## Selesai jika
- [ ] `POST /webhooks/clerk` bekerja dan idempotent
- [ ] Tanda tangan diverifikasi
- [ ] Commit: `feat(webhooks): tambah webhook Clerk untuk email selamat datang`

## Jebakan umum
- Verifikasi memakai body MENTAH sebelum JSON di-parse.
- Rute webhook tidak boleh berada di balik `RequireUser`.
