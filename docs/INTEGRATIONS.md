# Panduan integrasi provider

Dokumen ini menjelaskan cara menambah adapter pembayaran (mis. Midtrans) dan pengiriman (mis. Biteship) ke engine. Pembayaran lewat Midtrans Snap sudah tersedia di `backend/internal/payment/midtrans`; lihat bagian 0. Untuk pengiriman, repo baru berisi provider `dummy`. Cocokkan nama field dengan dokumentasi resmi saat mengimplementasikan; bagian yang belum diverifikasi ditandai `VERIFIKASI SAAT IMPLEMENTASI`.

Contoh implementasi lengkap yang bisa ditiru: `backend/internal/payment/dummy` dan `backend/internal/shipping/dummy`. Implementasi palsu untuk test ada di `backend/internal/payment/fake.go` dan `backend/internal/shipping/fake.go`.

## 0. Memakai Midtrans

1. Buat akun di https://dashboard.midtrans.com, pilih lingkungan **Sandbox**, lalu salin Server Key dari Settings > Access Keys.
2. Isi `backend/.env`: `PAYMENT_PROVIDER=midtrans` dan `MIDTRANS_SERVER_KEY=...`, lalu mulai ulang API. Jangan commit `.env`.
3. Metode yang tampil di halaman bayar (QRIS, virtual account, e-wallet, kartu, gerai) diatur di dashboard Midtrans, bukan di kode.
4. Di server publik, daftarkan `{PUBLIC_BASE_URL}/webhooks/payments/midtrans` di Settings > Payment > Notification URL. Midtrans tidak bisa mencapai `localhost`; di sana status diperbarui saat pelanggan kembali ke halaman hasil, karena API menanyakannya langsung ke Midtrans (`payment.StatusChecker`).
5. Simulasikan pembayaran sandbox di https://simulator.sandbox.midtrans.com.
6. Untuk transaksi sungguhan: pakai Server Key produksi dan `MIDTRANS_PRODUCTION=true`.

`PAYMENT_TTL` (bawaan 30 menit) juga menjadi batas bayar di Midtrans. Naikkan bila banyak pelanggan membayar lewat transfer atau gerai. Pesanan yang dibuat dengan provider lama tidak bisa direfund lewat provider baru, jadi ganti provider saat tidak ada pesanan yang masih berjalan.

## 1. Interface payment (`backend/internal/payment/payment.go`)

```go
package payment

type CreateRequest struct {
	Reference string    // referensi unik kita ("PAY-..."); dipakai sebagai order_id (Midtrans) / external_id (Xendit)
	Amount    int64     // rupiah penuh
	ExpiresAt time.Time
	ReturnURL string
	Customer  Customer
	Items     []Item
}
type Customer struct{ Name, Email, Phone string }
type Item struct{ Name string; Price int64; Quantity int }
type Payment struct{ ProviderRef, RedirectURL string; ExpiresAt time.Time }

type Kind string
const (KindPayment Kind = "payment"; KindRefund Kind = "refund")
type Notification struct {
	Kind      Kind
	Reference string // referensi pembayaran kita
	Status    string // status internal pembayaran, atau pending|succeeded|failed untuk KindRefund
	RefundRef string
	Amount    int64
	Raw       []byte
}
type RefundRequest struct {
	Reference, ProviderRef string
	RefundKey              string // "refund-<id>", stabil untuk retry
	Amount                 int64
	Reason                 string
}
type RefundResult struct{ Reference, Status string } // pending|succeeded|failed

type Provider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreateRequest) (Payment, error)
	ParseNotification(r *http.Request) (Notification, error) // verifikasi tanda tangan + parse; ErrInvalidSignature jika salah
	Refund(ctx context.Context, req RefundRequest) (RefundResult, error) // error = pasti tidak diterima
}
```
Status internal pembayaran: `pending`, `paid`, `failed`, `expired`, `partially_refunded`, `refunded`.

## 2. Interface shipping (`backend/internal/shipping/shipping.go`)

