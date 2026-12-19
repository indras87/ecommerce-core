# T29: Endpoint checkout dan kompensasi provider gagal

**Fase:** 8 | **Bergantung pada:** T28 | **Perkiraan:** 75 menit

## Tujuan
Endpoint `POST /api/checkout`: memanggil `Checkout`, lalu membuat pembayaran lewat provider; jika provider gagal order dibatalkan dan stok serta voucher dikembalikan.

## File
- Buat: `backend/internal/order/pay.go`
- Buat: `backend/internal/httpapi/checkout.go`
- Buat: `backend/internal/httpapi/checkout_test.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/cmd/api/main.go`
- Ubah: `backend/internal/db/queries/orders.sql`

## Langkah
1. `pay.go`: `func (s *Service) StartPayment(ctx, res CheckoutResult, customer payment.Customer, items []payment.Item, returnURL string, prov payment.Provider) (payment.Payment, error)`: panggil `prov.CreatePayment` (Reference = `res.Reference`). Sukses → `UPDATE payments SET redirect_url, provider_reference`. Gagal → `CancelUnpaid(ctx, orderID, "failed", "payment_provider_error")` lalu kembalikan error.
2. Tambahkan ke `Deps`: `Orders *order.Service`, `Payment payment.Provider`, `PaymentPages http.Handler`, `StoreURL string`, dan di router pasang `PaymentPages` pada `/dummy/payments` jika tidak nil. Wire di `main.go`: `order.NewService(pool, time.Now, cfg.PaymentTTL)`.
3. `POST /api/checkout` (user login) body (Contoh) → 201 `{"orderId":12,"total":205000,"payment":{"reference":"PAY-...","redirectUrl":"http://localhost:8080/dummy/payments/PAY-...","expiresAt":"..."}}`. `ReturnURL` = `STORE_URL + "/orders/" + id + "/result"`. Pemetaan error: `OutOfStockError` → `409 out_of_stock` dengan `details` (lihat contoh); voucher → 422 `voucher_*`; validasi → 400; provider gagal → 502 `payment_provider_error`; `email_required` → 400.
4. Test dengan `payment.Fake` dan `shipping.Fake`: sukses (cek order, items, payment, stok, redirectUrl tersimpan); stok kurang → 409 dengan daftar varian dan tidak ada order; provider gagal → 502, order `cancelled`, stok kembali, redemption dilepas, payment `failed`; harga dari server meski request memuat `price` (field tidak dikenal → 400); 401 tanpa token; voucher tidak valid 422.

## Kode acuan
Body:
```json
{"items":[{"variantId":1,"quantity":2},{"variantId":5,"quantity":1}],
 "address":{"recipientName":"Budi Santoso","phone":"081234567890","address":"Jl. Melati No. 5","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"40132","areaId":""},
 "shipping":{"courier":"DUMMY","service":"REG"},"voucherCode":"HEMAT10"}
```
Respons 409:
```json
{"error":{"code":"out_of_stock","message":"Stok tidak mencukupi","details":{"items":[{"variantId":5,"requested":1,"available":0}]}}}
```
`details` bersifat opsional pada format error umum; tambahkan field `Details any \`json:"details,omitempty"\`` ke `APIError`.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/order/... ./internal/httpapi/...` → lulus
- `TestCheckoutOutOfStock409`, `TestCheckoutProviderFailureCompensates`, `TestCheckoutIgnoresClientPrice` ada
- `make check-deps` → exit 0

## Selesai jika
- [ ] `POST /api/checkout` bekerja dengan semua pemetaan error
- [ ] Provider gagal → stok dan voucher kembali
- [ ] Commit: `feat(checkout): tambah endpoint checkout dan kompensasi provider gagal`

## Jebakan umum
- Order dibuat dan di-commit SEBELUM memanggil provider; jangan memegang transaksi saat memanggil jaringan.
- Respons 409 harus memuat daftar semua varian yang kurang, bukan hanya yang pertama.
