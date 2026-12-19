# T33: Webhook pengiriman (idempotent)

**Fase:** 9 | **Bergantung pada:** T32 | **Perkiraan:** 60 menit

## Tujuan
Menerapkan notifikasi status pengiriman ke shipment dan order (`delivered` → `delivered_at`).

## File
- Buat: `backend/internal/order/shipping_apply.go`
- Buat: `backend/internal/order/shipping_apply_test.go`
- Buat: `backend/internal/httpapi/webhooks_shipping.go`
- Buat: `backend/internal/httpapi/webhooks_shipping_test.go`
- Ubah: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query: `GetShipmentByTracking :one`, `GetShipmentForUpdate :one`, `UpdateShipmentStatus :exec`, `SetOrderDelivered :exec` (status + `delivered_at`).
2. `func (s *Service) ApplyShipping(ctx, provider string, n shipping.Notification) (Outcome, error)`: transaksi; kunci order lalu shipment; `shipping.Rank(n.Status) <= Rank(current)` → `Ignored`; `failed` hanya boleh dari status non-delivered. `in_transit` → update shipment + event `shipment_in_transit` (order tetap `shipped`). `delivered` → shipment `delivered`, order `delivered` lewat `Transition(shipped→delivered)`, `delivered_at = Clock()`, event `order_delivered`. `failed` → shipment `failed`, event `shipment_failed`, order tetap `shipped`.
3. Handler: `POST /webhooks/shipping/{providerName}` didaftarkan sebagai `"/webhooks/shipping/" + deps.Shipping.Name()`: invalid signature 401; tidak ditemukan 404; sukses/ignored 200.
4. Test: `in_transit` lalu `delivered` → order `delivered` dan `delivered_at` = jam yang disuntik; `delivered` dikirim dua kali → `delivered_at` tidak berubah; `in_transit` setelah `delivered` diabaikan; resi tak dikenal 404; tanda tangan salah 401; order yang tidak `shipped` (mis. `refunded`) → 200 diabaikan tanpa error.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/order/... ./internal/httpapi/...` → lulus
- `TestShippingDeliveredSetsTimestampOnce`, `TestShippingRegressIgnored` ada

## Selesai jika
- [ ] Webhook pengiriman idempotent
- [ ] `delivered_at` terisi tepat saat `delivered`
- [ ] Commit: `feat(shipping): tambah webhook pengiriman idempotent`

## Jebakan umum
- `delivered_at` jangan di-overwrite oleh notifikasi ganda.
- Bandingkan peringkat status, bukan string.