```go
package shipping

type Origin struct{ City, PostalCode string }
type Address struct{ RecipientName, Phone, Address, District, City, Province, PostalCode, AreaID string }
type Item struct{ Name string; Value int64; WeightGrams, Quantity int }
type RateRequest struct{ Origin Origin; Destination Address; WeightGrams int; Items []Item }
type Rate struct{ Courier, Service string; Price int64; EstimatedDays string }
type ShipmentRequest struct {
	Reference        string
	Origin           Origin
	Destination      Address
	Courier, Service string
	Items            []Item
}
type Shipment struct{ TrackingNumber, ProviderRef string; Status Status }
type Notification struct{ TrackingNumber, ProviderRef string; Status Status; Raw []byte }

type Provider interface {
	Name() string
	Rates(ctx context.Context, req RateRequest) ([]Rate, error)
	CreateShipment(ctx context.Context, req ShipmentRequest) (Shipment, error)
	ParseNotification(r *http.Request) (Notification, error)
}
```
`shipping.Address` dan aturan validasinya ada di `backend/internal/shipping/address.go`. `shipping.Simulator` (`SimulateNext`) hanya diimplementasikan provider dummy. Status internal pengiriman: `pending`, `shipped`, `in_transit`, `delivered`, `failed`; `shipping.Rank` dan `payment.Rank` dipakai untuk menolak status yang mundur. `Area ID` (`Address.AreaID`) dipakai Biteship untuk tarif yang akurat.

## 3. Pemetaan status Midtrans → status internal pembayaran

Sumber: https://docs.midtrans.com/docs/https-notification-webhooks dan https://docs.midtrans.com/reference/refund-transaction.

| `transaction_status` (+ `fraud_status`) | Status internal | Catatan |
|---|---|---|
| `capture` + `fraud_status=accept` | `paid` | kartu kredit |
| `capture` + `fraud_status=challenge` | `pending` | menunggu review merchant; jangan menandai `paid` |
| `settlement` | `paid` | semua metode non-kartu |
| `pending` | `pending` | |
| `authorize` | `pending` | pra-otorisasi kartu |
| `deny` | `pending` | pelanggan masih bisa mencoba lagi di halaman Snap; bila tidak jadi, Midtrans mengirim `expire` |
| `cancel` | `failed` | dibatalkan sebelum settlement |
| `failure` | `failed` | |
| `expire` | `expired` | |
| `refund` | notifikasi refund (`KindRefund`, `succeeded`) | refund penuh |
| `partial_refund` | notifikasi refund (`KindRefund`, `succeeded`) | refund sebagian |

Pemetaan refund: pemanggilan `POST /v2/{order_id}/refund` yang diterima → `pending` (menunggu notifikasi) atau `succeeded` jika respons sudah final; error yang jelas ditolak (4xx) → error (→ `failed`).

**Verifikasi signature Midtrans (notifikasi HTTP):** `signature_key == lowercase_hex(SHA512(order_id + status_code + gross_amount + ServerKey))`, dengan `gross_amount` persis string di body (misal `"154600.00"`). Bandingkan dengan `subtle.ConstantTimeCompare`. Parse jumlah dari `gross_amount` (buang bagian desimal) untuk `Notification.Amount`.

**Refund via API Midtrans:** `POST {BASE_URL}/v2/{order_id | transaction_id}/refund` dengan `refund_key` (idempoten; gunakan `RefundKey`), `amount`, `reason`. Menurut dokumentasi, refund via API hanya untuk `credit_card`, `gopay`, `shopeepay`, `dana`, `ovo`, `QRIS`, `kredivo`, `akulaku`, dan hanya untuk transaksi `settlement`; transaksi `pending`/`authorize`/`capture` memakai API Cancel. Virtual account dan transfer bank tidak bisa direfund lewat API: adapter mengembalikan error yang jelas (refund `failed`) dan admin mentransfer manual. Setiap metode punya batas waktu refund (mis. OVO 7 hari, DANA 45 hari, Kredivo 14 hari); aktivasi refund mungkin perlu diminta ke Midtrans. Pembuatan pembayaran dengan Snap: `POST /snap/v1/transactions` (`transaction_details.order_id = Reference`, `gross_amount`, `expiry`, `customer_details`, `item_details`) mengembalikan `redirect_url`. Jumlah `item_details` harus sama dengan `gross_amount`, jadi ongkir dan potongan dikirim sebagai satu baris penyesuaian.

