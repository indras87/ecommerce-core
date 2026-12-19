# T34: Order milik pelanggan: daftar, detail, status pembayaran

**Fase:** 9 | **Bergantung pada:** T33 | **Perkiraan:** 75 menit

## Tujuan
Tiga endpoint untuk pelanggan: daftar order sendiri, detail dengan timeline, dan status pembayaran.

## File
- Buat: `backend/internal/order/view.go`
- Buat: `backend/internal/httpapi/orders_user.go`
- Buat: `backend/internal/httpapi/orders_user_test.go`
- Ubah: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query: `ListOrdersByUser :many` (+`CountOrdersByUser`), `GetOrderByIDAndUser :one`, `ListShipmentByOrder`, `GetPaymentByOrder`, `ListOrderEvents :many`, `ListRefundsByOrder`, `ListReturnsByOrder`.
2. `view.go`: `OrderView` untuk respons detail: `id, status, createdAt, items[{id,name,sku,size,color,image,price,quantity}], subtotal, itemDiscount, shippingCost, shippingDiscount, total, refundedAmount, voucherCode, address{...}, shipment{courier,service,trackingNumber,status}|null, payment{status,expiresAt,redirectUrl (hanya jika pending)}, refunds[{id,amount,status,reason,createdAt}], returns[{id,status,createdAt}], events[{type,data,createdAt}], deliveredAt, returnEligible, returnDeadline`. `returnEligible` = status `delivered` dan `Clock() <= delivered_at + RETURN_WINDOW_DAYS` dan belum ada retur aktif. Tambahkan `ReturnWindowDays` ke `order.Service`.
3. `GET /api/orders?limit&offset` → `{items,total}` (item ringkas: id, status, total, itemCount, createdAt) terbaru dulu. `GET /api/orders/{id}` → `OrderView`. `GET /api/orders/{id}/payment` → `{"orderId":12,"status":"pending","amount":205000,"expiresAt":"...","redirectUrl":"..."}`. Order milik user lain atau id tak ada → 404. Semua di bawah `RequireUser`.
4. Test: user A tidak melihat order user B (404 untuk detail dan payment, tidak muncul di daftar); `returnEligible` benar di tepi batas (tepat 7 hari = true, 7 hari + 1 detik = false, dengan jam disuntik); timeline berurutan naik; `redirectUrl` hilang saat payment `paid`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/order/... ./internal/httpapi/...` → lulus
- `TestUserOrdersOwnership404`, `TestReturnEligibleBoundary` ada

## Selesai jika
- [ ] Tiga endpoint pelanggan bekerja dengan kepemilikan
- [ ] Timeline memakai `order_events`
- [ ] Commit: `feat(order): tambah endpoint order milik pelanggan`

## Jebakan umum
- Gunakan 404, bukan 403, untuk order milik orang lain agar keberadaannya tidak bocor.
- Query harus memfilter `user_id` di SQL, bukan di Go setelah mengambil.
