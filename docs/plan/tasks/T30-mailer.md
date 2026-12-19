# T30: Mailer SMTP, fake, dan template email

**Fase:** 9 | **Bergantung pada:** T29 | **Perkiraan:** 75 menit

## Tujuan
Membuat interface `Mailer`, implementasi SMTP (`net/smtp`, Mailpit lokal), fake untuk test, dan semua template email berbahasa Indonesia.

## File
- Buat: `backend/internal/mail/mail.go`
- Buat: `backend/internal/mail/smtp.go`
- Buat: `backend/internal/mail/templates.go`
- Buat: `backend/internal/mail/mail_test.go`
- Ubah: `backend/cmd/api/main.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. `mail.go`: `type Message struct{ To, Subject, HTML string }`, `type Mailer interface{ Send(ctx context.Context, m Message) error }`, dan `type Fake struct{ mu sync.Mutex; Sent []Message }` yang aman dipakai bersamaan (`Send` menambah, `Messages()` menyalin).
2. `smtp.go`: `NewSMTP(host, port, user, pass, from string) Mailer`. `Send` menyusun header `From`, `To`, `Subject` (dikodekan `mime.QEncoding.Encode("utf-8", subject)`), `MIME-Version: 1.0`, `Content-Type: text/html; charset=UTF-8`, lalu `smtp.SendMail(host:port, auth, from, []string{to}, msg)`. `auth` hanya diisi (`smtp.PlainAuth`) jika `user != ""`. Hormati `ctx` dengan menjalankan pengiriman di goroutine dan `select` pada `ctx.Done()`.
3. `templates.go`: fungsi yang mengembalikan `Message` (memakai `html/template` agar input di-escape): `Welcome(to, name)`, `OrderPaid(to, OrderSummary)`, `RefundSucceeded(to, orderID, amount int64, reason)`, `ReturnRequested(to, returnID)`, `ReturnApproved(to, returnID, note)`, `ReturnRejected(to, returnID, note)`, `ReturnReceived(to, returnID)`, `ReturnRefunded(to, returnID, amount)`. `OrderSummary{OrderID, Items []{Name, Size, Color, Quantity, Price}, Subtotal, Discount, Shipping, Total int64}`. Jumlah uang diformat `Rp1.234.567` lewat helper `formatRupiah(int64) string` (pemisah ribuan titik).
4. Wiring: di `main.go` buat `mail.NewSMTP(...)` dan simpan di `Deps.Mailer mail.Mailer` serta teruskan ke service yang butuh (ditambah di task berikutnya).
5. Test: `formatRupiah` (0, 999, 1000, 1234567); setiap template memuat kata kunci (id order, total) dan meng-escape `<script>` pada nama; `Fake` aman konkuren; SMTP: jalankan server SMTP palsu sederhana dengan `net.Listen` yang membaca sampai `.` lalu menyimpan data, cek header `Subject` terkode dan `Content-Type`.

## Kode acuan
Pengiriman email selalu dilakukan SETELAH commit transaksi, best-effort: kegagalan hanya di-log (`slog.Error`), tidak menggagalkan operasi.

## Verifikasi
- `cd backend && go test ./internal/mail/...` → lulus
- `TestFormatRupiah`, `TestTemplatesEscape`, `TestSMTPSendHeaders` ada

## Selesai jika
- [ ] Semua template email ada
- [ ] Fake dan SMTP bekerja
- [ ] Commit: `feat(mail): tambah mailer SMTP, fake dan template email`

## Jebakan umum
- Subject dengan huruf non-ASCII wajib dikodekan, atau muncul rusak di Mailpit.
- Jangan menaruh data pengguna ke template dengan `text/template`; selalu `html/template`.