## 4. Pemetaan status Biteship → status internal pengiriman

Sumber status: https://biteship.com/en/docs/api/trackings/status. Webhook: https://biteship.com/en/docs/api/webhook/overview (event `order.status`, `order.price`, `order.waybill_id`).

| Status Biteship | Status internal |
|---|---|
| `confirmed`, `allocated`, `pickingUp` | `pending` |
| `picked` | `shipped` |
| `inTransit`, `droppingOff` | `in_transit` |
| `delivered` | `delivered` |
| `onHold` | tidak mengubah status (catat event) |
| `rejected`, `courierNotFound`, `cancelled`, `disposed` | `failed` |
| `returnInTransit`, `returned` | `failed` (catat event; order ditangani manual lewat retur/refund) |

Catatan: contoh body webhook di dokumentasi memakai field `event`, `courier_waybill_id`, `courier_tracking_id`, `order_id`, `status`. Penulisan nilai `status` pada webhook (camelCase atau snake_case) VERIFIKASI SAAT IMPLEMENTASI dengan webhook uji dari dashboard Biteship. Biteship **tidak** memakai HMAC: webhook dapat diberi *signature key dan secret* yang dikirim sebagai header (nama header = key, nilainya = secret). Adapter membandingkan nilai header dengan `BITESHIP_WEBHOOK_SECRET` (`subtle.ConstantTimeCompare`). Header `X-Biteship-Delivery-Id` stabil antar retry dan bisa dipakai membuang duplikat. Permintaan verifikasi saat webhook didaftarkan berbadan kosong dan harus dibalas 2xx; adapter harus menangani body kosong tanpa error (balas 200). Endpoint harus membalas 2xx dalam 45 detik.

Tarif dan order: `POST https://api.biteship.com/v1/rates/couriers` (asal dan tujuan lewat `*_area_id` atau kode pos, `couriers`, `items[{name,value,weight,quantity}]`) dan `POST https://api.biteship.com/v1/orders`. Otorisasi memakai API key di header `authorization`. VERIFIKASI SAAT IMPLEMENTASI: nama field dan format header di https://biteship.com/en/docs/api/ (belum diperiksa saat rencana ini ditulis).

## 5. Langkah membuat adapter baru

1. Buat package `backend/internal/payment/midtrans/` (atau `shipping/biteship/`) berisi `provider.go` yang mengimplementasikan interface, dan `provider_test.go`. Package ini tidak boleh diimpor oleh domain.
2. Tambahkan `case "midtrans":` pada `switch cfg.PaymentProvider` (atau `cfg.ShippingProvider`) di `backend/cmd/api/main.go`, satu-satunya tempat wiring. Nilai yang tidak dikenal ditolak di `switch` itu saat startup. Untuk provider nyata, `config.Load` perlu membaca dan memvalidasi env barunya.
3. Tambah env di `backend/internal/config` dan `backend/.env.example` (mis. `MIDTRANS_SERVER_KEY`, `MIDTRANS_BASE_URL`, `BITESHIP_API_KEY`, `BITESHIP_WEBHOOK_SECRET`) dan tabel env di `README.md`.
4. Daftarkan rute webhook: router memasang `/webhooks/payments/{Name()}` otomatis dari `Provider.Name()`. Tidak perlu mengubah handler.
5. Tes wajib: (a) tanda tangan valid/invalid; (b) setiap baris tabel pemetaan status; (c) `CreatePayment`/`Rates` dengan `httptest.Server` palsu; (d) refund sukses, ditolak, dan hasil `pending`; (e) idempotensi (notifikasi yang sama dua kali menghasilkan hasil parse yang sama); (f) `make check-deps` lulus (hanya `cmd/*` yang boleh mengimpor package provider).
6. Uji di sandbox provider dengan tunnel ke `localhost:8080` sebelum dipakai produksi.
