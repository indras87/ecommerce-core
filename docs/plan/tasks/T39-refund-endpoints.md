# T39: Endpoint refund admin dan batalkan & refund

**Fase:** 11 | **Bergantung pada:** T38 | **Perkiraan:** 60 menit

## Tujuan
Endpoint admin untuk refund sebagian/penuh dan 'Batalkan & refund', serta penanganan notifikasi refund async di webhook pembayaran.

## File
- Buat: `backend/internal/httpapi/refunds_admin.go`
- Buat: `backend/internal/httpapi/refunds_admin_test.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/internal/httpapi/webhooks_payment.go`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. `POST /api/admin/orders/{id}/refunds` body `{"amount":50000,"reason":"Barang cacat sebagian","restockItems":[{"orderItemId":3,"quantity":1}]}` → 201 `{"id":1,"orderId":12,"amount":50000,"status":"succeeded","reason":"...","createdAt":"..."}`. Pemetaan: `ErrInvalidOrderState` 409 `invalid_order_state`; `ErrExceedsRemaining` 422 `refund_exceeds_remaining`; `ErrRestockExceeds` 422 `restock_exceeds`; order tidak ada 404; validasi 400. Body tidak boleh memuat `returnRequestId` (diabaikan lewat `DisallowUnknownFields` → 400); refund dari retur lewat T44.
2. `POST /api/admin/orders/{id}/cancel-refund` body `{"reason":"Pelanggan membatalkan"}`: hanya untuk order `paid` (belum dikirim; selain itu 409 `invalid_order_state`). Membuat refund PENUH (`amount = sisa`; jika sudah ada refund sebagian, sisa itu) dengan restock semua item (jumlah = `quantity − restocked_qty`). Respons sama dengan di atas.
3. Di `webhooks_payment.go`: notifikasi `Kind == refund` → cari refund berdasarkan `RefundRef` (`GetRefundByProviderRef`) lalu `refund.Service.Finalize`; tidak ditemukan 404. Wiring `refund.Service` di `main.go` dan `Deps`.
4. Test: 401/403; validasi (`amount` 0, `reason` kosong); refund sebagian lalu penuh via endpoint → order `refunded`; cancel-refund pada order `paid` → order `refunded`, stok semua item kembali, email terkirim; cancel-refund pada order `shipped` → 409; webhook `Kind=refund` dengan `Fake` mengubah refund `pending` menjadi `succeeded` sekali saja.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/httpapi/... ./internal/refund/...` → lulus
- `TestCancelRefundRestocksAll`, `TestRefundEndpointErrors`, `TestRefundWebhookFinalize` ada

## Selesai jika
- [ ] Dua endpoint refund admin bekerja
- [ ] Refund async bisa difinalisasi lewat webhook
- [ ] Commit: `feat(refund): tambah endpoint refund admin dan batalkan & refund`

## Jebakan umum
- `restockItems` opsional; jika kosong, tidak ada stok yang kembali.
- Format `amount` selalu rupiah penuh integer.
