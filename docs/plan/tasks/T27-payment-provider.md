# T27: Interface payment dan provider dummy (termasuk halaman dummy)

**Fase:** 8 | **Bergantung pada:** T26 | **Perkiraan:** 90 menit

## Tujuan
Mendefinisikan interface pembayaran (buat pembayaran, parse notifikasi, refund) yang muat untuk Midtrans/Xendit, dan provider dummy dengan halaman bayar dan refund langsung berhasil.

## File
- Buat: `backend/internal/payment/payment.go`
- Buat: `backend/internal/payment/fake.go`
- Buat: `backend/internal/payment/dummy/dummy.go`
- Buat: `backend/internal/payment/dummy/pages.go`
- Buat: `backend/internal/payment/dummy/dummy_test.go`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. `payment.go`: tipe dan interface (Kode acuan). Status pembayaran: `pending`, `paid`, `failed`, `expired`, `partially_refunded`, `refunded`. `Rank` dipakai untuk menolak status mundur.
2. `fake.go`: `payment.Fake` dengan hook `CreateFn`, `RefundFn` dan antrean notifikasi untuk test domain/handler.
3. `dummy/dummy.go`: `Provider{Secret, PostURL string; Client *http.Client; PublicBaseURL, StoreURL string}` dengan konstruktor `New(secret, publicBaseURL, storeURL, postURL string) *Provider` (`Client` default `http.DefaultClient` dengan timeout 10 detik). `CreatePayment` mengembalikan `RedirectURL = PublicBaseURL + "/dummy/payments/" + ref + "?amount=" + amount + "&return=" + url.QueryEscape(req.ReturnURL)`, `ProviderRef = "DMYPAY-"+ref`, `ExpiresAt = req.ExpiresAt`. `ParseNotification`: body JSON `{"reference":"PAY-...","status":"paid","amount":99000}` dengan header `X-Dummy-Signature` = hex HMAC-SHA256(secret, body); invalid → `payment.ErrInvalidSignature`; status di luar daftar → error. `Refund` → langsung `{Reference: "DMYREF-"+RefundKey, Status: succeeded}`.
4. `dummy/pages.go`: `func (p *Provider) Handler() http.Handler` (chi/ServeMux) melayani `GET /{reference}` (halaman HTML sederhana via `html/template`: referensi, jumlah dengan `formatRupiah`, tiga tombol Bayar/Gagal/Kedaluwarsa dalam `<form method=post action="/dummy/payments/{ref}/notify">` dengan input hidden `status`, `amount`, `return`) dan `POST /{reference}/notify`: validasi `status` ∈ {paid,failed,expired}, tanda tangani body, kirim `POST` ke `PostURL` memakai `Client`, lalu redirect 303 ke `return` hanya jika diawali `StoreURL` (jika tidak, tampilkan teks "Selesai"). Dipasang di `main.go` pada prefix `/dummy/payments` hanya jika `PAYMENT_PROVIDER=dummy`.
5. Di `main.go` tambahkan `case "dummy"` untuk `cfg.PaymentProvider`; simpan `deps.Payment` dan `deps.PaymentPages http.Handler` (nil jika bukan dummy). Router memasang `PaymentPages` di `/dummy/payments` bila tidak nil (edit kecil di `router.go` ada di task T29).
6. Test: tanda tangan valid/invalid; halaman GET memuat tombol dan jumlah; POST notify memanggil `httptest.Server` dengan body+signature benar lalu redirect hanya ke `StoreURL`; `return` ke domain lain diabaikan (tidak ada open redirect); refund dummy `succeeded`.

## Kode acuan
```go
package payment

type CreateRequest struct {
	Reference   string // referensi unik kita; dipakai provider sebagai order_id / external_id
	Amount      int64
	ExpiresAt   time.Time
	ReturnURL   string
	Customer    Customer
	Items       []Item
}
type Customer struct{ Name, Email, Phone string }
type Item struct{ Name string; Price int64; Quantity int }
type Payment struct{ ProviderRef, RedirectURL string; ExpiresAt time.Time }
type Kind string
const (KindPayment Kind = "payment"; KindRefund Kind = "refund")
type Notification struct {
	Kind       Kind
	Reference  string // referensi pembayaran kita
	Status     string // status internal pembayaran, atau status refund untuk KindRefund
	RefundRef  string // diisi untuk KindRefund
	Amount     int64
	Raw        []byte
}
type RefundRequest struct {
	Reference, ProviderRef string
	RefundKey string // idempoten: "refund-<id>"
	Amount int64
	Reason string
}
type RefundResult struct{ Reference string; Status string } // pending|succeeded|failed
type Provider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreateRequest) (Payment, error)
	ParseNotification(r *http.Request) (Notification, error)
	// Refund mengembalikan error hanya jika permintaan pasti tidak diterima provider.
	// Hasil yang belum pasti harus dikembalikan sebagai Status "pending".
	Refund(ctx context.Context, req RefundRequest) (RefundResult, error)
}
```

## Verifikasi
- `cd backend && go test ./internal/payment/...` → lulus
- `make check-deps` → exit 0
- `TestDummyNotifySignsAndRedirects`, `TestDummyNoOpenRedirect`, `TestDummyRefundSucceeded` ada

## Selesai jika
- [ ] Interface payment + dummy + halaman dummy ada
- [ ] Provider dipilih hanya di `main.go`
- [ ] Commit: `feat(payment): tambah interface dan provider dummy`

## Jebakan umum
- `RefundKey` harus stabil per refund supaya retry tidak membuat refund ganda di provider.
- Parameter `return` harus divalidasi; jangan redirect ke URL sembarang.
